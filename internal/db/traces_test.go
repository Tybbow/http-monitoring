package db

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"monitoring/internal/model"
)

func TestTraces(t *testing.T) {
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

	m := &model.Monitor{Name: "pages", URL: "https://test-traces.example/", Enabled: true, TraceAll: true}
	if err := s.CreateMonitor(ctx, m); err != nil {
		t.Fatal(err)
	}
	defer s.DeleteMonitor(ctx, m.ID)
	other := &model.Monitor{Name: "autre", URL: "https://test-traces-autre.example/", Enabled: true}
	if err := s.CreateMonitor(ctx, other); err != nil {
		t.Fatal(err)
	}
	defer s.DeleteMonitor(ctx, other.ID)
	if got, err := s.GetMonitor(ctx, m.ID); err != nil || !got.TraceAll {
		t.Fatalf("trace_all non conservé : %v %v", got.TraceAll, err)
	}

	now := time.Now().UTC()
	add := func(at time.Time, ok bool) model.Check {
		c := model.Check{MonitorID: m.ID, CheckedAt: at, Success: ok, StatusCode: 200, TotalMs: 10}
		if err := s.InsertCheck(ctx, &c); err != nil {
			t.Fatal(err)
		}
		if err := s.InsertTrace(ctx, c, 100, false, []byte("bloc")); err != nil {
			t.Fatal(err)
		}
		return c
	}
	oldOK, oldFail, recentOK := add(now.Add(-72*time.Hour), true), add(now.Add(-72*time.Hour), false), add(now.Add(-time.Hour), true)

	kept, err := s.TracedChecks(ctx, []model.ID{oldOK.ID, oldFail.ID, recentOK.ID, 999999999})
	if err != nil || len(kept) != 3 {
		t.Fatalf("pages gardées = %v (%v), attendu les trois requêtes", kept, err)
	}
	if data, _, err := s.GetTrace(ctx, m.ID, recentOK.ID); err != nil || string(data) != "bloc" {
		t.Fatalf("lecture : %q %v", data, err)
	}
	// Une page ne se lit pas par l'adresse d'une autre URL.
	if _, _, err := s.GetTrace(ctx, other.ID, recentOK.ID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("page lue depuis une autre URL : %v", err)
	}

	// 48 h : la page d'une vieille requête réussie s'en va, celle d'un échec reste avec sa mesure.
	if _, err := s.PurgeTraces(ctx, 48*time.Hour); err != nil {
		t.Fatal(err)
	}
	kept, _ = s.TracedChecks(ctx, []model.ID{oldOK.ID, oldFail.ID, recentOK.ID})
	if kept[oldOK.ID] || !kept[oldFail.ID] || !kept[recentOK.ID] {
		t.Fatalf("après purge : %v", kept)
	}

	// La page d'un échec s'en va avec la purge de sa mesure (60 h : la mesure de 72 h est trop vieille, celle d'il y a 1 h reste).
	if _, err := s.PurgeChecks(ctx, 60*time.Hour); err != nil {
		t.Fatal(err)
	}
	if kept, _ = s.TracedChecks(ctx, []model.ID{oldFail.ID, recentOK.ID}); kept[oldFail.ID] || !kept[recentOK.ID] {
		t.Errorf("après la purge des mesures : %v", kept)
	}
	// Elles s'en vont aussi avec leur URL.
	if err := s.DeleteMonitor(ctx, m.ID); err != nil {
		t.Fatal(err)
	}
	if kept, _ = s.TracedChecks(ctx, []model.ID{recentOK.ID}); kept[recentOK.ID] {
		t.Error("la page d'une URL supprimée doit disparaître")
	}

	// Durée de conservation : 48 h par défaut, bornée.
	defer s.DeleteSetting(ctx, "trace_keep_hours")
	if h, err := s.TraceKeepHours(ctx); err != nil || h != DefaultTraceKeepHours {
		t.Fatalf("durée par défaut = %d (%v)", h, err)
	}
	if err := s.SetTraceKeepHours(ctx, 6); err != nil {
		t.Fatal(err)
	}
	if h, _ := s.TraceKeepHours(ctx); h != 6 {
		t.Fatalf("durée = %d, attendu 6", h)
	}
}
