// API : expose les données de monitoring en JSON.
//
//	API_KEY=secret api -addr :8080 -db postgres://user:pass@host/db
package main

import (
	"cmp"
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/httpapi"
	"monitoring/internal/mail"
	"monitoring/internal/probe"
	"monitoring/internal/secrets"
)

func main() {
	var (
		addr = flag.String("addr", envOr("API_ADDR", ":8080"), "adresse d'écoute")
		dsn  = flag.String("db", envOr("DATABASE_URL", "postgres://monitoring:monitoring@localhost:5432/monitoring?sslmode=disable"), "URL de connexion PostgreSQL")
		cors = flag.String("cors-origin", envOr("CORS_ORIGIN", "*"), "origine autorisée par CORS ('' pour désactiver)")
		dns  = flag.String("dns", envOr("DNS_SERVER", ""), "serveur DNS du bouton « Tester » : le même que le checker")
	)
	flag.Parse()

	// Même serveur DNS que le checker : sinon « Tester » pourrait réussir (DNS de la machine) pour une URL interne
	// que le checker mettrait ensuite en panne (DNS public).
	dnsAddr, err := probe.DNSServerFor(*dns)
	if err != nil {
		slog.Error("configuration", "err", err)
		os.Exit(1)
	}
	probe.SetDNSServer(dnsAddr)

	apiKey := os.Getenv("API_KEY") // uniquement par variable d'environnement (visible sinon dans `ps`)
	if apiKey == "" {
		slog.Error("la variable d'environnement API_KEY est obligatoire")
		os.Exit(1)
	}

	mailCfg, err := mail.FromEnv()
	if err != nil {
		slog.Error("configuration", "err", err)
		os.Exit(1)
	}

	conn, err := db.Open(*dsn)
	if err != nil {
		slog.Error("base de données", "err", err)
		os.Exit(1)
	}
	defer conn.Close()

	box, err := secrets.New(os.Getenv("SECRETS_KEY"))
	if err != nil {
		slog.Error("configuration", "err", err)
		os.Exit(1)
	}
	store := db.NewStore(conn)
	store.Secrets = box
	if err := store.UseIDKey(context.Background()); err != nil {
		slog.Error("clé des identifiants", "err", err)
		os.Exit(1)
	}

	api := httpapi.New(store, apiKey, *cors, mailCfg)
	api.DNSEnv = *dns
	// Le serveur DNS choisi dans Paramètres l'emporte sur DNS_SERVER.
	if stored, err := store.DNSSetting(context.Background()); err != nil {
		slog.Error("lecture du serveur DNS enregistré", "err", err)
	} else if addr, err := probe.DNSServerFor(probe.EffectiveDNS(stored, *dns)); err != nil {
		slog.Error("serveur DNS enregistré invalide", "err", err)
	} else {
		probe.SetDNSServer(addr)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      90 * time.Second, // > durée max d'un /api/probe
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go watchLoop(ctx, store, mailCfg)
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()

	slog.Info("API démarrée", "addr", *addr, "dns", cmp.Or(probe.DNSAddr(), "système"))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("serveur", "err", err)
		os.Exit(1)
	}
	slog.Info("API arrêtée")
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
