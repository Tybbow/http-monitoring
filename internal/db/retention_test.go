package db

import (
	"context"
	"math"
	"os"
	"testing"
	"time"

	"monitoring/internal/model"
)

func openRetentionStore(t *testing.T) (*Store, context.Context) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() }) // enregistré le premier : exécuté le dernier, après le ménage des données
	return NewStore(conn), context.Background()
}

// Les cumuls prennent le relais des mesures brutes purgées : une série, des statistiques et une période qui remontent
// plus loin que les mesures brutes se lisent dans les cumuls, sans trou, avec des chiffres exacts.
func TestRollupsTakeOverFromPurgedChecks(t *testing.T) {
	s, ctx := openRetentionStore(t)
	m := &model.Monitor{Name: "test-cumuls", URL: "https://test-cumuls.example/", Enabled: true}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	s.DB.Exec(`DELETE FROM checks_hourly`)
	s.DB.Exec(`DELETE FROM checks_daily`)
	t.Cleanup(func() {
		s.DB.Exec(`DELETE FROM domains WHERE name = 'test-cumuls.example'`)
		s.DB.Exec(`DELETE FROM checks_hourly`)
		s.DB.Exec(`DELETE FROM checks_daily`)
	})

	today := time.Now().UTC().Truncate(24 * time.Hour)
	add := func(at time.Time, ok bool, code int, total float64) {
		c := &model.Check{MonitorID: m.ID, CheckedAt: at, Success: ok, StatusCode: code, TotalMs: total, TTFBMs: total / 2}
		if err := s.InsertCheck(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	d3 := today.AddDate(0, 0, -3).Add(10 * time.Hour) // il y a 3 jours, à 10 h UTC
	d2 := today.AddDate(0, 0, -2).Add(10 * time.Hour)
	add(d3, true, 200, 100)
	add(d3.Add(10*time.Minute), true, 200, 200)
	add(d3.Add(20*time.Minute), true, 200, 300)
	add(d3.Add(time.Hour), true, 200, 1000)
	add(d2, true, 200, 50)
	add(d2.Add(time.Minute), false, 0, 0) // échec sans durée : compté, mais pas dans les moyennes

	if err := s.RollupChecks(ctx, model.DefaultRetention()); err != nil {
		t.Fatal(err)
	}
	var checks, ok, measured int
	var avg, p95, minMs, maxMs float64
	err := s.DB.QueryRowContext(ctx, `SELECT checks, successes, measured, avg_total_ms, p95_total_ms, min_total_ms, max_total_ms
		FROM checks_hourly WHERE monitor_id = $1 AND t = $2`, m.ID, d3).Scan(&checks, &ok, &measured, &avg, &p95, &minMs, &maxMs)
	if err != nil {
		t.Fatalf("cumul d'une heure absent : %v", err)
	}
	if checks != 3 || ok != 3 || measured != 3 || avg != 200 || minMs != 100 || maxMs != 300 || math.Abs(p95-290) > 0.01 {
		t.Fatalf("cumul d'une heure : %d/%d/%d moyenne %v min %v max %v p95 %v", checks, ok, measured, avg, minMs, maxMs, p95)
	}
	err = s.DB.QueryRowContext(ctx, `SELECT checks, avg_total_ms FROM checks_daily WHERE monitor_id = $1 AND t = $2`,
		m.ID, today.AddDate(0, 0, -3)).Scan(&checks, &avg)
	if err != nil || checks != 4 || avg != 400 {
		t.Fatalf("cumul d'un jour : %d requêtes, moyenne %v, %v", checks, avg, err)
	}
	// Un second passage ne change rien (la tranche déjà cumulée n'est remplacée que par un cumul plus gros).
	if err := s.RollupChecks(ctx, model.DefaultRetention()); err != nil {
		t.Fatal(err)
	}

	// La purge des anciennes mesures brutes, puis une mesure récente.
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM checks WHERE monitor_id = $1`, m.ID); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	add(now.Add(-10*time.Minute), true, 200, 70)

	from := today.AddDate(0, 0, -4)
	// Tranches d'une heure : l'heure de 10 h vient du cumul d'une heure.
	hourly, err := s.Series(ctx, ByMonitor, []model.ID{m.ID}, from, now, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	pos := int(d3.Sub(from) / time.Hour)
	if b := hourly[0].Buckets[pos]; b.Checks != 3 || b.AvgTotalMs == nil || *b.AvgTotalMs != 200 || *b.MaxTotalMs != 300 {
		t.Fatalf("heure cumulée : %+v", b)
	}
	if b := hourly[0].Buckets[pos+1]; b.Checks != 1 || *b.AvgTotalMs != 1000 {
		t.Fatalf("heure suivante : %+v", b)
	}
	// Tranches d'un jour : le premier jour vient du cumul d'un jour, le suivant des heures.
	daily, err := s.Series(ctx, ByMonitor, []model.ID{m.ID}, from, now, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if b := daily[0].Buckets[1]; b.Checks != 4 || b.Successes != 4 || *b.AvgTotalMs != 400 || *b.MinTotalMs != 100 || *b.MaxTotalMs != 1000 {
		t.Fatalf("jour cumulé : %+v", b)
	}
	if b := daily[0].Buckets[2]; b.Checks != 2 || b.Successes != 1 || *b.AvgTotalMs != 50 {
		t.Fatalf("jour lu dans les heures : %+v", b)
	}
	// Un filtre par code ne se lit que dans les mesures brutes : les cumuls n'ont pas le détail des codes.
	filtered, err := s.SeriesWhere(ctx, ByMonitor, []model.ID{m.ID}, from, now, time.Hour, StatusFilter{Classes: []int{2}})
	if err != nil {
		t.Fatal(err)
	}
	if b := filtered[0].Buckets[pos]; b.Checks != 0 {
		t.Fatalf("filtre : l'heure cumulée ne devrait pas apparaître : %+v", b)
	}

	// Statistiques : disponibilité, minimum et maximum exacts ; moyennes pondérées ; pas de médiane.
	st, err := s.MonitorStats(ctx, m.ID, from, now)
	if err != nil {
		t.Fatal(err)
	}
	if st.Checks != 7 || st.Successes != 6 || st.UptimePct == nil || math.Abs(*st.UptimePct-600.0/7) > 0.001 {
		t.Fatalf("statistiques : %d requêtes, %d réussies, disponibilité %v", st.Checks, st.Successes, st.UptimePct)
	}
	if st.MinTotalMs == nil || *st.MinTotalMs != 50 || *st.MaxTotalMs != 1000 {
		t.Fatalf("minimum et maximum : %v %v", st.MinTotalMs, st.MaxTotalMs)
	}
	if st.AvgTotalMs == nil || math.Abs(*st.AvgTotalMs-1720.0/6) > 0.01 {
		t.Fatalf("moyenne : %v, attendu 286,67", st.AvgTotalMs)
	}
	if st.P50TotalMs != nil || st.P99TotalMs != nil {
		t.Fatalf("médiane et p99 : sans mesures brutes il n'y en a pas (%v, %v)", st.P50TotalMs, st.P99TotalMs)
	}
	// Une période qui tient dans les mesures brutes se lit comme avant, médiane comprise.
	recent, err := s.MonitorStats(ctx, m.ID, now.Add(-time.Hour), now.Add(time.Minute))
	if err != nil || recent.Checks != 1 || recent.P50TotalMs == nil {
		t.Fatalf("période récente : %+v %v", recent, err)
	}

	// Purge des cumuls : plus d'heures du tout à 0, jours gardés à 0 (sans limite).
	if _, err := s.PurgeRollups(ctx, model.Retention{RawDays: 40, HourlyDays: 0, DailyDays: 0}); err != nil {
		t.Fatal(err)
	}
	var n int
	s.DB.QueryRow(`SELECT count(*) FROM checks_hourly WHERE monitor_id = $1`, m.ID).Scan(&n)
	if n != 0 {
		t.Fatalf("cumuls d'une heure restants : %d", n)
	}
	s.DB.QueryRow(`SELECT count(*) FROM checks_daily WHERE monitor_id = $1`, m.ID).Scan(&n)
	if n == 0 {
		t.Fatal("les cumuls d'un jour sans limite ont été supprimés")
	}
}

func TestRetentionSettings(t *testing.T) {
	s, ctx := openRetentionStore(t)
	old, had, _ := s.Setting(ctx, settingRetention)
	t.Cleanup(func() {
		if had {
			s.SetSetting(ctx, settingRetention, old)
		} else {
			s.ResetRetention(ctx)
		}
	})
	s.ResetRetention(ctx)
	got, err := s.Retention(ctx)
	if err != nil || got != (model.Retention{RawDays: 40, HourlyDays: 183, DailyDays: 0}) {
		t.Fatalf("valeurs d'origine : %+v %v", got, err)
	}
	for _, bad := range []model.Retention{
		{RawDays: 1, HourlyDays: 100}, {RawDays: 40, HourlyDays: 30}, {RawDays: 40, HourlyDays: 100, DailyDays: 90},
		{RawDays: 5000}, {RawDays: 40, HourlyDays: 0, DailyDays: 20},
	} {
		if err := s.SetRetention(ctx, bad); err == nil {
			t.Errorf("%+v aurait dû être refusé", bad)
		}
	}
	if err := s.SetRetention(ctx, model.Retention{RawDays: 60, HourlyDays: 0, DailyDays: 730}); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.Retention(ctx); got != (model.Retention{RawDays: 60, HourlyDays: 0, DailyDays: 730}) {
		t.Fatalf("après enregistrement : %+v", got)
	}
	// Un réglage illisible ne purge rien : on retombe sur la conservation d'origine.
	s.SetSetting(ctx, settingRetention, `{"raw_days":1}`)
	if got, _ = s.Retention(ctx); got != model.DefaultRetention() {
		t.Fatalf("réglage invalide : %+v", got)
	}
	s.ResetRetention(ctx)
}

// Le temps de réponse du proxy est cumulé comme les autres phases : une heure terminée se lit dans les cumuls avec sa moyenne.
func TestRollupKeepsProxyTime(t *testing.T) {
	s, ctx := openRetentionStore(t)
	m := &model.Monitor{Name: "test-cumul-proxy", URL: "https://test-cumul-proxy.example/", Enabled: true}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	s.DB.Exec(`DELETE FROM checks_hourly`)
	s.DB.Exec(`DELETE FROM checks_daily`)
	t.Cleanup(func() {
		s.DB.Exec(`DELETE FROM domains WHERE name = 'test-cumul-proxy.example'`)
		s.DB.Exec(`DELETE FROM checks_hourly`)
		s.DB.Exec(`DELETE FROM checks_daily`)
	})
	at := time.Now().UTC().Truncate(24*time.Hour).AddDate(0, 0, -2).Add(10 * time.Hour)
	for i, p := range []float64{30, 50} {
		c := &model.Check{MonitorID: m.ID, CheckedAt: at.Add(time.Duration(i) * time.Minute), Success: true, StatusCode: 200,
			ConnectMs: 4, ProxyMs: p, TotalMs: 100, ViaProxy: true}
		if err := s.InsertCheck(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	// La mesure relue garde ses deux temps et son indicateur.
	got, err := s.ListChecks(ctx, m.ID, nil, nil, nil, 10)
	if err != nil || len(got) != 2 || !got[0].ViaProxy || got[0].ProxyMs == 0 {
		t.Fatalf("mesures relues : %+v %v", got, err)
	}
	if err := s.RollupChecks(ctx, model.DefaultRetention()); err != nil {
		t.Fatal(err)
	}
	var avg float64
	if err := s.DB.QueryRow(`SELECT avg_proxy_ms FROM checks_hourly WHERE monitor_id = $1`, m.ID).Scan(&avg); err != nil || math.Abs(avg-40) > 0.01 {
		t.Fatalf("moyenne du proxy dans le cumul : %v %v", avg, err)
	}
	var seen *float64
	err = s.EachRollup(ctx, m.ID, false, at.Add(-time.Hour), at.Add(2*time.Hour), func(b model.Bucket) error { seen = b.AvgProxyMs; return nil })
	if err != nil || seen == nil || math.Abs(*seen-40) > 0.01 {
		t.Fatalf("lecture du cumul : %v %v", seen, err)
	}
	// Les statistiques et les séries en tiennent compte.
	st, err := s.MonitorStats(ctx, m.ID, at.Add(-time.Hour), time.Now())
	if err != nil || st.AvgProxyMs == nil || math.Abs(*st.AvgProxyMs-40) > 0.01 {
		t.Fatalf("statistiques : %+v %v", st.AvgProxyMs, err)
	}
	series, err := s.Series(ctx, ByMonitor, []model.ID{m.ID}, at.Add(-time.Hour), at.Add(2*time.Hour), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var sum float64
	for _, b := range series[0].Buckets {
		if b.AvgProxyMs != nil {
			sum = *b.AvgProxyMs
		}
	}
	if math.Abs(sum-40) > 0.01 {
		t.Fatalf("série : %v", sum)
	}
}
