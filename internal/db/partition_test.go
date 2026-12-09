package db

import (
	"context"
	"os"
	"testing"
	"time"

	"monitoring/internal/model"
)

// L'ancienne table checks (ordinaire, identifiants « identity », clé étrangère des pages gardées) devient une table
// partitionnée par jour sans perdre une ligne ni un identifiant. Le test travaille dans un schéma à part.
func TestMigrateChecksToPartitions(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	pool, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	pool.Exec(`DROP SCHEMA IF EXISTS mig_test CASCADE`)
	if _, err := pool.Exec(`CREATE SCHEMA mig_test`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec(`DROP SCHEMA IF EXISTS mig_test CASCADE`); pool.Close() })
	conn, err := pool.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	for _, q := range []string{
		`SET search_path TO mig_test`,
		`CREATE TABLE monitors (id BIGINT PRIMARY KEY)`,
		`CREATE SEQUENCE checks_seq`,
		`CREATE TABLE checks (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			monitor_id BIGINT NOT NULL REFERENCES monitors(id) ON DELETE CASCADE,
			checked_at TIMESTAMPTZ NOT NULL, success BOOLEAN NOT NULL, total_ms DOUBLE PRECISION NOT NULL DEFAULT 0, ip TEXT NOT NULL DEFAULT '')`,
		`CREATE INDEX idx_checks_monitor_time ON checks(monitor_id, checked_at DESC) INCLUDE (success, total_ms)`,
		`CREATE INDEX idx_checks_time ON checks USING brin(checked_at)`,
		`CREATE TABLE check_traces (check_id BIGINT PRIMARY KEY REFERENCES checks(id) ON DELETE CASCADE, checked_at TIMESTAMPTZ NOT NULL)`,
		`INSERT INTO monitors VALUES (1)`,
		`INSERT INTO checks (monitor_id, checked_at, success, ip) VALUES
			(1, now() - interval '5 days', true, '1.1.1.1'), (1, now() - interval '5 days' + interval '1 minute', false, ''),
			(1, now() - interval '2 days', true, '2.2.2.2'), (1, now(), true, '3.3.3.3')`,
		`INSERT INTO check_traces SELECT id, checked_at FROM checks WHERE id = 1`,
		`DELETE FROM checks WHERE id = 4`, // la séquence a dépassé le plus grand identifiant : il ne doit pas être réutilisé
	} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s : %v", q, err)
		}
	}

	if err := migrateChecks(ctx, conn); err != nil {
		t.Fatal(err)
	}
	var kind string
	conn.QueryRowContext(ctx, `SELECT relkind::text FROM pg_class WHERE oid = 'checks'::regclass`).Scan(&kind)
	if kind != "p" {
		t.Fatalf("la table n'est pas partitionnée : %q", kind)
	}
	var n int
	conn.QueryRowContext(ctx, `SELECT count(*) FROM checks`).Scan(&n)
	if n != 3 {
		t.Fatalf("%d lignes après migration, attendu 3", n)
	}
	var ip string
	if err := conn.QueryRowContext(ctx, `SELECT ip FROM checks WHERE id = 3`).Scan(&ip); err != nil || ip != "2.2.2.2" {
		t.Fatalf("la ligne 3 n'a pas gardé son identifiant : %q %v", ip, err)
	}
	conn.QueryRowContext(ctx, `SELECT count(*) FROM pg_inherits WHERE inhparent = 'checks'::regclass`).Scan(&n)
	if n < 5 { // 3 jours de mesures (dont 2 jours passés) + les 3 jours à venir, moins les jours communs
		t.Fatalf("%d partitions", n)
	}
	// Les nouvelles mesures continuent la numérotation, une page gardée n'a plus de clé étrangère vers la table.
	var id int64
	if err := conn.QueryRowContext(ctx, `INSERT INTO checks (monitor_id, checked_at, success) VALUES (1, now(), true) RETURNING id`).Scan(&id); err != nil || id <= 4 {
		t.Fatalf("identifiant suivant : %d %v (le 4 a existé)", id, err)
	}
	if _, err := conn.ExecContext(ctx, `DELETE FROM checks WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	// Supprimer l'URL supprime ses mesures dans toutes les partitions.
	if _, err := conn.ExecContext(ctx, `DELETE FROM monitors WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	conn.QueryRowContext(ctx, `SELECT count(*) FROM checks`).Scan(&n)
	if n != 0 {
		t.Fatalf("%d mesures restantes après la suppression de l'URL", n)
	}
	// Second passage : sans effet.
	if err := migrateChecks(ctx, conn); err != nil {
		t.Fatalf("second passage : %v", err)
	}
}

// La purge supprime les jours entiers d'un coup (leurs partitions) et nettoie la partition qui contient la limite.
func TestPurgeDropsOldPartitions(t *testing.T) {
	s, ctx := openRetentionStore(t)
	m := &model.Monitor{Name: "test-partitions", URL: "https://test-partitions.example/", Enabled: true}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.DB.Exec(`DELETE FROM domains WHERE name = 'test-partitions.example'`) })

	now := time.Now().UTC()
	add := func(at time.Time) {
		c := &model.Check{MonitorID: m.ID, CheckedAt: at, Success: true, StatusCode: 200, TotalMs: 10}
		if err := s.InsertCheck(ctx, c); err != nil { // crée la partition du jour au besoin
			t.Fatal(err)
		}
	}
	add(now.AddDate(0, 0, -20))
	add(now.AddDate(0, 0, -10))
	add(now.AddDate(0, 0, -5).Add(-time.Minute)) // le jour qui contient la limite de 5 jours...
	add(now.AddDate(0, 0, -5).Add(time.Minute))  // ...une mesure avant la limite, une après (si le jour change entre-temps, tant pis)
	add(now.Add(-time.Hour))

	oldest := partitionOf(now.AddDate(0, 0, -20))
	if !partitionExists(t, s, oldest) {
		t.Fatalf("la partition %s n'a pas été créée à l'insertion", oldest)
	}
	if _, err := s.PurgeChecks(ctx, 5*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	if partitionExists(t, s, oldest) || partitionExists(t, s, partitionOf(now.AddDate(0, 0, -10))) {
		t.Fatal("les partitions plus vieilles que la limite doivent être supprimées")
	}
	var n int
	s.DB.QueryRow(`SELECT count(*) FROM checks WHERE monitor_id = $1`, m.ID).Scan(&n)
	if n < 2 || n > 3 { // la mesure d'hier... : après la limite et celle d'il y a une heure ; la 3e dépend de l'heure du test
		t.Fatalf("%d mesures gardées", n)
	}
	// Des partitions d'avance : la mesure d'après-demain a la sienne.
	if err := s.EnsurePartitions(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if !partitionExists(t, s, partitionOf(now.AddDate(0, 0, 2))) {
		t.Fatal("la partition d'après-demain n'existe pas")
	}
}

func partitionOf(t time.Time) string { n, _, _ := partitionFor(t); return n }

func partitionExists(t *testing.T, s *Store, name string) bool {
	t.Helper()
	var n int
	if err := s.DB.QueryRow(`SELECT count(*) FROM pg_inherits i JOIN pg_class c ON c.oid = i.inhrelid
		WHERE i.inhparent = 'checks'::regclass AND c.relname = $1`, name).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n > 0
}
