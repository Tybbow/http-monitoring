// Checker : exécute périodiquement les monitors et stocke les résultats.
//
//	checker -db postgres://user:pass@host/db  # mode service (ou variable DATABASE_URL)
//	checker -probe https://example.com        # test ponctuel, sans base
package main

import (
	"cmp"
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/mail"
	"monitoring/internal/model"
	"monitoring/internal/probe"
	"monitoring/internal/secrets"
)

func main() {
	var (
		dsn       = flag.String("db", envOr("DATABASE_URL", "postgres://monitoring:monitoring@localhost:5432/monitoring?sslmode=disable"), "URL de connexion PostgreSQL")
		probeURL  = flag.String("probe", "", "exécute un check unique sur cette URL et quitte")
		syncEvery = flag.Duration("sync", 10*time.Second, "fréquence de relecture des monitors")
		retention = flag.Duration("retention", 30*24*time.Hour, "durée de conservation des checks")
		dnsName   = flag.String("dns", envOr("DNS_SERVER", ""), "serveur DNS : systeme (défaut hors Docker), cloudflare, google ou adresse IP")
	)
	flag.Parse()

	addr, err := probe.DNSServerFor(*dnsName)
	if err != nil {
		fatal(err)
	}
	probe.SetDNSServer(addr)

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

	mailCfg, err := mail.FromEnv()
	if err != nil {
		fatal(err)
	}
	if mailCfg.Configured() {
		slog.Info("mails d'alerte activés", "serveur", mailCfg.Host, "port", mailCfg.Port, "expéditeur", mailCfg.From)
	} else {
		slog.Info("mails d'alerte désactivés (SMTP_HOST non défini)")
	}

	slog.Info("checker démarré", "dns", cmp.Or(probe.DNSAddr(), "système"))
	box, err := secrets.New(os.Getenv("SECRETS_KEY"))
	if err != nil {
		fatal(err)
	}
	store := db.NewStore(conn)
	if err := store.UseIDKey(context.Background()); err != nil {
		slog.Error("clé des identifiants", "err", err)
		os.Exit(1)
	}
	store.Secrets = box
	icons, notices, channels := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() { iconLoop(ctx, store); close(icons) }()
	go func() { notifyLoop(ctx, store, mailCfg); close(notices) }()
	go func() { channelLoop(ctx, store, mailCfg); close(channels) }()
	sched := NewScheduler(store, *syncEvery, *retention)
	sched.DNSEnv = *dnsName
	sched.Run(ctx)
	<-icons
	<-notices
	<-channels
	slog.Info("checker arrêté")
}

func runOnce(ctx context.Context, url string) {
	m := model.Monitor{
		Name: url, URL: url, Method: "GET",
		IntervalSeconds: 60, TimeoutSeconds: 10, FollowRedirects: true, BrowserHeaders: true,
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
