package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/winnstorm/gabitotl/internal/selfupdate"
	"github.com/winnstorm/gabitotl/internal/version"
)

func pinVersion(t *testing.T, v string) *int {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	oldV, oldL, oldR := version.Version, latestReleaseFn, refreshLaterFn
	t.Cleanup(func() { version.Version, latestReleaseFn, refreshLaterFn = oldV, oldL, oldR })
	refreshes := 0
	version.Version = v
	latestReleaseFn = func(context.Context) (string, error) { return "0.4.0", nil }
	refreshLaterFn = func() { refreshes++ }
	return &refreshes
}

func TestUpdateNoticeAtSessionStart(t *testing.T) {
	refreshes := pinVersion(t, "0.3.1")
	root := initProject(t)
	hook := func() string { return okRun(t, root, "persona", "mode", "--hook", "--format", "text") }
	if out := hook(); strings.Contains(out, "available") || *refreshes != 1 {
		t.Errorf("first session only looks: %q, %d", out, *refreshes)
	}
	okRun(t, root, "update", "--refresh")
	if out := hook(); !strings.Contains(out, "GabitoTL 0.4.0 is available (installed: 0.3.1)") || *refreshes != 1 {
		t.Errorf("%q, %d", out, *refreshes)
	}
	if out := hook(); strings.Contains(out, "available") {
		t.Errorf("told twice: %q", out)
	}
	okRun(t, root, "update", "--notices", "off")
	home, _ := os.UserHomeDir()
	if !selfupdate.LoadState(home).Off {
		t.Error("notices are still on")
	}
}

func TestUpdateCommandOnlyPlansWithoutYes(t *testing.T) {
	pinVersion(t, "0.3.1")
	root := initProject(t)
	if out := okRun(t, root, "update"); !strings.Contains(out, "new version: 0.4.0") || !strings.Contains(out, "--yes") {
		t.Errorf("%q", out)
	}
	version.Version = "0.4.0"
	if out := okRun(t, root, "update", "--yes"); !strings.Contains(out, "nothing to update") {
		t.Errorf("%q", out)
	}
	if r := runIn(t, "", false, root, "update", "--notices", "maybe"); r.code != ExitUsage {
		t.Errorf("%+v", r)
	}
}

func TestLargeProjectIsOfferedTheModeOnce(t *testing.T) {
	root := initProject(t)
	hook := func() string { return okRun(t, root, "persona", "mode", "--hook", "--format", "text") }
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", root, "-c", "core.hooksPath=/nonexistent", "-c", "user.name=a", "-c", "user.email=a@example.com"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	git("init", "-q")
	for i := 0; i < largeFiles; i++ {
		if err := os.WriteFile(filepath.Join(root, "f"+strconv.Itoa(i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git("add", "-A")
	git("commit", "-qm", "feat: files")
	if out := hook(); strings.Contains(out, "large") {
		t.Errorf("few commits: %q", out)
	}
	for i := 0; i < largeCommits; i++ {
		git("commit", "-q", "--allow-empty", "-m", "chore: step")
	}
	if out := hook(); !strings.Contains(out, "offer the large-project mode once") {
		t.Errorf("%q", out)
	}
	if out := hook(); strings.Contains(out, "large") {
		t.Errorf("offered twice: %q", out)
	}
}
