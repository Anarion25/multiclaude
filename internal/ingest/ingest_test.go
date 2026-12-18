package ingest

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Anarion25/multiclaude/internal/report"
)

type memSink struct{ got map[string]report.Report }

func (m *memSink) Upsert(_ context.Context, r report.Report) (bool, error) {
	if prev, ok := m.got[r.Thread.ID]; ok && !r.UpdatedAt.After(prev.UpdatedAt) {
		return false, nil
	}
	m.got[r.Thread.ID] = r
	return true, nil
}

const good = `{"version":1,"project":{"id":"p"},"thread":{"id":"t1","title":"A"},"state":"working","progress":{"done":1,"total":4},"updated_at":"2026-12-17T10:00:00Z"}`

func TestScan(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "t1.json"), []byte(good), 0o644)
	os.WriteFile(filepath.Join(dir, "bad.json"), []byte(`{"version":1}`), 0o644)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o644)

	sink := &memSink{got: map[string]report.Report{}}
	calls := 0
	w := &Watcher{Dir: dir, Sink: sink, OnChange: func() { calls++ }}

	n, err := w.Scan(context.Background())
	if err != nil || n != 1 || calls != 1 {
		t.Fatalf("premier scan : n=%d calls=%d err=%v", n, calls, err)
	}
	// Fichier inchangé : rien à faire.
	if n, _ := w.Scan(context.Background()); n != 0 {
		t.Fatalf("second scan : n=%d", n)
	}
	// Mise à jour plus récente.
	upd := `{"version":1,"project":{"id":"p"},"thread":{"id":"t1","title":"A"},"state":"done","progress":{"done":4,"total":4},"updated_at":"2026-12-17T11:00:00Z"}`
	path := filepath.Join(dir, "t1.json")
	os.WriteFile(path, []byte(upd), 0o644)
	future := time.Now().Add(time.Minute)
	os.Chtimes(path, future, future)
	if n, _ := w.Scan(context.Background()); n != 1 || sink.got["t1"].State != "done" {
		t.Fatalf("mise à jour non prise en compte : n=%d", n)
	}
}
