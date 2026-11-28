package db

import (
	"context"
	"os"
	"testing"

	"monitoring/internal/model"
)

func TestDomainGrouping(t *testing.T) {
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

	urls := []string{
		"https://test-grp.example/",
		"https://TEST-GRP.example:8443/api/health", // même domaine : casse et port ignorés
		"https://other-grp.example/",
	}
	for _, u := range urls {
		m := &model.Monitor{Name: u, URL: u, Enabled: true}
		if err := s.CreateMonitor(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	defer conn.Exec(`DELETE FROM domains WHERE name IN ('test-grp.example','other-grp.example')`)

	rows, err := conn.Query(`SELECT d.name, COUNT(m.id) FROM domains d JOIN monitors m ON m.domain_id=d.id
		WHERE d.name IN ('test-grp.example','other-grp.example') GROUP BY d.name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]int{}
	for rows.Next() {
		var n string
		var c int
		rows.Scan(&n, &c)
		got[n] = c
	}
	if got["test-grp.example"] != 2 || got["other-grp.example"] != 1 || len(got) != 2 {
		t.Fatalf("regroupement inattendu: %v", got)
	}
	if _, err := DomainOf("ftp://x.com"); err == nil {
		t.Error("ftp:// devrait être refusé")
	}
}

func TestDomainOfIgnoreWWW(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.microsoft.com/":      "microsoft.com",
		"https://Microsoft.com:8443/x":    "microsoft.com",
		"https://www.learn.microsoft.com": "learn.microsoft.com",
		"https://api.exemple.fr/":         "api.exemple.fr",
		"https://www.com/":                "www.com", // « www » seul reste un nom
	} {
		if got, err := DomainOf(in); err != nil || got != want {
			t.Errorf("DomainOf(%q) = %q, %v ; attendu %q", in, got, err, want)
		}
	}
}

func TestCanonicalURL(t *testing.T) {
	same := [][2]string{
		{"https://Exemple.fr", "https://exemple.fr/"},
		{"HTTPS://exemple.fr/a?x=1#haut", "https://exemple.fr/a?x=1"},
	}
	for _, p := range same {
		if canonicalURL(p[0]) != canonicalURL(p[1]) {
			t.Errorf("%q et %q devraient être identiques", p[0], p[1])
		}
	}
	if canonicalURL("https://exemple.fr/a") == canonicalURL("https://exemple.fr/b") {
		t.Error("deux chemins différents ne sont pas des doublons")
	}
	if canonicalURL("https://exemple.fr/") == canonicalURL("https://www.exemple.fr/") {
		t.Error("www.exemple.fr et exemple.fr restent deux URL distinctes")
	}
}
