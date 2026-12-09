// Package db gère la connexion PostgreSQL (partagé checker/API).
package db

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed schema.sql
var schema string

// Open se connecte à PostgreSQL (avec quelques tentatives, le temps que le
// conteneur démarre) puis crée le schéma s'il n'existe pas.
func Open(dsn string) (*sql.DB, error) {
	d, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(10)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	for {
		if err = d.PingContext(ctx); err == nil {
			break
		}
		select {
		case <-ctx.Done():
			d.Close()
			return nil, fmt.Errorf("connexion à la base: %w", err)
		case <-time.After(time.Second):
		}
	}
	if err := initSchema(ctx, d); err != nil {
		d.Close()
		return nil, fmt.Errorf("schéma: %w", err)
	}
	return d, nil
}

// initSchema est protégé par un verrou : le checker et l'API peuvent démarrer
// en même temps sans se marcher dessus.
func initSchema(ctx context.Context, d *sql.DB) error {
	conn, err := d.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock(727274)`); err != nil {
		return err
	}
	defer conn.ExecContext(context.Background(), `SELECT pg_advisory_unlock(727274)`)
	if _, err = conn.ExecContext(ctx, schema); err != nil {
		return err
	}
	if err := migrateChecks(ctx, conn); err != nil {
		return fmt.Errorf("partitionnement de la table checks: %w", err)
	}
	return ensureInitialPartitions(ctx, conn)
}
