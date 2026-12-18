package main

import (
	"context"
	"fmt"
	"io/fs"
	"os/exec"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Anarion25/multiclaude/internal/store"
)

// DashboardService est exposé à l'interface (appels main.DashboardService.*).
type DashboardService struct {
	app       *application.App
	store     *store.Store
	statusDir string
	replyMode string
}

// Dashboard regroupe ce dont l'écran a besoin en un seul appel.
type Dashboard struct {
	Threads   []store.ThreadView `json:"threads"`
	Counts    store.Counts       `json:"counts"`
	StatusDir string             `json:"statusDir"`
}

// Load renvoie les threads filtrés et les compteurs.
func (s *DashboardService) Load(ctx context.Context, filter, query string) (Dashboard, error) {
	threads, err := s.store.ListThreads(ctx, filter, query)
	if err != nil {
		return Dashboard{}, err
	}
	counts, err := s.store.CountThreads(ctx)
	if err != nil {
		return Dashboard{}, err
	}
	return Dashboard{Threads: threads, Counts: counts, StatusDir: s.statusDir}, nil
}

// Modes d'ouverture du bouton Répondre.
const (
	ReplyClaudeApp = "claude-app" // app Claude pour Mac, déjà connectée (défaut)
	ReplyBrowser   = "browser"    // navigateur par défaut
	ReplyWindow    = "window"     // fenêtre intégrée à MultiClaude (connexion claude.ai à faire une fois)
)

// OpenThread ouvre le thread là où tu peux répondre, au clavier ou en dictée macOS.
// Le message part toujours de ton compte claude.ai.
func (s *DashboardService) OpenThread(ctx context.Context, id string) error {
	t, err := s.store.Thread(ctx, id)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(t.URL, "https://claude.ai/") {
		return fmt.Errorf("aucun lien claude.ai pour ce thread")
	}
	switch s.replyMode {
	case ReplyWindow:
		s.openWindow(t.ID, t.ProjectName+" · "+t.Title, t.URL)
		return nil
	case ReplyBrowser:
		return openURL(ctx, "", t.URL)
	default:
		// L'app Claude refuse les liens https (« invalid protocol ») : elle n'accepte que son schéma claude://.
		if deep, ok := claudeAppURL(t.URL); ok {
			if err := openURL(ctx, "", deep); err == nil {
				return nil
			}
		}
		return openURL(ctx, "", t.URL)
	}
}

// claudeAppURL traduit un lien https://claude.ai/code/… en lien claude://code/…,
// que l'app Claude pour Mac ouvre directement sur le bon projet et le bon thread.
func claudeAppURL(url string) (string, bool) {
	rest, ok := strings.CutPrefix(url, "https://claude.ai/code/")
	if !ok || rest == "" {
		return "", false
	}
	return "claude://code/" + rest, true
}

func (s *DashboardService) openWindow(id, title, url string) {
	name := "thread-" + id
	if w, ok := s.app.Window.GetByName(name); ok {
		w.Show()
		w.Focus()
		return
	}
	s.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: name, Title: title, Width: 980, Height: 900, URL: url,
	})
}

// openURL passe par la commande macOS open, avec une app précise si app n'est pas vide.
func openURL(ctx context.Context, app, url string) error {
	args := []string{url}
	if app != "" {
		args = []string{"-a", app, url}
	}
	if out, err := exec.CommandContext(ctx, "/usr/bin/open", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("ouverture de %s : %w : %s", url, err, strings.TrimSpace(string(out)))
	}
	return nil
}

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
