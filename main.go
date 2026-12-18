// MultiClaude : tableau de bord local de tes projets et threads Claude.
package main

import (
	"context"
	"embed"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Anarion25/multiclaude/internal/ghsync"
	"github.com/Anarion25/multiclaude/internal/ingest"
	"github.com/Anarion25/multiclaude/internal/store"
)

//go:embed assets
var assets embed.FS

func main() {
	cfg := loadConfig()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("base de données : %v", err)
	}
	defer db.Close()

	svc := &DashboardService{store: db, statusDir: cfg.StatusDir, replyMode: cfg.ReplyMode}

	app := application.New(application.Options{
		Name:        "MultiClaude",
		Description: "Tableau de bord local de tes projets Claude",
		Services:    []application.Service{application.NewService(svc)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(mustSub(assets, "assets"))},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	svc.app = app

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:   "main",
		Title:  "MultiClaude",
		Width:  1280,
		Height: 820,
		URL:    "/",
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHiddenInset,
			InvisibleTitleBarHeight: 38,
		},
	})

	w := &ingest.Watcher{
		Dir:      cfg.StatusDir,
		Sink:     db,
		OnChange: func() { app.Event.Emit("threads:changed") },
		Log:      slog.Default(),
	}
	if cfg.StatusRepo != "" {
		if run, err := ghsync.GhRunner(); err != nil {
			slog.Warn("synchronisation GitHub désactivée", "err", err)
		} else {
			sy := &ghsync.Syncer{Repo: cfg.StatusRepo, Branch: cfg.StatusBranch, Folder: "status", Dir: cfg.StatusDir, Run: run}
			go sy.Loop(ctx)
		}
	}
	go func() {
		if err := w.Run(ctx); err != nil {
			slog.Error("surveillance du dossier d'état", "err", err)
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

type config struct {
	DatabaseURL  string
	StatusDir    string
	StatusRepo   string
	StatusBranch string
	ReplyMode    string
}

func loadConfig() config {
	home, _ := os.UserHomeDir()
	c := config{
		DatabaseURL:  "postgres://localhost:5433/multiclaude?sslmode=disable",
		StatusDir:    filepath.Join(home, "MultiClaude", "status"),
		StatusRepo:   "Anarion25/multiclaude",
		StatusBranch: "status",
		ReplyMode:    "claude-app",
	}
	if v, ok := os.LookupEnv("MULTICLAUDE_STATUS_REPO"); ok {
		c.StatusRepo = v // vide : synchronisation GitHub désactivée
	}
	if v := os.Getenv("MULTICLAUDE_STATUS_BRANCH"); v != "" {
		c.StatusBranch = v
	}
	if v := os.Getenv("MULTICLAUDE_REPLY"); v != "" {
		c.ReplyMode = v
	}
	if v := os.Getenv("MULTICLAUDE_DATABASE_URL"); v != "" {
		c.DatabaseURL = v
	}
	if v := os.Getenv("MULTICLAUDE_STATUS_DIR"); v != "" {
		c.StatusDir = v
	}
	return c
}
