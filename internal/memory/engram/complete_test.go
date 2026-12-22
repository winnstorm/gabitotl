package engram

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/winnstorm/gabitotl/internal/memory"
)

// cutRunner answers a search with a preview and an export with the whole note.
type cutRunner struct {
	whole     string
	exportErr error
	path      string
}

func (r *cutRunner) Run(_ context.Context, args ...string) ([]byte, []byte, error) {
	if args[0] == "export" {
		if r.exportErr != nil {
			return nil, nil, r.exportErr
		}
		r.path = args[1]
		b, _ := json.Marshal(map[string]any{"observations": []map[string]any{{"id": 7, "content": r.whole}}})
		return []byte("Exported to " + args[1] + "\n"), nil, os.WriteFile(args[1], b, 0o600)
	}
	return []byte("Found 1 memories:\n\n[1] #7 (pending) — Privacy (2026-12-22)\n    " + r.whole[:300] +
		"...\n    2026-12-22 08:00:00 | project: demo | scope: project\n"), nil, nil
}

func TestSearchReturnsWholeNotes(t *testing.T) {
	body := strings.Repeat("stage 2 is pending. ", 40) + "The checkout answers 409."
	r := &cutRunner{whole: body + "\n\n**Actor**: gabi\n**Files**: a.go, b.go"}
	p := New(Options{Runner: r, Project: "demo"})
	got, err := p.Search(context.Background(), memory.Query{Text: "privacy"})
	if err != nil || len(got) != 1 {
		t.Fatalf("got=%v err=%v", got, err)
	}
	e := got[0]
	if e.Content != body || e.Actor != "gabi" || !slices.Equal(e.Files, []string{"a.go", "b.go"}) || e.Title != "Privacy" || e.Timestamp.IsZero() {
		t.Fatalf("entry %+v", e)
	}
	if _, err := os.Stat(r.path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the export must be removed: %v", err)
	}
	r.exportErr = errors.New("boom")
	if got, err = p.Search(context.Background(), memory.Query{Text: "privacy"}); err != nil || len(got) != 1 || !strings.HasSuffix(got[0].Content, "...") {
		t.Fatalf("a failed export must keep the preview: %v %v", got, err)
	}
}

type unknownProject struct{}

func (unknownProject) Run(context.Context, ...string) ([]byte, []byte, error) {
	return nil, []byte("engram: unknown project: demo\n"), errors.New("exit status 1")
}

func TestSearchProjectWithoutNotes(t *testing.T) {
	got, err := New(Options{Runner: unknownProject{}, Project: "demo"}).Search(context.Background(), memory.Query{Text: "x"})
	if err != nil || len(got) != 0 {
		t.Fatalf("got=%v err=%v", got, err)
	}
}
