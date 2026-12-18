package ghsync

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fake(listing string, files map[string]string, calls *int) Runner {
	return func(_ context.Context, args ...string) ([]byte, error) {
		*calls++
		last := args[len(args)-1]
		if strings.Contains(last, "contents/status?") {
			if listing == "" {
				return nil, errors.New("HTTP 404")
			}
			return []byte(listing), nil
		}
		for p, body := range files {
			if strings.Contains(last, "contents/"+p+"?") {
				return []byte(body), nil
			}
		}
		return nil, errors.New("inattendu : " + last)
	}
}

func TestSync(t *testing.T) {
	dir := t.TempDir()
	listing := `[{"name":"t1.json","path":"status/t1.json","sha":"a","type":"file"},
	             {"name":"README.md","path":"status/README.md","sha":"b","type":"file"},
	             {"name":"sub","path":"status/sub","sha":"c","type":"dir"}]`
	calls := 0
	s := &Syncer{Repo: "o/r", Branch: "status", Folder: "status", Dir: dir,
		Run: fake(listing, map[string]string{"status/t1.json": `{"x":1}`}, &calls)}

	n, err := s.Sync(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got, _ := os.ReadFile(filepath.Join(dir, "t1.json"))
	if string(got) != `{"x":1}` {
		t.Fatalf("contenu %q", got)
	}
	// SHA inchangé : seul le listing est relu.
	calls = 0
	if n, _ := s.Sync(context.Background()); n != 0 || calls != 1 {
		t.Fatalf("second passage n=%d calls=%d", n, calls)
	}
}

func TestSyncMissingBranch(t *testing.T) {
	calls := 0
	s := &Syncer{Repo: "o/r", Branch: "status", Folder: "status", Dir: t.TempDir(), Run: fake("", nil, &calls)}
	if n, err := s.Sync(context.Background()); err != nil || n != 0 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}
