package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"monitoring/internal/db"
	"monitoring/internal/mail"
)

func TestAlertSettingsAndBulkAlertsAPI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() }) // enregistré le premier : exécuté le dernier, après le ménage des données
	store := db.NewStore(conn)
	ctx := context.Background()
	if err := store.UseIDKey(ctx); err != nil {
		t.Fatal(err)
	}
	old, had, _ := store.Setting(ctx, "alerts")
	conn.Exec(`DELETE FROM domains WHERE name = 'api-alertes.example'`)
	t.Cleanup(func() {
		conn.Exec(`DELETE FROM domains WHERE name = 'api-alertes.example'`)
		if had {
			store.SetSetting(ctx, "alerts", old)
		} else {
			store.ResetAlertGlobals(ctx)
		}
	})
	store.ResetAlertGlobals(ctx)
	s := New(store, "k", "", mail.Config{})

	call := func(method, path, body string) (int, map[string]any) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-API-Key", "k")
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, req)
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Logf("corps : %s", w.Body.String())
		}
		return w.Code, out
	}

	// Réglages communs : valeurs d'origine, modification, refus d'un seuil incohérent, retour à l'origine.
	code, out := call("GET", "/api/settings/alerts", "")
	if code != 200 || out["cert_warn_days"] != 30.0 || out["cert_crit_days"] != 7.0 || out["stored"] != false || out["cert_alerts"] != true {
		t.Fatalf("GET : %d %v", code, out)
	}
	code, out = call("PUT", "/api/settings/alerts", `{"cert_alerts":true,"cert_warn_days":60,"cert_crit_days":14,"baseline_factor":4,"baseline_floor_ms":500}`)
	if code != 200 || out["cert_warn_days"] != 60.0 || out["stored"] != true || out["baseline_factor"] != 4.0 {
		t.Fatalf("PUT : %d %v", code, out)
	}
	if _, site := call("GET", "/api/site", ""); site["cert_warn_days"] != 60.0 || site["cert_crit_days"] != 14.0 {
		t.Errorf("seuils publics : %v", site)
	}
	if code, _ = call("PUT", "/api/settings/alerts", `{"cert_warn_days":10,"cert_crit_days":20,"baseline_factor":3}`); code != 400 {
		t.Errorf("seuils incohérents : %d", code)
	}
	if code, out = call("DELETE", "/api/settings/alerts", ""); code != 200 || out["cert_warn_days"] != 30.0 || out["stored"] != false {
		t.Errorf("DELETE : %d %v", code, out)
	}

	// Une URL avec le mot de maintenance et les lenteurs ; le temps habituel n'apparaît qu'une fois calculé.
	code, mon := call("POST", "/api/monitors", `{"url":"https://api-alertes.example/a","alert_slow":true,"maintenance_word":"  Maintenance en cours  "}`)
	if code != 201 || mon["alert_slow"] != true || mon["maintenance_word"] != "Maintenance en cours" {
		t.Fatalf("création : %d %v", code, mon)
	}
	id := mon["id"].(string)
	code, mon2 := call("POST", "/api/monitors", `{"url":"https://api-alertes.example/b"}`)
	if code != 201 || mon2["alert_slow"] != false || mon2["alert_enabled"] != true {
		t.Fatalf("création sans lenteur : %d %v", code, mon2)
	}
	id2 := mon2["id"].(string)
	if code, _ = call("POST", "/api/monitors", `{"url":"https://api-alertes.example/c","maintenance_word":"`+strings.Repeat("x", 201)+`"}`); code != 400 {
		t.Errorf("mot trop long : %d", code)
	}

	// Modification groupée : les deux cases, puis une seule.
	code, out = call("POST", "/api/monitors/alerts", `{"ids":["`+id+`","`+id2+`"],"alert_slow":true}`)
	if code != 200 || out["updated"] != 1.0 {
		t.Fatalf("bulk lenteurs : %d %v", code, out)
	}
	code, out = call("POST", "/api/monitors/alerts", `{"ids":["`+id+`","`+id2+`"],"alert_enabled":false,"alert_slow":false}`)
	if code != 200 || out["updated"] != 2.0 {
		t.Fatalf("bulk tout décocher : %d %v", code, out)
	}
	if _, got := call("GET", "/api/monitors/"+id2, ""); got["alert_enabled"] != false || got["alert_slow"] != false {
		t.Errorf("après bulk : %v", got)
	}
	for _, bad := range []string{`{"ids":[],"alert_slow":true}`, `{"ids":["` + id + `"]}`, `{"ids":["pas-un-id"],"alert_slow":true}`} {
		if code, _ = call("POST", "/api/monitors/alerts", bad); code != 400 {
			t.Errorf("%s : %d", bad, code)
		}
	}
	// Une seule case à la fois, par PATCH (cases de la liste).
	if code, got := call("PATCH", "/api/monitors/"+id, `{"alert_slow":true}`); code != 200 || got["alert_slow"] != true || got["maintenance_word"] != "Maintenance en cours" {
		t.Errorf("PATCH : %d %v", code, got)
	}
}
