package db

import (
	"context"
	"math"
	"os"
	"slices"
	"testing"
	"time"

	"monitoring/internal/model"
)

// Une requête en échec dont une durée a été relevée (réponse 503, délai dépassé pendant le DNS…) compte dans les
// moyennes du graphique, comme dans le mode « données brutes » ; une requête sans aucune durée reste exclue.
func TestSeriesCountsMeasuredFailures(t *testing.T) {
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

	m := &model.Monitor{Name: "test-series", URL: "https://test-series.example/", Enabled: true}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(`DELETE FROM domains WHERE name = 'test-series.example'`)

	from := time.Now().UTC().Truncate(time.Hour).Add(-2 * time.Hour)
	step := time.Hour
	add := func(at time.Time, ok bool, code int, errMsg string, ttfb, total float64) {
		c := &model.Check{MonitorID: m.ID, CheckedAt: at, Success: ok, StatusCode: code, Error: errMsg, TTFBMs: ttfb, TotalMs: total}
		if err := s.InsertCheck(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	// Tranche 1 : un succès (100 ms), un 503 (300 ms) et un délai dépassé (10 s) → moyenne 3466,67 ms ; une erreur
	// sans aucune durée (total 0) est ignorée.
	add(from.Add(1*time.Minute), true, 200, "", 80, 100)
	add(from.Add(2*time.Minute), false, 503, "statut 503", 250, 300)
	add(from.Add(3*time.Minute), false, 0, "timeout", 0, 10000)
	add(from.Add(4*time.Minute), false, 0, "dial tcp: lookup x: no such host", 0, 0)
	// Tranche 2 : uniquement des 503 → la tranche garde sa courbe.
	add(from.Add(step+time.Minute), false, 503, "statut 503", 400, 500)

	got, err := s.Series(ctx, ByMonitor, []model.ID{m.ID}, from, from.Add(2*step), step)
	if err != nil {
		t.Fatal(err)
	}
	b := got[0].Buckets
	if b[0].Checks != 4 || b[0].Successes != 1 {
		t.Fatalf("comptes inattendus : %d checks, %d réussis", b[0].Checks, b[0].Successes)
	}
	if b[0].AvgTotalMs == nil || math.Abs(*b[0].AvgTotalMs-10400.0/3) > 0.01 {
		t.Fatalf("moyenne de la tranche 1 : %v, attendu 3466,67 (succès, 503 et délai dépassé ; pas l'erreur sans durée)", b[0].AvgTotalMs)
	}
	if b[0].MaxTotalMs == nil || *b[0].MaxTotalMs != 10000 {
		t.Fatalf("maximum de la tranche 1 : %v, attendu 10000", b[0].MaxTotalMs)
	}
	if b[1].AvgTotalMs == nil || *b[1].AvgTotalMs != 500 {
		t.Fatalf("tranche de 503 seuls : %v, attendu 500", b[1].AvgTotalMs)
	}
}

// Le filtre par code HTTP ne garde que les checks demandés (classe 2xx, ou codes précis), et StatusCodes les compte.
func TestSeriesStatusFilter(t *testing.T) {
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

	m := &model.Monitor{Name: "filtre", URL: "https://test-codes.example/", Enabled: true}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	defer s.DeleteMonitor(ctx, m.ID)
	from := time.Now().UTC().Truncate(time.Hour).Add(-time.Hour)
	for i, code := range []int{200, 200, 404, 503, 0} {
		c := model.Check{MonitorID: m.ID, CheckedAt: from.Add(time.Duration(i) * time.Minute), StatusCode: code, Success: code == 200, TotalMs: 10}
		if err := s.InsertCheck(ctx, &c); err != nil {
			t.Fatal(err)
		}
	}
	count := func(f StatusFilter) int {
		got, err := s.SeriesWhere(ctx, ByMonitor, []model.ID{m.ID}, from, from.Add(time.Hour), time.Hour, f)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, b := range got[0].Buckets {
			n += b.Checks
		}
		return n
	}
	for _, c := range []struct {
		name string
		f    StatusFilter
		want int
	}{
		{"aucun filtre", StatusFilter{}, 5},
		{"2xx", StatusFilter{Classes: []int{2}}, 2},
		{"4xx et 5xx", StatusFilter{Classes: []int{4, 5}}, 2},
		{"404 seul", StatusFilter{Codes: []int{404}}, 1},
		{"sans réponse", StatusFilter{Classes: []int{0}}, 1},
		{"2xx + 503", StatusFilter{Classes: []int{2}, Codes: []int{503}}, 3},
	} {
		if got := count(c.f); got != c.want {
			t.Errorf("%s : %d checks, attendu %d", c.name, got, c.want)
		}
	}
	codes, err := s.StatusCodes(ctx, m.ID, from, from.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	want := []model.CodeCount{{Code: 0, Count: 1}, {Code: 200, Count: 2}, {Code: 404, Count: 1}, {Code: 503, Count: 1}}
	if !slices.Equal(codes, want) {
		t.Errorf("StatusCodes = %v, attendu %v", codes, want)
	}
}
