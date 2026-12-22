package cli

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/winnstorm/gabitotl/internal/budget"
)

func okRun(t *testing.T, root string, args ...string) string {
	t.Helper()
	r := runIn(t, "", false, root, args...)
	if r.code != 0 {
		t.Fatalf("%v: %+v", args, r)
	}
	return r.out
}

func board(t *testing.T) string {
	t.Helper()
	root := initProject(t)
	okRun(t, root, "roadmap", "init", "--name", "Shop")
	okRun(t, root, "roadmap", "stage", "Base")
	okRun(t, root, "roadmap", "add", "Login", "--check", "test passes")
	okRun(t, root, "roadmap", "add", "--check", "test passes", "Cart")
	return root
}

func TestRoadmapCommands(t *testing.T) {
	root := board(t)
	if r := runIn(t, "", false, root, "roadmap", "init"); r.code == 0 {
		t.Error("init must not replace a roadmap")
	}
	okRun(t, root, "roadmap", "start", "T1")
	okRun(t, root, "roadmap", "note", "T1", "form", "ready")
	if out := okRun(t, root, "roadmap", "next"); !strings.Contains(out, "T1 Login [doing]") || !strings.Contains(out, "left at: form ready") {
		t.Errorf("next: %q", out)
	}
	if r := runIn(t, "", false, root, "roadmap", "done", "T1"); r.code == 0 {
		t.Error("done without a proof must fail")
	}
	if out := okRun(t, root, "roadmap", "done", "T1", "--proof", "ran it"); !strings.Contains(out, "next: T2 Cart") {
		t.Errorf("done: %q", out)
	}
	if out := okRun(t, root, "roadmap", "done", "--proof", "ran it", "T2"); !strings.Contains(out, "stage review") {
		t.Errorf("last task: %q", out)
	}
	for _, args := range [][]string{{"roadmap", "stage"}, {"roadmap", "pause", "x"}} {
		if r := runIn(t, "", false, root, args...); r.code != ExitUsage {
			t.Errorf("%v: %+v", args, r)
		}
	}
}

func TestRoadmapNeedsAProject(t *testing.T) {
	if r := runIn(t, "", false, t.TempDir(), "roadmap", "init"); r.code == 0 {
		t.Errorf("%+v", r)
	}
}

func TestSessionStartResumesTheRoadmap(t *testing.T) {
	root := board(t)
	hook := func() string { return okRun(t, root, "persona", "mode", "--hook", "--format", "text") }
	okRun(t, root, "roadmap", "start", "T1")
	okRun(t, root, "context", "checkpoint", "--next", "validate the form")
	for _, want := range []string{"Persona mode", "Large-project mode is on", "In progress: T1 Login", "Left at: validate the form"} {
		if out := hook(); !strings.Contains(out, want) {
			t.Errorf("missing %q in %q", want, out)
		}
	}
	okRun(t, root, "roadmap", "pause")
	if out := hook(); strings.Contains(out, "Large-project") {
		t.Errorf("paused: %q", out)
	}
	okRun(t, root, "roadmap", "resume")
	if err := os.WriteFile(layoutOf(root).Roadmap(), []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := hook(); !strings.Contains(out, "roadmap cannot be read") {
		t.Errorf("broken: %q", out)
	}
}

func TestSessionStartResumesTheLastCheckpoint(t *testing.T) {
	root := initProject(t)
	hook := func() string { return okRun(t, root, "persona", "mode", "--hook", "--format", "text") }
	if out := hook(); strings.Contains(out, "checkpoint") {
		t.Errorf("nothing to resume: %q", out)
	}
	okRun(t, root, "context", "checkpoint", "--progress", "menu done", "--next", "footer")
	if out := hook(); !strings.Contains(out, "Done: menu done") || !strings.Contains(out, "Next: footer") {
		t.Errorf("%q", out)
	}
	old := nowFn
	t.Cleanup(func() { nowFn = old })
	nowFn = func() time.Time { return time.Now().Add(resumeMaxAge + time.Hour) }
	if out := hook(); strings.Contains(out, "footer") {
		t.Errorf("a stale checkpoint must not be offered: %q", out)
	}
}

func TestAutomaticCheckpointTellsTheState(t *testing.T) {
	root := board(t)
	okRun(t, root, "roadmap", "start", "T1")
	for _, a := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "core.hooksPath=/nonexistent", "-c", "user.name=a", "-c", "user.email=a@example.com", "commit", "-qm", "feat: first"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, a...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %v %s", a, err, out)
		}
	}
	if err := os.WriteFile(root+"/new.txt", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var st budget.State
	fillState(root, &st)
	if st.Task != "T1" || st.NextStep != "T1 Login" || len(st.Files) != 1 || st.Files[0] != "new.txt" ||
		!strings.Contains(st.Progress, "feat: first") || !strings.Contains(st.Progress, "In progress: T1") {
		t.Errorf("%+v", st)
	}
	st = budget.State{Progress: "mine", NextStep: "also mine"}
	fillState(root, &st)
	if st.Progress != "mine" || st.NextStep != "also mine" {
		t.Errorf("explicit text must win: %+v", st)
	}
}
