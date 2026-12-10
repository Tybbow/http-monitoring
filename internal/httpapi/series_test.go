package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/mail"
	"monitoring/internal/model"
)

// /api/domains/series?fields=counts rend les mêmes comptes que la réponse complète, avec quatre champs par tranche.
func TestDomainsSeriesCountsOnly(t *testing.T) {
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
	ctx := context.Background()
	if err := model.UseIDKey([]byte("une-clé-de-test-assez-longue")); err != nil {
		t.Fatal(err)
	}
	m := &model.Monitor{Name: "test-light", URL: "https://test-light.example/", Enabled: true, IntervalSeconds: 60}
	if err := store.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Exec(`DELETE FROM domains WHERE name = 'test-light.example'`) })
	now := time.Now().UTC()
	for i := 0; i < 30; i++ {
		c := &model.Check{MonitorID: m.ID, CheckedAt: now.Add(-time.Duration(i) * 10 * time.Minute), Success: i%7 != 0, StatusCode: 200, TTFBMs: 40, TotalMs: 60}
		if err := store.InsertCheck(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	s := New(store, "k", "", mail.Config{})
	get := func(path string) []map[string]any {
		req := httptest.NewRequest("GET", path, nil)
		req.Header.Set("X-API-Key", "k")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("%s : %d %s", path, w.Code, w.Body.String())
		}
		var out []map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s : %v (%d octets : %.200s)", path, err, w.Body.Len(), w.Body.String())
		}
		return out
	}
	wantID, _ := json.Marshal(m.DomainID) // les identifiants s'écrivent en texte de 10 caractères
	find := func(list []map[string]any) map[string]any {
		for _, x := range list {
			if id, _ := json.Marshal(x["id"]); string(id) == string(wantID) {
				return x
			}
		}
		t.Fatalf("domaine %s absent de la réponse", wantID)
		return nil
	}
	full := find(get("/api/domains/series?range=24h&points=48"))
	light := find(get("/api/domains/series?range=24h&points=48&fields=counts"))
	fb, lb := full["buckets"].([]any), light["buckets"].([]any)
	if len(fb) == 0 || len(fb) != len(lb) {
		t.Fatalf("%d tranches complètes, %d allégées", len(fb), len(lb))
	}
	for i := range fb {
		f, l := fb[i].(map[string]any), lb[i].(map[string]any)
		if len(l) != 4 {
			t.Fatalf("tranche %d : %d champs (%v), attendu 4", i, len(l), l)
		}
		for _, k := range []string{"t", "checks", "successes", "violations"} {
			if f[k] != l[k] {
				t.Fatalf("tranche %d, %s : %v contre %v", i, k, l[k], f[k])
			}
		}
	}
	if light["step_seconds"] != full["step_seconds"] {
		t.Fatalf("pas : %v contre %v", light["step_seconds"], full["step_seconds"])
	}
}
