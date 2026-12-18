// Package store persiste l'état des projets et threads dans PostgreSQL.
package store

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Anarion25/multiclaude/internal/report"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type Store struct {
	pool *pgxpool.Pool
}

// Open se connecte à PostgreSQL et applique les migrations.
func Open(ctx context.Context, url string) (*Store, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("connexion PostgreSQL : %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("PostgreSQL injoignable : %w", err)
	}
	s := &Store{pool: pool}
	if err := s.migrate(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return fmt.Errorf("table des migrations : %w", err)
	}
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		var done bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = $1)`, name).Scan(&done); err != nil {
			return err
		}
		if done {
			continue
		}
		sql, err := migrationsFS.ReadFile(name)
		if err != nil {
			return err
		}
		err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migrations (name) VALUES ($1)`, name)
			return err
		})
		if err != nil {
			return fmt.Errorf("migration %s : %w", name, err)
		}
	}
	return nil
}

// Upsert enregistre un rapport. Un rapport plus ancien que l'état connu est ignoré.
// Renvoie true si l'état a changé.
func (s *Store) Upsert(ctx context.Context, r report.Report) (bool, error) {
	changed := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO projects (id, name, url, updated_at) VALUES ($1, $2, $3, $4)
			ON CONFLICT (id) DO UPDATE SET
				name = CASE WHEN EXCLUDED.name <> '' THEN EXCLUDED.name ELSE projects.name END,
				url  = CASE WHEN EXCLUDED.url  <> '' THEN EXCLUDED.url  ELSE projects.url  END,
				updated_at = GREATEST(projects.updated_at, EXCLUDED.updated_at)`,
			r.Project.ID, r.Project.Name, r.Project.URL, r.UpdatedAt); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `
			INSERT INTO threads (id, project_id, title, url, state, progress_done, progress_total,
			                     current_step, summary, needs_you, reported_at, ingested_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11, now())
			ON CONFLICT (id) DO UPDATE SET
				project_id = EXCLUDED.project_id, title = EXCLUDED.title, url = EXCLUDED.url,
				state = EXCLUDED.state, progress_done = EXCLUDED.progress_done,
				progress_total = EXCLUDED.progress_total, current_step = EXCLUDED.current_step,
				summary = EXCLUDED.summary, needs_you = EXCLUDED.needs_you,
				reported_at = EXCLUDED.reported_at, ingested_at = now()
			WHERE threads.reported_at < EXCLUDED.reported_at`,
			r.Thread.ID, r.Project.ID, r.Thread.Title, r.Thread.URL, r.State,
			r.Progress.Done, r.Progress.Total, r.CurrentStep, r.Summary, r.NeedsYou, r.UpdatedAt)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		changed = true
		_, err = tx.Exec(ctx, `
			INSERT INTO thread_events (thread_id, state, progress_done, progress_total, current_step, reported_at)
			VALUES ($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING`,
			r.Thread.ID, r.State, r.Progress.Done, r.Progress.Total, r.CurrentStep, r.UpdatedAt)
		return err
	})
	return changed, err
}

// Filtres proposés dans l'interface.
const (
	FilterAll      = "all"
	FilterActive   = "active"
	FilterNeedsYou = "needs_you"
	FilterReview   = "review"
	FilterDone     = "done"
)

// ThreadView est la ligne affichée dans la liste et la mosaïque.
type ThreadView struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	ProjectID   string    `json:"projectId"`
	ProjectName string    `json:"projectName"`
	ProjectURL  string    `json:"projectUrl"`
	State       string    `json:"state"`
	Done        int       `json:"done"`
	Total       int       `json:"total"`
	Percent     int       `json:"percent"`
	CurrentStep string    `json:"currentStep"`
	Summary     string    `json:"summary"`
	NeedsYou    string    `json:"needsYou"`
	ReportedAt  time.Time `json:"reportedAt"`
}

// Counts alimente les compteurs des filtres.
type Counts struct {
	All      int `json:"all"`
	Active   int `json:"active"`
	NeedsYou int `json:"needsYou"`
	Review   int `json:"review"`
	Done     int `json:"done"`
}

func filterClause(filter string) (string, error) {
	switch filter {
	case "", FilterAll:
		return "TRUE", nil
	case FilterActive:
		return "t.state IN ('working','blocked','review_ready')", nil
	case FilterNeedsYou:
		return "(t.state = 'blocked' OR (t.needs_you <> '' AND t.state NOT IN ('done','failed','stopped')))", nil
	case FilterReview:
		return "t.state = 'review_ready'", nil
	case FilterDone:
		return "t.state IN ('done','failed','stopped')", nil
	}
	return "", fmt.Errorf("filtre inconnu %q", filter)
}

// ListThreads renvoie les threads filtrés, ceux qui t'attendent en tête.
func (s *Store) ListThreads(ctx context.Context, filter, query string) ([]ThreadView, error) {
	where, err := filterClause(filter)
	if err != nil {
		return nil, err
	}
	sql := `
		SELECT t.id, t.title, t.url, p.id, p.name, p.url, t.state, t.progress_done, t.progress_total,
		       t.current_step, t.summary, t.needs_you, t.reported_at
		FROM threads t JOIN projects p ON p.id = t.project_id
		WHERE ` + where + `
		  AND ($1 = '' OR t.title ILIKE '%' || $1 || '%' OR p.name ILIKE '%' || $1 || '%')
		ORDER BY (t.state = 'blocked' OR t.needs_you <> '') AND t.state NOT IN ('done','failed','stopped') DESC,
		         t.reported_at DESC`
	rows, err := s.pool.Query(ctx, sql, strings.TrimSpace(query))
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (ThreadView, error) {
		var v ThreadView
		err := row.Scan(&v.ID, &v.Title, &v.URL, &v.ProjectID, &v.ProjectName, &v.ProjectURL, &v.State,
			&v.Done, &v.Total, &v.CurrentStep, &v.Summary, &v.NeedsYou, &v.ReportedAt)
		v.Percent = report.Progress{Done: v.Done, Total: v.Total}.Percent()
		return v, err
	})
	if out == nil {
		out = []ThreadView{}
	}
	return out, err
}

// CountThreads renvoie le nombre de threads par filtre.
func (s *Store) CountThreads(ctx context.Context) (Counts, error) {
	var c Counts
	err := s.pool.QueryRow(ctx, `
		SELECT count(*),
		       count(*) FILTER (WHERE state IN ('working','blocked','review_ready')),
		       count(*) FILTER (WHERE state = 'blocked' OR (needs_you <> '' AND state NOT IN ('done','failed','stopped'))),
		       count(*) FILTER (WHERE state = 'review_ready'),
		       count(*) FILTER (WHERE state IN ('done','failed','stopped'))
		FROM threads`).Scan(&c.All, &c.Active, &c.NeedsYou, &c.Review, &c.Done)
	return c, err
}

// Thread renvoie un thread par son identifiant.
func (s *Store) Thread(ctx context.Context, id string) (ThreadView, error) {
	all, err := s.ListThreads(ctx, FilterAll, "")
	if err != nil {
		return ThreadView{}, err
	}
	for _, t := range all {
		if t.ID == id {
			return t, nil
		}
	}
	return ThreadView{}, fmt.Errorf("thread %s introuvable", id)
}
