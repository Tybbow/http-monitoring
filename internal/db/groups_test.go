package db

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"monitoring/internal/model"
)

func TestGroups(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	s := NewStore(conn)
	ctx := context.Background()
	clean := func() {
		conn.Exec(`DELETE FROM domain_groups WHERE name LIKE 'test-groupe%'`)
		conn.Exec(`DELETE FROM domains WHERE name LIKE 'test-groupe-%.example'`)
	}
	clean()
	t.Cleanup(clean)

	var doms []model.ID
	for _, n := range []string{"a", "b", "c"} {
		m := &model.Monitor{Name: n, URL: "https://test-groupe-" + n + ".example/", Enabled: true}
		if err := s.CreateMonitor(ctx, m); err != nil {
			t.Fatal(err)
		}
		doms = append(doms, m.DomainID)
	}

	g, err := s.CreateGroup(ctx, "  test-groupe   Production ")
	if err != nil || g.Name != "test-groupe Production" || len(g.DomainIDs) != 0 {
		t.Fatalf("création : %+v %v (espaces de début, de fin et doublons retirés)", g, err)
	}
	if _, err := s.CreateGroup(ctx, "TEST-GROUPE PRODUCTION"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nom en double (majuscules comprises) : %v, attendu ErrInvalid", err)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("x", 61)} {
		if _, err := s.CreateGroup(ctx, bad); !errors.Is(err, ErrInvalid) {
			t.Fatalf("nom %q : %v, attendu ErrInvalid", bad, err)
		}
	}
	g2, err := s.CreateGroup(ctx, "test-groupe Clients")
	if err != nil {
		t.Fatal(err)
	}

	// Renommer : mêmes règles qu'à la création, les domaines restent, un changement de casse de son propre nom est permis.
	if r, err := s.RenameGroup(ctx, g2.ID, " test-groupe   Partenaires "); err != nil || r.Name != "test-groupe Partenaires" {
		t.Fatalf("renommage : %+v %v", r, err)
	}
	if r, err := s.RenameGroup(ctx, g2.ID, "TEST-GROUPE PARTENAIRES"); err != nil || r.Name != "TEST-GROUPE PARTENAIRES" {
		t.Fatalf("même nom, autre casse : %+v %v", r, err)
	}
	if _, err := s.RenameGroup(ctx, g2.ID, "test-groupe production"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nom d'un autre groupe : %v, attendu ErrInvalid", err)
	}
	if _, err := s.RenameGroup(ctx, g2.ID, "  "); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nom vide : %v, attendu ErrInvalid", err)
	}
	if _, err := s.RenameGroup(ctx, model.ID(999999999), "test-groupe Autre"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("groupe inconnu : %v, attendu sql.ErrNoRows", err)
	}
	if _, err := s.RenameGroup(ctx, g2.ID, "test-groupe Clients"); err != nil {
		t.Fatal(err)
	}

	// Remplacer les domaines : ajouter, retirer, vider. Un domaine peut être dans plusieurs groupes.
	got, err := s.SetGroupDomains(ctx, g.ID, []model.ID{doms[0], doms[1], doms[0]}) // doublon ignoré
	if err != nil || len(got.DomainIDs) != 2 {
		t.Fatalf("deux domaines : %+v %v", got, err)
	}
	if _, err := s.SetGroupDomains(ctx, g2.ID, []model.ID{doms[1], doms[2]}); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.SetGroupDomains(ctx, g.ID, []model.ID{doms[1]}); !slices.Equal(got.DomainIDs, []model.ID{doms[1]}) {
		t.Fatalf("après retrait : %v", got.DomainIDs)
	}
	if _, err := s.SetGroupDomains(ctx, g.ID, []model.ID{doms[1], model.ID(999999999)}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("domaine inconnu : %v, attendu ErrInvalid", err)
	}
	if _, err := s.SetGroupDomains(ctx, model.ID(999999999), nil); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("groupe inconnu : %v, attendu sql.ErrNoRows", err)
	}

	list, err := s.ListGroups(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	members := map[string][]model.ID{}
	for _, x := range list {
		if strings.HasPrefix(x.Name, "test-groupe") {
			names = append(names, x.Name)
			members[x.Name] = x.DomainIDs
		}
	}
	if !slices.Equal(names, []string{"test-groupe Clients", "test-groupe Production"}) {
		t.Fatalf("ordre ou contenu de la liste : %v", names)
	}
	if len(members["test-groupe Clients"]) != 2 || len(members["test-groupe Production"]) != 1 {
		t.Fatalf("membres : %v", members)
	}

	// Supprimer un domaine le retire des groupes. Supprimer un groupe ne touche pas aux domaines.
	if _, err := conn.Exec(`DELETE FROM domains WHERE id = $1`, doms[2]); err != nil {
		t.Fatal(err)
	}
	list, _ = s.ListGroups(ctx)
	for _, x := range list {
		if x.Name == "test-groupe Clients" && !slices.Equal(x.DomainIDs, []model.ID{doms[1]}) {
			t.Fatalf("après suppression du domaine : %v", x.DomainIDs)
		}
	}
	if err := s.DeleteGroup(ctx, g2.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteGroup(ctx, g2.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("second DELETE : %v, attendu sql.ErrNoRows", err)
	}
	var n int
	conn.QueryRow(`SELECT count(*) FROM domains WHERE id = $1`, doms[1]).Scan(&n)
	if n != 1 {
		t.Fatal("la suppression du groupe a supprimé un domaine")
	}
}
