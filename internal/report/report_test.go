package report

import "testing"

const sample = `{
  "version": 1,
  "project": {"id": "chan_1", "name": "MULTICLAUDE", "url": "https://claude.ai/code/project/chan_1"},
  "thread": {"id": "cmsg_1", "title": "Créer le tableau de bord", "url": "https://claude.ai/code/project/chan_1?thread=cmsg_1"},
  "state": "working",
  "progress": {"done": 3, "total": 7},
  "current_step": "Vue mosaïque",
  "summary": "Prototype en cours",
  "needs_you": "",
  "updated_at": "2026-12-17T10:00:00Z"
}`

func TestParseOK(t *testing.T) {
	r, err := Parse([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if got := r.Progress.Percent(); got != 42 {
		t.Fatalf("pourcentage = %d, attendu 42", got)
	}
}

func TestParseRejects(t *testing.T) {
	cases := map[string]string{
		"état":     `{"version":1,"project":{"id":"p"},"thread":{"id":"t"},"state":"x","updated_at":"2026-12-17T10:00:00Z"}`,
		"url":      `{"version":1,"project":{"id":"p","url":"https://evil.example"},"thread":{"id":"t"},"state":"done","updated_at":"2026-12-17T10:00:00Z"}`,
		"progress": `{"version":1,"project":{"id":"p"},"thread":{"id":"t"},"state":"done","progress":{"done":5,"total":2},"updated_at":"2026-12-17T10:00:00Z"}`,
		"version":  `{"version":2,"project":{"id":"p"},"thread":{"id":"t"},"state":"done","updated_at":"2026-12-17T10:00:00Z"}`,
	}
	for name, c := range cases {
		if _, err := Parse([]byte(c)); err == nil {
			t.Errorf("%s : erreur attendue", name)
		}
	}
}

func TestPercentBounds(t *testing.T) {
	if (Progress{}).Percent() != 0 || (Progress{Done: 4, Total: 4}).Percent() != 100 {
		t.Fatal("bornes incorrectes")
	}
}
