// Checker : exécute périodiquement les monitors et stocke les résultats.
//
//	checker -db postgres://user:pass@host/db  # mode service (ou variable DATABASE_URL)
//	checker -probe https://example.com        # test ponctuel, sans base
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/model"
	"monitoring/internal/probe"
)

func main() {
	var (
		dsn       = flag.String("db", envOr("DATABASE_URL", "postgres://monitoring:monitoring@localhost:5432/monitoring?sslmode=disable"), "URL de connexion PostgreSQL")
		probeURL  = flag.String("probe", "", "exécute un check unique sur cette URL et quitte")
		syncEvery = flag.Duration("sync", 10*time.Second, "fréquence de relecture des monitors")
		retention = flag.Duration("retention", 30*24*time.Hour, "durée de conservation des checks")
		dnsName   = flag.String("dns", envOr("DNS_SERVER", ""), "serveur DNS : cloudflare ou google (vide = celui du système)")
	)
	flag.Parse()

	dnsServers := map[string]string{"cloudflare": "1.1.1.1:53", "google": "8.8.8.8:53"}
	if *dnsName != "" {
		addr, ok := dnsServers[strings.ToLower(*dnsName)]
		if !ok {
			fatal(fmt.Errorf("DNS_SERVER doit valoir cloudflare ou google (reçu %q)", *dnsName))
		}
		probe.DNSServer = addr
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *probeURL != "" {
		runOnce(ctx, *probeURL)
		return
	}

	conn, err := db.Open(*dsn)
	if err != nil {
		fatal(err)
	}
	defer conn.Close()

	slog.Info("checker démarré", "dns", probe.DNSServer)
	NewScheduler(db.NewStore(conn), *syncEvery, *retention).Run(ctx)
	slog.Info("checker arrêté")
}

func runOnce(ctx context.Context, url string) {
	m := model.Monitor{
		Name: url, URL: url, Method: "GET",
		IntervalSeconds: 60, TimeoutSeconds: 10, FollowRedirects: true,
	}
	c := probe.Run(ctx, m)
	fmt.Printf("URL        %s\n%s", url, c.Report())
	if !c.Success {
		os.Exit(1)
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func fatal(err error) {
	slog.Error("erreur fatale", "err", err)
	os.Exit(1)
}
