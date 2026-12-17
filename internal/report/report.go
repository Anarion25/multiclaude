// Package report définit le format des fichiers d'état publiés par les threads Claude.
package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// État d'un thread, aligné sur les états des projets claude.ai.
const (
	StateWorking     = "working"
	StateBlocked     = "blocked"
	StateReviewReady = "review_ready"
	StateDone        = "done"
	StateFailed      = "failed"
	StateStopped     = "stopped"
)

var validStates = map[string]bool{
	StateWorking: true, StateBlocked: true, StateReviewReady: true,
	StateDone: true, StateFailed: true, StateStopped: true,
}

// Report est le contenu d'un fichier <thread_id>.json déposé par un thread.
type Report struct {
	Version     int       `json:"version"`
	Project     Project   `json:"project"`
	Thread      Thread    `json:"thread"`
	State       string    `json:"state"`
	Progress    Progress  `json:"progress"`
	CurrentStep string    `json:"current_step"`
	Summary     string    `json:"summary"`
	NeedsYou    string    `json:"needs_you"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Project struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Thread struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
}

// Progress reprend les étapes de la checklist du thread.
type Progress struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// Percent renvoie l'avancement entre 0 et 100.
func (p Progress) Percent() int {
	if p.Total <= 0 {
		return 0
	}
	d := p.Done
	if d > p.Total {
		d = p.Total
	}
	if d < 0 {
		d = 0
	}
	return d * 100 / p.Total
}

// Parse décode et valide un rapport.
func Parse(data []byte) (Report, error) {
	var r Report
	dec := json.NewDecoder(strings.NewReader(string(data)))
	if err := dec.Decode(&r); err != nil {
		return Report{}, fmt.Errorf("json invalide : %w", err)
	}
	if err := r.Validate(); err != nil {
		return Report{}, err
	}
	return r, nil
}

// Validate vérifie les champs obligatoires et la cohérence.
func (r Report) Validate() error {
	var errs []error
	if r.Version != 1 {
		errs = append(errs, fmt.Errorf("version %d non prise en charge", r.Version))
	}
	if r.Project.ID == "" {
		errs = append(errs, errors.New("project.id manquant"))
	}
	if r.Thread.ID == "" {
		errs = append(errs, errors.New("thread.id manquant"))
	}
	if !validStates[r.State] {
		errs = append(errs, fmt.Errorf("état inconnu %q", r.State))
	}
	if r.Progress.Total < 0 || r.Progress.Done < 0 || r.Progress.Done > r.Progress.Total {
		errs = append(errs, fmt.Errorf("avancement incohérent %d/%d", r.Progress.Done, r.Progress.Total))
	}
	if r.UpdatedAt.IsZero() {
		errs = append(errs, errors.New("updated_at manquant"))
	}
	for _, u := range []string{r.Project.URL, r.Thread.URL} {
		if u != "" && !strings.HasPrefix(u, "https://claude.ai/") {
			errs = append(errs, fmt.Errorf("url hors de claude.ai refusée : %s", u))
		}
	}
	return errors.Join(errs...)
}
