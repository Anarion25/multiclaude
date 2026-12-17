// Package ingest surveille le dossier où les threads déposent leur état.
package ingest

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Anarion25/multiclaude/internal/report"
)

// Sink reçoit les rapports valides.
type Sink interface {
	Upsert(ctx context.Context, r report.Report) (bool, error)
}

// maxFileSize borne la taille d'un rapport pour ne pas charger n'importe quoi.
const maxFileSize = 64 << 10

type Watcher struct {
	Dir      string
	Sink     Sink
	Interval time.Duration
	OnChange func()
	Log      *slog.Logger

	seen map[string]time.Time
}

// Run scanne le dossier jusqu'à l'annulation du contexte.
func (w *Watcher) Run(ctx context.Context) error {
	if err := os.MkdirAll(w.Dir, 0o755); err != nil {
		return fmt.Errorf("dossier d'état : %w", err)
	}
	interval := w.Interval
	if interval <= 0 {
		interval = 3 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if _, err := w.Scan(ctx); err != nil {
			w.logger().Warn("scan du dossier d'état", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// Scan traite les fichiers nouveaux ou modifiés et renvoie le nombre de threads mis à jour.
func (w *Watcher) Scan(ctx context.Context) (int, error) {
	if w.seen == nil {
		w.seen = map[string]time.Time{}
	}
	entries, err := os.ReadDir(w.Dir)
	if err != nil {
		return 0, err
	}
	changed := 0
	for _, e := range entries {
		name := e.Name()
		if !e.Type().IsRegular() || !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if prev, ok := w.seen[name]; ok && !info.ModTime().After(prev) {
			continue
		}
		w.seen[name] = info.ModTime()
		if info.Size() > maxFileSize {
			w.logger().Warn("rapport trop volumineux, ignoré", "file", name)
			continue
		}
		data, err := os.ReadFile(filepath.Join(w.Dir, name))
		if err != nil {
			w.logger().Warn("lecture du rapport", "file", name, "err", err)
			continue
		}
		r, err := report.Parse(data)
		if err != nil {
			w.logger().Warn("rapport invalide", "file", name, "err", err)
			continue
		}
		ok, err := w.Sink.Upsert(ctx, r)
		if err != nil {
			delete(w.seen, name) // on réessaiera au prochain passage
			return changed, fmt.Errorf("enregistrement de %s : %w", name, err)
		}
		if ok {
			changed++
		}
	}
	if changed > 0 && w.OnChange != nil {
		w.OnChange()
	}
	return changed, nil
}

func (w *Watcher) logger() *slog.Logger {
	if w.Log != nil {
		return w.Log
	}
	return slog.Default()
}
