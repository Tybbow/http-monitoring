package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/mail"
	"monitoring/internal/mail/mailtest"
	"monitoring/internal/model"
)

// Base de test dédiée (TEST_DATABASE_URL), jamais celle de production : le test crée et supprime ses données.
func TestNotifyOnce(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	store := db.NewStore(conn)
	ctx := context.Background()
	cleanup := func() {
		conn.Exec(`DELETE FROM domains WHERE name IN ('notif-a.example', 'notif-b.example')`)
		conn.Exec(`DELETE FROM subscribers WHERE email LIKE '%@notif.example'`)
	}
	cleanup()
	defer cleanup()

	mk := func(name, url string) model.Monitor {
		m := model.Monitor{Name: name, URL: url, Enabled: true, AlertEnabled: true, FailureThreshold: 3}
		if err := store.CreateMonitor(ctx, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	a1, a2 := mk("Accueil", "https://notif-a.example/"), mk("API", "https://notif-a.example/api")
	b1 := mk("Accueil", "https://notif-b.example/")
	since := time.Now().Add(-3 * time.Minute)
	// Dernière requête de a1 : sans réponse, arrêtée pendant la négociation TLS.
	if err := store.InsertCheck(ctx, &model.Check{MonitorID: a1.ID, CheckedAt: time.Now(), Error: "timeout",
		DNSMs: 12, ConnectMs: 30, TLSMs: 10000, TotalMs: 10042}); err != nil {
		t.Fatal(err)
	}
	for _, m := range []model.Monitor{a1, a2, b1} {
		if err := store.StartIncident(ctx, m.ID, "down", "timeout", since); err != nil {
			t.Fatal(err)
		}
	}
	sub := func(email string, domainID model.ID, all, confirm bool) {
		res, err := store.Subscribe(ctx, email, domainID, all, mail.Token())
		if err != nil {
			t.Fatal(err)
		}
		if confirm {
			if err := store.ConfirmSubscriber(ctx, res.Subscriber.Token); err != nil {
				t.Fatal(err)
			}
		}
	}
	sub("ana@notif.example", a1.DomainID, false, true) // domaine A seulement
	sub("tout@notif.example", 0, true, true)           // tous les domaines
	sub("pas-confirme@notif.example", b1.DomainID, false, false)

	srv := mailtest.Start(t)
	cfg := mail.Config{Host: srv.Host, Port: srv.Port, From: "notification@notif.example", FromName: "Monitoring",
		PublicURL: "https://monitoring.notif.example", Location: time.UTC}

	if err := notifyOnce(ctx, store, cfg); err != nil {
		t.Fatal(err)
	}
	got := map[string]mailtest.Msg{}
	for _, m := range srv.Messages() {
		got[m.To[0]] = m
	}
	if len(got) != 2 {
		t.Fatalf("2 mails attendus (pas d'envoi à une adresse non confirmée), reçus : %v", keys(got))
	}
	ana := got["ana@notif.example"]
	body := ana.Body()
	for _, want := range []string{
		"Panne : notif-a.example", "Accueil\n  https://notif-a.example/", "API\n  https://notif-a.example/api",
		"(3 échecs de suite)", "Cause : timeout, bloqué à l'étape TLS", "Mesures : DNS 12 ms, Connexion 30 ms, TLS 10,0 s",
		"Détail : https://monitoring.notif.example/monitors/", "Gérer ou arrêter ces alertes : https://monitoring.notif.example/abonnement?jeton=",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("mail d'Ana sans %q :\n%s", want, body)
		}
	}
	if strings.Contains(body, "notif-b.example") {
		t.Errorf("Ana ne suit pas notif-b.example :\n%s", body)
	}
	if s := got["tout@notif.example"].Body(); !strings.Contains(s, "Panne : notif-a.example") || !strings.Contains(s, "Panne : notif-b.example") {
		t.Errorf("l'abonné à tous les domaines doit recevoir les deux :\n%s", s)
	}
	if n, _ := store.PendingNotices(ctx); len(n) != 0 {
		t.Fatalf("incidents encore en attente : %d", len(n))
	}

	// Second passage sans nouveauté : aucun mail.
	if err := notifyOnce(ctx, store, cfg); err != nil {
		t.Fatal(err)
	}
	if n := len(srv.Messages()); n != 2 {
		t.Fatalf("aucun nouveau mail attendu, total %d", n)
	}

	// Retour à la normale de a1 : un mail « Rétabli » pour Ana et pour l'abonné à tout.
	open, err := store.OpenIncident(ctx, a1.ID)
	if err != nil || open == nil {
		t.Fatal("incident de a1 introuvable", err)
	}
	if err := store.ResolveIncident(ctx, open.ID, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := notifyOnce(ctx, store, cfg); err != nil {
		t.Fatal(err)
	}
	msgs := srv.Messages()[2:]
	if len(msgs) != 2 {
		t.Fatalf("2 mails « Rétabli » attendus, reçus %d", len(msgs))
	}
	for _, m := range msgs {
		if !strings.Contains(m.Body(), "Rétabli : notif-a.example") || !strings.Contains(m.Body(), "après 3 min de panne") {
			t.Errorf("mail de retour inattendu :\n%s", m.Body())
		}
	}
}

func TestAlertSubject(t *testing.T) {
	n := func(id model.ID, d string) db.Notice { return db.Notice{DomainID: id, Domain: d} }
	cases := []struct {
		opens, resolves []db.Notice
		want            string
	}{
		{[]db.Notice{n(1, "a.fr")}, nil, "Panne : a.fr"},
		{[]db.Notice{n(1, "a.fr"), n(1, "a.fr")}, nil, "Panne : a.fr (2 URL)"},
		{[]db.Notice{n(1, "a.fr"), n(2, "b.fr"), n(3, "c.fr"), n(4, "d.fr")}, nil, "Panne : 4 domaines (a.fr, b.fr, c.fr, …)"},
		{nil, []db.Notice{n(1, "a.fr")}, "Rétabli : a.fr"},
		{[]db.Notice{n(1, "a.fr")}, []db.Notice{n(2, "b.fr")}, "Panne : a.fr - rétabli : b.fr"},
	}
	for _, c := range cases {
		if got := alertSubject(c.opens, c.resolves, nil, false, 0); got != c.want {
			t.Errorf("alertSubject = %q, attendu %q", got, c.want)
		}
	}
	if got := alertSubject([]db.Notice{n(1, "a.fr")}, nil, nil, true, 12); got != "Panne générale probable : 12 domaines en panne" {
		t.Errorf("panne générale : %q", got)
	}
}

func keys(m map[string]mailtest.Msg) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
