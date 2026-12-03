package db

import (
	"context"
	"os"
	"strings"
	"testing"

	"monitoring/internal/model"
)

func TestPresentationSetting(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s := NewStore(conn)
	ctx := context.Background()

	before, err := s.Presentation(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer s.SetPresentation(ctx, before) // la base de test reprend sa valeur

	// Sans ligne, le site est en mode interne.
	if _, err := conn.Exec(`DELETE FROM app_settings WHERE key = 'presentation'`); err != nil {
		t.Fatal(err)
	}
	if on, _ := s.Presentation(ctx); on {
		t.Fatal("sans réglage, la présentation doit être désactivée (mode interne)")
	}
	for _, want := range []bool{true, false, true} {
		if err := s.SetPresentation(ctx, want); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Presentation(ctx); err != nil || got != want {
			t.Fatalf("présentation = %v (%v), attendu %v", got, err, want)
		}
	}
	info, err := s.SiteInfo(ctx)
	if err != nil || !info.Presentation {
		t.Fatalf("SiteInfo = %+v (%v), présentation attendue active", info, err)
	}
}

func TestAdminStats(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s := NewStore(conn)
	ctx := context.Background()

	before, err := s.AdminStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	m := &model.Monitor{Name: "test-stats", URL: "https://test-stats.example/", Enabled: false}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(`DELETE FROM domains WHERE name = 'test-stats.example'`)

	after, err := s.AdminStats(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if after.Monitors.Total != before.Monitors.Total+1 || after.Monitors.Paused != before.Monitors.Paused+1 {
		t.Fatalf("URL : %+v avant, %+v après ; une URL en pause de plus attendue", before.Monitors, after.Monitors)
	}
	if after.Domains != before.Domains+1 {
		t.Fatalf("domaines : %d avant, %d après", before.Domains, after.Domains)
	}
	if after.Monitors.Total != after.Monitors.Active+after.Monitors.Paused {
		t.Fatalf("total des URL incohérent : %+v", after.Monitors)
	}
	if after.Subscribers.Total != after.Subscribers.Confirmed+after.Subscribers.Pending {
		t.Fatalf("abonnés incohérents : %+v", after.Subscribers)
	}
	if after.DatabaseBytes <= 0 {
		t.Fatal("taille de la base absente")
	}
	if after.Checks.Total < after.Checks.Last24h {
		t.Fatalf("mesures : total %d inférieur aux dernières 24 h (%d)", after.Checks.Total, after.Checks.Last24h)
	}
}

// Une seule page d'accueil par domaine ; le domaine qui en a une prend sa disponibilité comme celle du site.
func TestOneHomePerDomain(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s := NewStore(conn)
	ctx := context.Background()
	defer conn.Exec(`DELETE FROM domains WHERE name = 'test-home.example'`)

	a := &model.Monitor{Name: "Accueil", URL: "https://test-home.example/", Enabled: true, IsHome: true}
	b := &model.Monitor{Name: "Page produit", URL: "https://test-home.example/produit", Enabled: true}
	for _, m := range []*model.Monitor{a, b} {
		if err := s.CreateMonitor(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	b.IsHome = true
	if id, name, found, err := s.FindOtherHome(ctx, b); err != nil || !found || id != a.ID || name != "Accueil" {
		t.Fatalf("FindOtherHome = %d %q %v %v, attendu la page « Accueil » (n° %d)", id, name, found, err, a.ID)
	}
	if err := s.UpdateMonitor(ctx, b); err == nil || !strings.Contains(err.Error(), "idx_monitors_one_home") {
		t.Fatalf("un second accueil doit être refusé par l'index unique, erreur : %v", err)
	}
	// Retirer le statut à la première permet de le donner à la seconde.
	a.IsHome = false
	if err := s.UpdateMonitor(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateMonitor(ctx, b); err != nil {
		t.Fatal(err)
	}
	ds, err := s.ListDomains(ctx, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		if d.Name == "test-home.example" && d.UptimeSource != "home" {
			t.Fatalf("uptime_source = %q, attendu home", d.UptimeSource)
		}
	}
}
