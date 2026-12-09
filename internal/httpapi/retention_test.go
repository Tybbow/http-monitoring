package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/mail"
)

func TestRetentionSettingsAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() }) // enregistré le premier : exécuté le dernier
	store := db.NewStore(conn)
	ctx := context.Background()
	old, had, _ := store.Setting(ctx, "retention")
	t.Cleanup(func() {
		if had {
			store.SetSetting(ctx, "retention", old)
		} else {
			store.ResetRetention(ctx)
		}
	})
	store.ResetRetention(ctx)
	s := New(store, "k", "", mail.Config{})
	call := func(method, path, body string) (int, map[string]any) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-API-Key", "k")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		var out map[string]any
		json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	code, out := call("GET", "/api/settings/retention", "")
	if code != 200 || out["raw_days"] != 40.0 || out["hourly_days"] != 183.0 || out["daily_days"] != 0.0 || out["stored"] != false {
		t.Fatalf("GET : %d %v", code, out)
	}
	if u, _ := out["usage"].(map[string]any); u["raw"] == nil || u["hourly"] == nil || u["daily"] == nil {
		t.Fatalf("usage : %v", out["usage"])
	}
	if code, _ = call("PUT", "/api/settings/retention", `{"raw_days":10,"hourly_days":5}`); code != 400 {
		t.Fatalf("des heures gardées moins longtemps que les mesures brutes doivent être refusées : %d", code)
	}
	code, out = call("PUT", "/api/settings/retention", `{"raw_days":60,"hourly_days":365,"daily_days":0}`)
	if code != 200 || out["raw_days"] != 60.0 || out["hourly_days"] != 365.0 || out["stored"] != true {
		t.Fatalf("PUT : %d %v", code, out)
	}
	// La tranche minimale suit la conservation : au-delà de 60 jours, des heures ; au-delà de 365, des jours.
	if got := s.minStep(ctx, time.Now().AddDate(0, 0, -30)); got != 0 {
		t.Errorf("30 jours : %v", got)
	}
	if got := s.minStep(ctx, time.Now().AddDate(0, 0, -90)); got != time.Hour {
		t.Errorf("90 jours : %v", got)
	}
	if got := s.minStep(ctx, time.Now().AddDate(0, 0, -400)); got != 24*time.Hour {
		t.Errorf("400 jours : %v", got)
	}
	code, out = call("DELETE", "/api/settings/retention", "")
	if code != 200 || out["raw_days"] != 40.0 || out["stored"] != false {
		t.Fatalf("DELETE : %d %v", code, out)
	}
}

func TestPeriodLastMonth(t *testing.T) {
	r := httptest.NewRequest("GET", "/x?range=last_month&tz=Europe/Paris", nil)
	from, to := period(r)
	loc, _ := time.LoadLocation("Europe/Paris")
	now := time.Now().In(loc)
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	if !to.Equal(first) || !from.Equal(first.AddDate(0, -1, 0)) {
		t.Fatalf("last_month : %v → %v, attendu %v → %v", from, to, first.AddDate(0, -1, 0), first)
	}
	// 365 jours sont acceptés, au-delà on revient à 24 h.
	if d := rangeDuration("365d"); d != 365*24*time.Hour {
		t.Errorf("365d : %v", d)
	}
	if d := rangeDuration("400d"); d != 24*time.Hour {
		t.Errorf("400d : %v", d)
	}
}
