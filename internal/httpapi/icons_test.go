package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"monitoring/internal/db"
	"monitoring/internal/mail"
)

// Sans icône, POST /api/favicon dit pourquoi quand la page du site n'a pas répondu 200.
func TestFindFaviconReason(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	s := New(db.NewStore(conn), "k", "", mail.Config{})

	status := http.StatusForbidden
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if status == http.StatusOK {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte("<html><head><title>x</title></head><body>sans icône</body></html>"))
			return
		}
		http.Error(w, "non", status)
	}))
	t.Cleanup(site.Close)

	ask := func(url string) map[string]string {
		req := httptest.NewRequest("POST", "/api/favicon", strings.NewReader(`{"url":"`+url+`"}`))
		req.Header.Set("X-API-Key", "k")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		var out map[string]string
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || w.Code != 200 {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		return out
	}
	if out := ask(site.URL + "/"); out["icon_url"] != "" || !strings.Contains(out["reason"], "403") || !strings.Contains(out["reason"], "robots") {
		t.Fatalf("403 : %v", out)
	}
	status = http.StatusServiceUnavailable
	if out := ask(site.URL + "/"); !strings.Contains(out["reason"], "503") {
		t.Fatalf("503 : %v", out)
	}
	status = http.StatusOK
	if out := ask(site.URL + "/"); out["icon_url"] != "" || out["reason"] != "" {
		t.Fatalf("page lue sans icône : %v (aucune raison à donner)", out)
	}
	url := site.URL
	site.Close()
	if out := ask(url + "/"); !strings.Contains(out["reason"], "ne répond pas") {
		t.Fatalf("site injoignable : %v", out)
	}
}
