package httpapi

import (
	"encoding/json"
	"mime"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/mail"
	"monitoring/internal/mail/mailtest"
	"monitoring/internal/model"
)

func TestGroupsAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	store := db.NewStore(conn)
	if err := model.UseIDKey([]byte("une-clé-de-test-assez-longue")); err != nil {
		t.Fatal(err)
	}
	clean := func() {
		conn.Exec(`DELETE FROM domain_groups WHERE name LIKE 'test-api-groupe%'`)
		conn.Exec(`DELETE FROM domains WHERE name = 'test-api-groupe.example'`)
	}
	clean()
	t.Cleanup(clean)
	m := &model.Monitor{Name: "g", URL: "https://test-api-groupe.example/", Enabled: true}
	if err := store.CreateMonitor(t.Context(), m); err != nil {
		t.Fatal(err)
	}
	dom := m.DomainID.String()

	s := New(store, "k", "", mail.Config{})
	call := func(method, path, body string) (int, []byte) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-API-Key", "k")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		return w.Code, w.Body.Bytes()
	}

	code, raw := call("POST", "/api/groups", `{"name":"test-api-groupe A"}`)
	var g struct {
		ID        string   `json:"id"`
		Name      string   `json:"name"`
		DomainIDs []string `json:"domain_ids"`
	}
	if json.Unmarshal(raw, &g); code != 201 || g.ID == "" || g.DomainIDs == nil || len(g.DomainIDs) != 0 {
		t.Fatalf("création : %d %s (domain_ids doit être une liste vide, pas null)", code, raw)
	}
	if code, raw = call("POST", "/api/groups", `{"name":"TEST-API-GROUPE a"}`); code != 400 || !strings.Contains(string(raw), "déjà") {
		t.Fatalf("nom en double : %d %s", code, raw)
	}
	if code, _ = call("POST", "/api/groups", `{"name":""}`); code != 400 {
		t.Fatalf("nom vide : %d", code)
	}
	if code, _ = call("POST", "/api/groups", `{"name":"x","autre":1}`); code != 400 {
		t.Fatalf("champ inconnu : %d", code)
	}

	if code, raw = call("PATCH", "/api/groups/"+g.ID, `{"name":"test-api-groupe B"}`); code != 200 || !strings.Contains(string(raw), "test-api-groupe B") {
		t.Fatalf("renommage : %d %s", code, raw)
	}
	if code, _ = call("PATCH", "/api/groups/"+g.ID, `{"name":""}`); code != 400 {
		t.Fatalf("renommage en nom vide : %d", code)
	}
	if code, _ = call("PATCH", "/api/groups/AAAAAAAAAA", `{"name":"x"}`); code != 404 {
		t.Fatalf("renommage d'un groupe inconnu : %d", code)
	}
	if code, raw = call("PUT", "/api/groups/"+g.ID+"/domains", `{"domain_ids":["`+dom+`"]}`); code != 200 || !strings.Contains(string(raw), dom) {
		t.Fatalf("ajout du domaine : %d %s", code, raw)
	}
	if code, _ = call("PUT", "/api/groups/"+g.ID+"/domains", `{"domain_ids":["AAAAAAAAAA"]}`); code != 400 {
		t.Fatalf("domaine inconnu : %d", code)
	}
	if code, _ = call("PUT", "/api/groups/AAAAAAAAAA/domains", `{"domain_ids":[]}`); code != 404 {
		t.Fatalf("groupe inconnu : %d", code)
	}
	if code, _ = call("PUT", "/api/groups/12/domains", `{"domain_ids":[]}`); code != 404 {
		t.Fatalf("identifiant qui est un nombre : %d, attendu 404", code)
	}

	code, raw = call("GET", "/api/groups", "")
	var list []struct {
		ID        string   `json:"id"`
		DomainIDs []string `json:"domain_ids"`
	}
	json.Unmarshal(raw, &list)
	found := false
	for _, x := range list {
		if x.ID == g.ID {
			found = len(x.DomainIDs) == 1 && x.DomainIDs[0] == dom
		}
	}
	if code != 200 || !found {
		t.Fatalf("liste : %d %s", code, raw)
	}

	if code, _ = call("DELETE", "/api/groups/"+g.ID, ""); code != 204 {
		t.Fatalf("suppression : %d", code)
	}
	if code, _ = call("DELETE", "/api/groups/"+g.ID, ""); code != 404 {
		t.Fatalf("seconde suppression : %d", code)
	}
	if code, _ = call("GET", "/api/domains/"+dom, ""); code != 200 {
		t.Fatalf("le domaine a disparu avec le groupe : %d", code)
	}
}

// Alertes d'un groupe, incidents, état global et historique.
func TestGroupAlertsAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	store := db.NewStore(conn)
	if err := model.UseIDKey([]byte("une-clé-de-test-assez-longue")); err != nil {
		t.Fatal(err)
	}
	clean := func() {
		conn.Exec(`DELETE FROM domain_groups WHERE name LIKE 'test-api-alertes%'`)
		conn.Exec(`DELETE FROM domains WHERE name IN ('test-api-al-a.example', 'test-api-al-b.example', 'test-api-al-c.example')`)
	}
	clean()
	t.Cleanup(clean)
	ctx := t.Context()
	var mons []*model.Monitor
	for _, n := range []string{"a", "b"} {
		m := &model.Monitor{Name: n, URL: "https://test-api-al-" + n + ".example/", Enabled: true, FailureThreshold: 3}
		if err := store.CreateMonitor(ctx, m); err != nil {
			t.Fatal(err)
		}
		mons = append(mons, m)
	}
	add := func(m *model.Monitor, ok bool) {
		c := model.Check{MonitorID: m.ID, CheckedAt: time.Now(), Success: ok, StatusCode: 200, TotalMs: 40}
		if !ok {
			c.StatusCode, c.Error = 503, "statut 503"
		}
		if err := store.InsertCheck(ctx, &c); err != nil {
			t.Fatal(err)
		}
	}
	add(mons[0], false) // A : en panne
	add(mons[1], true)  // B : en ligne

	s := New(store, "k", "", mail.Config{})
	call := func(method, path, body string, key bool) (int, []byte) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if key { // l'API exige toujours la clé : c'est le relais web qui décide ce qu'un visiteur peut appeler
			req.Header.Set("X-API-Key", "k")
		}
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		return w.Code, w.Body.Bytes()
	}
	code, raw := call("POST", "/api/groups", `{"name":"test-api-alertes A"}`, true)
	var g model.Group
	if json.Unmarshal(raw, &g); code != 201 || g.Alerts.DownDomain != "any" || g.Alerts.Down {
		t.Fatalf("création : %d %s", code, raw)
	}
	id := g.ID.String()
	doms := `{"domain_ids":["` + mons[0].DomainID.String() + `","` + mons[1].DomainID.String() + `"]}`
	if code, raw = call("PUT", "/api/groups/"+id+"/domains", doms, true); code != 200 {
		t.Fatalf("domaines : %d %s", code, raw)
	}

	// Règles : les champs absents gardent leur valeur, une règle inconnue est refusée, la clé est obligatoire.
	if code, _ = call("PUT", "/api/groups/"+id+"/alerts", `{"down":true}`, false); code != 401 {
		t.Fatalf("sans clé : %d, attendu 401", code)
	}
	if code, raw = call("PUT", "/api/groups/"+id+"/alerts", `{"down":true,"down_group":"all"}`, true); code != 200 {
		t.Fatalf("règles : %d %s", code, raw)
	}
	json.Unmarshal(raw, &g)
	if !g.Alerts.Down || g.Alerts.DownGroup != "all" || g.Alerts.DownDomain != "any" || g.Alerts.Slow {
		t.Fatalf("règles relues : %+v", g.Alerts)
	}
	if code, _ = call("PUT", "/api/groups/"+id+"/alerts", `{"down_group":"peut-etre"}`, true); code != 400 {
		t.Fatalf("règle inconnue : %d, attendu 400", code)
	}
	if code, _ = call("PUT", "/api/groups/"+id+"/alerts", `{"autre":1}`, true); code != 400 {
		t.Fatalf("champ inconnu : %d, attendu 400", code)
	}
	if code, _ = call("PUT", "/api/groups/"+model.ID(999999999).String()+"/alerts", `{}`, true); code != 404 {
		t.Fatalf("groupe inconnu : %d, attendu 404", code)
	}

	// État global : en ET, un seul domaine en panne ne suffit pas, le décompte le dit quand même.
	type overview struct {
		ID              string `json:"id"`
		Domains         int    `json:"domains"`
		Monitors        int    `json:"monitors"`
		Status          string `json:"status"`
		DomainsDown     int    `json:"domains_down"`
		DomainsDegraded int    `json:"domains_degraded"`
		OpenIncident    string `json:"open_incident"`
		Counts          struct{ Up, Down int }
	}
	find := func() overview {
		code, raw := call("GET", "/api/groups/overview", "", true)
		var list []overview
		if code != 200 || json.Unmarshal(raw, &list) != nil {
			t.Fatalf("overview : %d %s", code, raw)
		}
		for _, o := range list {
			if o.ID == id {
				return o
			}
		}
		t.Fatalf("groupe absent : %s", raw)
		return overview{}
	}
	// Une URL en panne compte aussi comme « lente ou pire » : avec la règle de lenteur par défaut (OU), le groupe est ambre.
	if o := find(); o.Domains != 2 || o.Monitors != 2 || o.Status != "degraded" || o.DomainsDown != 1 || o.OpenIncident != "" {
		t.Fatalf("ET sur la panne : %+v", o)
	}
	call("PUT", "/api/groups/"+id+"/alerts", `{"slow_group":"all"}`, true) // ET aussi sur la lenteur : rien à signaler
	if o := find(); o.Status != "up" || o.DomainsDown != 1 {
		t.Fatalf("ET partout : %+v", o)
	}
	call("PUT", "/api/groups/"+id+"/alerts", `{"down_group":"any","slow_group":"any"}`, true) // OU : un domaine suffit
	if o := find(); o.Status != "down" || o.DomainsDown != 1 {
		t.Fatalf("OU : %+v", o)
	}

	// Un domaine qui n'est dans aucun groupe apparaît sous « Sans groupe » (identifiant 0, jamais un vrai groupe).
	loose := &model.Monitor{Name: "c", URL: "https://test-api-al-c.example/", Enabled: true, FailureThreshold: 3}
	if err := store.CreateMonitor(ctx, loose); err != nil {
		t.Fatal(err)
	}
	code, raw = call("GET", "/api/groups/overview", "", true)
	var all []struct {
		Name      string `json:"name"`
		Ungrouped bool   `json:"ungrouped"`
		Domains   int    `json:"domains"`
	}
	json.Unmarshal(raw, &all)
	var sawLoose bool
	for _, o := range all {
		if o.Ungrouped {
			sawLoose = o.Name == "Sans groupe" && o.Domains >= 1
		}
	}
	if code != 200 || !sawLoose {
		t.Fatalf("entrée « Sans groupe » absente : %d %s", code, raw)
	}
	if code, raw = call("GET", "/api/groups/series?range=24h&points=24", "", true); code != 200 || !strings.Contains(string(raw), `"id"`) {
		t.Fatalf("séries avec « Sans groupe » : %d %s", code, raw)
	}

	// Incidents de groupe : lecture libre, filtrable par groupe et par état.
	if err := store.StartGroupIncident(ctx, g.ID, "down", "1 domaine sur 2 : test-api-al-a.example", time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if o := find(); o.OpenIncident != "down" {
		t.Fatalf("incident ouvert absent de l'état : %+v", o)
	}
	code, raw = call("GET", "/api/groups/incidents?status=open&group_id="+id, "", true)
	var inc []model.GroupIncident
	if json.Unmarshal(raw, &inc); code != 200 || len(inc) != 1 || inc[0].Kind != "down" || inc[0].GroupName != "test-api-alertes A" || inc[0].ResolvedAt != nil {
		t.Fatalf("incidents : %d %s", code, raw)
	}
	if code, raw = call("GET", "/api/groups/incidents?status=resolved&group_id="+id, "", true); code != 200 || strings.TrimSpace(string(raw)) != "[]" {
		t.Fatalf("incidents résolus : %d %s", code, raw)
	}

	// Historique : une série par groupe, somme des comptes de ses domaines.
	code, raw = call("GET", "/api/groups/series?range=24h&points=24", "", true)
	// L'identifiant de « Sans groupe » (0) n'est pas celui d'un vrai groupe : on lit les identifiants comme du texte.
	var series []struct {
		ID      string `json:"id"`
		Buckets []struct {
			Checks    int `json:"checks"`
			Successes int `json:"successes"`
		} `json:"buckets"`
	}
	if json.Unmarshal(raw, &series) != nil || code != 200 || len(series) < 2 { // la base de test peut contenir d'autres groupes
		t.Fatalf("séries : %d %.200s (un groupe et « Sans groupe » attendus)", code, raw)
	}
	var checks, ok int
	for _, x := range series {
		if x.ID != id {
			continue
		}
		for _, b := range x.Buckets {
			checks += b.Checks
			ok += b.Successes
		}
	}
	if checks != 2 || ok != 1 {
		t.Fatalf("historique du groupe : %d requêtes dont %d réussies, attendu 2 dont 1", checks, ok)
	}
}

// S'abonner aux incidents d'un groupe : inscription, mail de confirmation, page des liens, désinscription.
func TestSubscribeToGroupAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	store := db.NewStore(conn)
	if err := model.UseIDKey([]byte("une-clé-de-test-assez-longue")); err != nil {
		t.Fatal(err)
	}
	clean := func() {
		conn.Exec(`DELETE FROM domain_groups WHERE name LIKE 'test-api-abo%'`)
		conn.Exec(`DELETE FROM subscribers WHERE email LIKE '%@abo-groupe.example'`)
	}
	clean()
	t.Cleanup(clean)
	g, err := store.CreateGroup(t.Context(), "test-api-abo Production")
	if err != nil {
		t.Fatal(err)
	}
	srv := mailtest.Start(t)
	s := New(store, "k", "", mail.Config{Host: srv.Host, Port: srv.Port, From: "n@abo-groupe.example", PublicURL: "https://suivi.example", Location: time.UTC})
	call := func(method, path, body string) (int, []byte) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-API-Key", "k")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		return w.Code, w.Body.Bytes()
	}
	code, raw := call("POST", "/api/subscriptions", `{"email":"ana@abo-groupe.example","group_id":"`+g.ID.String()+`"}`)
	if code != 200 || !strings.Contains(string(raw), `"pending"`) {
		t.Fatalf("inscription : %d %s", code, raw)
	}
	msgs := srv.Messages()
	if len(msgs) != 1 || !strings.Contains(msgs[0].Body(), "à chaque panne du groupe « test-api-abo Production »") {
		t.Fatalf("mail de confirmation : %d message(s) %v", len(msgs), msgs)
	}
	// Le sujet est codé (RFC 2047) : on le décode avant de le lire.
	if subj, err := new(mime.WordDecoder).DecodeHeader(msgs[0].Header("Subject")); err != nil || subj != "Confirmez vos alertes pour le groupe « test-api-abo Production »" {
		t.Fatalf("sujet : %q %v", subj, err)
	}
	if code, _ = call("POST", "/api/subscriptions", `{"email":"ana@abo-groupe.example","group_id":"`+model.ID(999999999).String()+`"}`); code != 404 {
		t.Fatalf("groupe inconnu : %d, attendu 404", code)
	}
	subs, _ := store.ListSubscribers(t.Context())
	var token string
	for _, sub := range subs {
		if sub.Email == "ana@abo-groupe.example" {
			if len(sub.Groups) != 1 || sub.Groups[0].ID != g.ID {
				t.Fatalf("abonné : %+v", sub)
			}
			token = sub.Token
		}
	}
	if code, raw = call("POST", "/api/subscription/confirm", `{"token":"`+token+`"}`); code != 200 || !strings.Contains(string(raw), "test-api-abo Production") {
		t.Fatalf("confirmation : %d %s", code, raw)
	}
	code, raw = call("POST", "/api/subscription/unsubscribe", `{"token":"`+token+`","group_id":"`+g.ID.String()+`"}`)
	if code != 200 || !strings.Contains(string(raw), `"gone":true`) {
		t.Fatalf("désinscription du seul groupe suivi : %d %s (l'abonné ne suit plus rien)", code, raw)
	}
}
