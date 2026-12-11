package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"monitoring/internal/db"
	"monitoring/internal/mail"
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
