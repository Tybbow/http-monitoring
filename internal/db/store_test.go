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

func TestDomainIcons(t *testing.T) {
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

	m := &model.Monitor{Name: "icônes", URL: "https://test-icons.example/", Enabled: false} // en pause : le checker n'y touche pas
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(`DELETE FROM domains WHERE name = 'test-icons.example'`)
	id := m.DomainID

	due := func() bool {
		ts, err := s.IconsToRefresh(ctx, 1000)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range ts {
			if x.DomainID == id {
				if x.PageURL != m.URL {
					t.Errorf("page = %q ; attendu %q", x.PageURL, m.URL)
				}
				return true
			}
		}
		return false
	}
	ago := func(col, interval string) {
		if _, err := conn.Exec(`UPDATE domain_icons SET `+col+` = now() - $1::interval WHERE domain_id = $2`, interval, id); err != nil {
			t.Fatal(err)
		}
	}
	version := func() int64 {
		ds, err := s.ListDomains(ctx, id)
		if err != nil || len(ds) != 1 {
			t.Fatal(err, ds)
		}
		return ds[0].IconV
	}

	// Domaine jamais cherché : à traiter, sans image.
	if need, _ := s.NeedsIcon(ctx, id); !need || !due() || version() != 0 {
		t.Fatal("un nouveau domaine doit être à chercher")
	}
	if _, _, _, err := s.IconImage(ctx, id); err == nil {
		t.Fatal("pas d'image : erreur attendue")
	}

	// Rien trouvé : noté ; réessayé au bout d'un jour seulement.
	if err := s.IconNotFound(ctx, id); err != nil {
		t.Fatal(err)
	}
	if need, _ := s.NeedsIcon(ctx, id); !need {
		t.Error("sans image, la recherche reste à faire")
	}
	if due() {
		t.Error("recherche toute récente : pas encore à refaire")
	}
	ago("checked_at", "2 days")
	if !due() {
		t.Error("rien trouvé depuis 2 jours : à refaire")
	}

	// Trouvée automatiquement.
	a := model.Icon{URL: "https://test-icons.example/a.png", ContentType: "image/png", Data: []byte{1, 2, 3}}
	if err := s.SaveIcon(ctx, id, a, false); err != nil {
		t.Fatal(err)
	}
	data, ctype, _, err := s.IconImage(ctx, id)
	if err != nil || ctype != "image/png" || string(data) != "\x01\x02\x03" {
		t.Fatalf("image lue : %v %q %v", data, ctype, err)
	}
	if need, _ := s.NeedsIcon(ctx, id); need {
		t.Error("une icône trouvée n'est plus à chercher")
	}
	v := version()
	if v == 0 {
		t.Fatal("icon_v doit être renseigné")
	}
	if infos, _ := s.IconInfos(ctx, []model.ID{id}); infos[id].URL != a.URL || infos[id].Manual || infos[id].Version != v {
		t.Errorf("infos = %+v", infos[id])
	}
	// Renouvellement : après 6 jours rien, après 8 jours oui.
	ago("checked_at", "6 days")
	if due() {
		t.Error("icône trouvée il y a 6 jours : pas encore à renouveler")
	}
	ago("checked_at", "8 days")
	if !due() {
		t.Error("icône trouvée il y a 8 jours : à renouveler")
	}
	// Même image : la version (donc le cache du navigateur) ne bouge pas ; image différente : elle change.
	ago("updated_at", "1 hour")
	v = version()
	if err := s.SaveIcon(ctx, id, a, false); err != nil {
		t.Fatal(err)
	}
	if version() != v {
		t.Error("même image : la version ne doit pas changer")
	}
	b := model.Icon{URL: "https://test-icons.example/b.png", ContentType: "image/png", Data: []byte{9}}
	if err := s.SaveIcon(ctx, id, b, false); err != nil {
		t.Fatal(err)
	}
	if version() <= v {
		t.Error("image différente : la version doit augmenter")
	}
	// Une recherche sans résultat garde l'ancienne icône.
	if err := s.IconNotFound(ctx, id); err != nil {
		t.Fatal(err)
	}
	if data, _, _, err := s.IconImage(ctx, id); err != nil || string(data) != "\x09" {
		t.Error("l'icône connue doit être gardée")
	}

	// Saisie à la main : la recherche automatique ne la remplace plus et ne la relit plus.
	manual := model.Icon{URL: "https://test-icons.example/m.svg", ContentType: "image/svg+xml", Data: []byte("<svg/>")}
	if err := s.SaveIcon(ctx, id, manual, true); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveIcon(ctx, id, a, false); err != nil {
		t.Fatal(err)
	}
	if infos, _ := s.IconInfos(ctx, []model.ID{id}); infos[id].URL != manual.URL || !infos[id].Manual {
		t.Errorf("l'icône saisie a été remplacée : %+v", infos[id])
	}
	ago("checked_at", "90 days")
	if due() {
		t.Error("une icône saisie n'est jamais renouvelée")
	}
	if need, _ := s.NeedsIcon(ctx, id); need {
		t.Error("une icône saisie n'est jamais à chercher")
	}

	// Oubli : on repart de zéro.
	if err := s.ClearIcon(ctx, id); err != nil {
		t.Fatal(err)
	}
	if need, _ := s.NeedsIcon(ctx, id); !need || version() != 0 {
		t.Error("après ClearIcon, le domaine est à chercher")
	}
}

func TestSubscriptions(t *testing.T) {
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
	cleanup := func() {
		conn.Exec(`DELETE FROM domains WHERE name IN ('sub-a.example', 'sub-b.example')`)
		conn.Exec(`DELETE FROM subscribers WHERE email = 'lea@sub.example'`)
	}
	cleanup()
	defer cleanup()
	a := &model.Monitor{Name: "a", URL: "https://sub-a.example/", Enabled: true}
	b := &model.Monitor{Name: "b", URL: "https://sub-b.example/", Enabled: true}
	for _, m := range []*model.Monitor{a, b} {
		if err := s.CreateMonitor(ctx, m); err != nil {
			t.Fatal(err)
		}
	}

	r1, err := s.Subscribe(ctx, "lea@sub.example", a.DomainID, false, "t1")
	if err != nil || !r1.Created || !r1.Added || r1.Domain != "sub-a.example" || r1.Subscriber.Confirmed {
		t.Fatalf("première inscription : %+v, %v", r1, err)
	}
	r2, err := s.Subscribe(ctx, "lea@sub.example", a.DomainID, false, "t2")
	if err != nil || r2.Created || r2.Added || r2.Subscriber.Token != "t1" {
		t.Fatalf("inscription répétée : le jeton d'origine est gardé, rien d'ajouté : %+v, %v", r2, err)
	}
	if _, err := s.Subscribe(ctx, "lea@sub.example", b.DomainID, false, "t3"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Subscribe(ctx, "lea@sub.example", 999999999, false, "t4"); err == nil {
		t.Error("un domaine inexistant doit être refusé")
	}
	if c, _ := s.ConfirmedSubscribers(ctx); containsEmail(c, "lea@sub.example") {
		t.Error("une adresse non confirmée ne doit pas recevoir d'alertes")
	}
	if err := s.ConfirmSubscriber(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	sub, err := s.SubscriberByToken(ctx, "t1")
	if err != nil || !sub.Confirmed || len(sub.Domains) != 2 {
		t.Fatalf("après confirmation : %+v, %v", sub, err)
	}
	if err := s.Unsubscribe(ctx, "t1", a.DomainID); err != nil {
		t.Fatal(err)
	}
	if sub, _ = s.SubscriberByToken(ctx, "t1"); len(sub.Domains) != 1 || sub.Domains[0].Name != "sub-b.example" {
		t.Fatalf("désabonnement d'un domaine : %+v", sub)
	}
	if err := s.Unsubscribe(ctx, "t1", b.DomainID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SubscriberByToken(ctx, "t1"); err == nil {
		t.Error("un abonné qui ne suit plus rien doit être supprimé")
	}
}

func containsEmail(list []model.Subscriber, email string) bool {
	for _, s := range list {
		if s.Email == email {
			return true
		}
	}
	return false
}
