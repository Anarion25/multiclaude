package main

import (
	"context"
	"fmt"
	"io/fs"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Anarion25/multiclaude/internal/store"
)

// DashboardService est exposé à l'interface (appels main.DashboardService.*).
type DashboardService struct {
	app       *application.App
	store     *store.Store
	statusDir string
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

// OpenThread ouvre la page claude.ai du thread dans une fenêtre dédiée de l'app.
// C'est là que tu réponds, au clavier ou en dictée macOS : le message part de ton compte.
func (s *DashboardService) OpenThread(ctx context.Context, id string) error {
	t, err := s.store.Thread(ctx, id)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(t.URL, "https://claude.ai/") {
		return fmt.Errorf("aucun lien claude.ai pour ce thread")
	}
	name := "thread-" + id
	if w, ok := s.app.Window.GetByName(name); ok {
		w.Show()
		w.Focus()
		return nil
	}
	s.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   name,
		Title:  t.ProjectName + " · " + t.Title,
		Width:  980,
		Height: 900,
		URL:    t.URL,
	})
	return nil
}

func mustSub(f fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(f, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
