package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestProjectTaskClonesWithoutRemoteAndCountsChecks(t *testing.T) {
	src, err := newMachine(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"app.txt": "app", ".gabitotl/project.md": "notes"} {
		p := filepath.Join(src.root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"commit", "-qm", "chore: start"}} {
		if err := src.git(args...); err != nil {
			t.Fatal(err)
		}
	}
	task := t.TempDir()
	if err := os.WriteFile(filepath.Join(task, "check.sh"), []byte("echo ok app; [ -e .gabitotl ] && echo ok notes || echo not ok notes; echo '# not ok detail'; echo $KEY"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := &taskSpec{Repo: src.root, Remove: []string{".gabitotl"}}
	for without, want := range map[bool][]string{true: {"notes"}, false: nil} {
		m, err := newMachine(t.TempDir(), "")
		if err != nil {
			t.Fatal(err)
		}
		if err := m.clone(spec, without); err != nil {
			t.Fatal(err)
		}
		if out, err := m.exec("git", "remote"); err != nil || out != "" {
			t.Fatalf("the clone keeps a remote: %q %v", out, err)
		}
		out, err := m.script(task, "check.sh", []string{"KEY=ok env"})
		if err != nil {
			t.Fatal(err)
		}
		if passed, failed := parseChecks(out); passed+len(failed) != 3 || !slices.Equal(failed, want) {
			t.Errorf("without=%v: %d passed, failed %v, want failed %v", without, passed, failed, want)
		}
	}
	if _, err := os.Stat(filepath.Join(src.root, ".gabitotl", "project.md")); err != nil {
		t.Errorf("the source repository was touched: %v", err)
	}
}
