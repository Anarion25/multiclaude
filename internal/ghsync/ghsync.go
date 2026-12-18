// Package ghsync rapatrie les fichiers d'état que les threads publient sur GitHub.
//
// Les threads Claude tournent dans le cloud et ne voient pas ton Mac. Ils écrivent
// donc status/<thread_id>.json sur une branche du dépôt multiclaude ; ce paquet
// les recopie dans le dossier surveillé par l'ingestion, via la CLI gh déjà connectée.
package ghsync

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Runner exécute gh et renvoie sa sortie standard (remplaçable en test).
type Runner func(ctx context.Context, args ...string) ([]byte, error)

type Syncer struct {
	Repo     string // ex. Anarion25/multiclaude
	Branch   string // ex. status
	Folder   string // dossier du dépôt, ex. status
	Dir      string // dossier local surveillé
	Interval time.Duration
	Run      Runner
	Log      *slog.Logger

	shas map[string]string
}

type entry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	SHA  string `json:"sha"`
	Type string `json:"type"`
}

// Loop synchronise jusqu'à l'annulation du contexte.
func (s *Syncer) Loop(ctx context.Context) {
	interval := s.Interval
	if interval <= 0 {
		interval = 30 * time.Second
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		if n, err := s.Sync(ctx); err != nil {
			s.logger().Warn("synchronisation GitHub", "err", err)
		} else if n > 0 {
			s.logger().Info("états récupérés depuis GitHub", "fichiers", n)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Sync télécharge les fichiers nouveaux ou modifiés et renvoie leur nombre.
func (s *Syncer) Sync(ctx context.Context) (int, error) {
	if s.shas == nil {
		s.shas = map[string]string{}
	}
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return 0, err
	}
	out, err := s.Run(ctx, "api", fmt.Sprintf("repos/%s/contents/%s?ref=%s", s.Repo, s.Folder, s.Branch))
	if err != nil {
		if strings.Contains(err.Error(), "404") {
			return 0, nil // branche ou dossier pas encore créés
		}
		return 0, err
	}
	var entries []entry
	if err := json.Unmarshal(out, &entries); err != nil {
		return 0, fmt.Errorf("réponse GitHub illisible : %w", err)
	}
	n := 0
	for _, e := range entries {
		if e.Type != "file" || !strings.HasSuffix(e.Name, ".json") || e.Name != path.Base(e.Name) || strings.HasPrefix(e.Name, ".") {
			continue
		}
		if s.shas[e.Name] == e.SHA {
			continue
		}
		body, err := s.Run(ctx, "api", "-H", "Accept: application/vnd.github.raw",
			fmt.Sprintf("repos/%s/contents/%s?ref=%s", s.Repo, e.Path, s.Branch))
		if err != nil {
			s.logger().Warn("téléchargement d'un état", "file", e.Name, "err", err)
			continue
		}
		if err := writeAtomic(filepath.Join(s.Dir, e.Name), body); err != nil {
			return n, err
		}
		s.shas[e.Name] = e.SHA
		n++
	}
	return n, nil
}

func writeAtomic(dst string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".tmp-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), dst)
}

func (s *Syncer) logger() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

// GhRunner exécute la CLI gh. Une app lancée depuis Spotlight n'hérite pas du PATH
// du terminal : on cherche donc gh aussi dans les emplacements Homebrew.
func GhRunner() (Runner, error) {
	bin, err := exec.LookPath("gh")
	if err != nil {
		for _, p := range []string{"/opt/homebrew/bin/gh", "/usr/local/bin/gh"} {
			if _, e := os.Stat(p); e == nil {
				bin, err = p, nil
				break
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("CLI gh introuvable")
	}
	return func(ctx context.Context, args ...string) ([]byte, error) {
		cmd := exec.CommandContext(ctx, bin, args...)
		var stderr strings.Builder
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("gh %s : %w : %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
		}
		return out, nil
	}, nil
}
