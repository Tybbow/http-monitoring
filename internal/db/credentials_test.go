package db

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"monitoring/internal/model"
	"monitoring/internal/secrets"
)

func TestCredentialsAndRequestFields(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	box, _ := secrets.New("cle-de-test-assez-longue")
	s := NewStore(conn)
	s.Secrets = box
	ctx := context.Background()
	defer conn.Exec(`DELETE FROM domains WHERE name = 'test-cred.example'`)
	defer conn.Exec(`DELETE FROM credentials WHERE name LIKE 'test-cred-%'`)

	// Sans clé : refus net.
	if _, err := NewStore(conn).CreateCredential(ctx, CredentialInput{Name: "test-cred-x", Kind: "bearer", Secret: "x"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("sans SECRETS_KEY : %v", err)
	}

	c, err := s.CreateCredential(ctx, CredentialInput{Name: "test-cred-a", Kind: "basic", Username: "robot", Secret: "mot-de-passe"})
	if err != nil {
		t.Fatal(err)
	}
	var stored []byte
	conn.QueryRow(`SELECT secret FROM credentials WHERE id=$1`, c.ID).Scan(&stored)
	if strings.Contains(string(stored), "mot-de-passe") {
		t.Fatal("le secret est en clair dans la base")
	}
	if _, err := s.CreateCredential(ctx, CredentialInput{Name: "test-cred-a", Kind: "bearer", Secret: "x"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nom en double : %v", err)
	}
	for _, bad := range []CredentialInput{
		{Name: "", Kind: "bearer", Secret: "x"}, {Name: "test-cred-b", Kind: "autre", Secret: "x"},
		{Name: "test-cred-b", Kind: "basic", Secret: "x"}, {Name: "test-cred-b", Kind: "header", HeaderName: "X A", Secret: "x"},
		{Name: "test-cred-b", Kind: "bearer"},
	} {
		if _, err := s.CreateCredential(ctx, bad); !errors.Is(err, ErrInvalid) {
			t.Errorf("%+v devrait être refusé : %v", bad, err)
		}
	}

	// Une URL qui l'utilise : champs de requête relus tels quels, identifiant résolu.
	m := &model.Monitor{Name: "cred", URL: "https://test-cred.example/api", Method: "POST", Body: `{"a":1}`, BodyType: "json",
		Enabled: true, BrowserHeaders: false, TargetIP: "192.0.2.10", IPVersion: "4", InsecureTLS: true, CredentialID: &c.ID,
		ExpectedStatus: "200,204", BodyNotContains: "erreur", BodyRegex: "ok+", JSONChecks: "$.a == 1", ExpectedHeaders: "X-A: b"}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetMonitor(ctx, m.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.BodyType != "json" || got.BrowserHeaders || got.TargetIP != "192.0.2.10" || got.IPVersion != "4" || !got.InsecureTLS ||
		got.CredentialID == nil || *got.CredentialID != c.ID || got.ExpectedStatus != "200,204" ||
		got.BodyNotContains != "erreur" || got.BodyRegex != "ok+" || got.JSONChecks != "$.a == 1" || got.ExpectedHeaders != "X-A: b" {
		t.Fatalf("champs mal relus : %+v", got)
	}
	s.ResolveAuth(ctx, &got)
	if got.AuthErr != "" || got.Auth == nil || got.Auth.Secret != "mot-de-passe" || got.Auth.Username != "robot" {
		t.Fatalf("identifiant non résolu : %+v / %q", got.Auth, got.AuthErr)
	}
	// Mauvaise clé : rien n'est déchiffré, la requête ne devra pas partir.
	other := NewStore(conn)
	other.Secrets, _ = secrets.New("une-autre-cle-assez-longue")
	other.ResolveAuth(ctx, &got)
	if got.Auth != nil || got.AuthErr == "" {
		t.Fatalf("mauvaise clé : %+v / %q", got.Auth, got.AuthErr)
	}

	// Supprimer un identifiant utilisé est refusé, en nommant l'URL.
	if err := s.DeleteCredential(ctx, c.ID); !errors.Is(err, ErrInvalid) || !strings.Contains(err.Error(), "cred") {
		t.Fatalf("suppression d'un identifiant utilisé : %v", err)
	}
	// Modifier le secret relance les URL (updated_at) et le nouveau secret est servi.
	before := got.UpdatedAt
	if _, err := s.UpdateCredential(ctx, c.ID, CredentialInput{Name: "test-cred-a", Kind: "basic", Username: "robot", Secret: "nouveau"}); err != nil {
		t.Fatal(err)
	}
	after, _ := s.GetMonitor(ctx, m.ID)
	if !after.UpdatedAt.After(before) {
		t.Error("l'URL devrait être marquée modifiée")
	}
	s.ResolveAuth(ctx, &after)
	if after.Auth == nil || after.Auth.Secret != "nouveau" {
		t.Fatalf("nouveau secret non servi : %+v", after.Auth)
	}
	// Secret vide à la modification : conservé.
	if _, err := s.UpdateCredential(ctx, c.ID, CredentialInput{Name: "test-cred-a", Kind: "basic", Username: "robot2"}); err != nil {
		t.Fatal(err)
	}
	s.ResolveAuth(ctx, &after)
	if after.Auth.Secret != "nouveau" || after.Auth.Username != "robot2" {
		t.Fatalf("secret conservé : %+v", after.Auth)
	}

	// Plus utilisé : suppression possible.
	if err := s.DeleteMonitor(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteCredential(ctx, c.ID); err != nil {
		t.Fatalf("suppression : %v", err)
	}
}

func TestFindDuplicateDependsOnTargetIP(t *testing.T) {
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
	defer conn.Exec(`DELETE FROM domains WHERE name = 'test-dup-ip.example'`)

	m := &model.Monitor{Name: "a", URL: "https://test-dup-ip.example/", Method: "GET", TargetIP: "192.0.2.10", Enabled: false}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	same := *m
	same.ID = 0
	if _, _, found, err := s.FindDuplicate(ctx, &same); err != nil || !found {
		t.Errorf("même URL, même IP : doublon attendu (found=%v, err=%v)", found, err)
	}
	other := same
	other.TargetIP = "192.0.2.11"
	if _, _, found, err := s.FindDuplicate(ctx, &other); err != nil || found {
		t.Errorf("même URL, autre IP : pas un doublon (found=%v, err=%v)", found, err)
	}
	none := same
	none.TargetIP = ""
	if _, _, found, err := s.FindDuplicate(ctx, &none); err != nil || found {
		t.Errorf("même URL sans IP imposée : pas un doublon (found=%v, err=%v)", found, err)
	}
}
