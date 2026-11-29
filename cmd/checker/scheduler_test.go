package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"monitoring/internal/db"
	"monitoring/internal/model"
)

func TestSchedulerEndToEnd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }))
	defer srv.Close()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL non défini (PostgreSQL requis)")
	}
	conn, err := db.Open(dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	store := db.NewStore(conn)

	m := &model.Monitor{Name: "test", URL: srv.URL, IntervalSeconds: 5, Enabled: true, FollowRedirects: true}
	if err := store.CreateMonitor(context.Background(), m); err != nil {
		t.Fatal(err)
	}

	defer conn.Exec(`DELETE FROM domains WHERE id=$1`, m.DomainID) // cascade monitors + checks

	// Rétention énorme : Run purge au démarrage, et TEST_DATABASE_URL peut désigner une base qui contient de vraies mesures.
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { NewScheduler(store, time.Second, 100*365*24*time.Hour).Run(ctx); close(done) }()

	// Attend le premier check (le scheduler décale le démarrage de chaque monitor).
	var n, ok int
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if err := conn.QueryRow(`SELECT COUNT(*), COUNT(*) FILTER (WHERE success) FROM checks WHERE monitor_id=$1`, m.ID).Scan(&n, &ok); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			break
		}
	}
	cancel()
	<-done
	if n < 1 || ok != n {
		t.Fatalf("checks=%d succès=%d, attendu au moins 1 check réussi", n, ok)
	}
}
