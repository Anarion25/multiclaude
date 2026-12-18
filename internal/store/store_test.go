package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/Anarion25/multiclaude/internal/report"
)

// Ces tests utilisent la base désignée par MULTICLAUDE_TEST_DATABASE_URL (vidée au démarrage).
func openTest(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("MULTICLAUDE_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("MULTICLAUDE_TEST_DATABASE_URL non défini")
	}
	ctx := context.Background()
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.pool.Exec(ctx, `TRUNCATE projects CASCADE`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func rep(thread, state string, done, total int, at time.Time, needs string) report.Report {
	return report.Report{
		Version: 1,
		Project: report.Project{ID: "chan_1", Name: "MULTICLAUDE"},
		Thread:  report.Thread{ID: thread, Title: "Thread " + thread},
		State:   state, Progress: report.Progress{Done: done, Total: total},
		NeedsYou: needs, UpdatedAt: at,
	}
}

func TestUpsertAndFilters(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	t0 := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)

	for _, r := range []report.Report{
		rep("a", "working", 2, 4, t0, ""),
		rep("b", "blocked", 1, 3, t0.Add(time.Minute), "Crée le dépôt"),
		rep("c", "done", 5, 5, t0.Add(2*time.Minute), ""),
		rep("d", "review_ready", 4, 4, t0.Add(3*time.Minute), ""),
	} {
		if ok, err := s.Upsert(ctx, r); err != nil || !ok {
			t.Fatalf("upsert %s : ok=%v err=%v", r.Thread.ID, ok, err)
		}
	}
	// Un rapport plus ancien ne doit pas écraser l'état.
	if ok, err := s.Upsert(ctx, rep("a", "failed", 0, 4, t0.Add(-time.Hour), "")); err != nil || ok {
		t.Fatalf("rapport ancien accepté : ok=%v err=%v", ok, err)
	}

	c, err := s.CountThreads(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if c != (Counts{All: 4, Active: 3, NeedsYou: 1, Review: 1, Done: 1}) {
		t.Fatalf("compteurs : %+v", c)
	}
	active, err := s.ListThreads(ctx, FilterActive, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(active) != 3 || active[0].ID != "b" {
		t.Fatalf("le thread qui t'attend doit venir en tête : %+v", active)
	}
	a, err := s.Thread(ctx, "a")
	if err != nil || a.Percent != 50 || a.State != "working" {
		t.Fatalf("thread a : %+v err=%v", a, err)
	}
	if got, _ := s.ListThreads(ctx, FilterAll, "thread c"); len(got) != 1 {
		t.Fatalf("recherche : %d résultats", len(got))
	}
	if _, err := s.ListThreads(ctx, "nimporte", ""); err == nil {
		t.Fatal("filtre inconnu accepté")
	}
}
