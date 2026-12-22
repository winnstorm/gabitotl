package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The fake agent forgets one file until it is told, so exactly one correction is needed.
func TestSolveCorrectsUntilTheWorkIsFinished(t *testing.T) {
	src, err := newMachine(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	task := t.TempDir()
	claude := filepath.Join(task, "claude")
	for p, body := range map[string]string{
		filepath.Join(src.root, "app.txt"): "app\n",
		filepath.Join(task, "1.txt"):       "do it",
		filepath.Join(task, "check.sh"):    "[ -e a ] && echo ok A || echo not ok A; [ -e b ] && echo ok B || echo not ok B file",
		filepath.Join(task, "task.json"): `{"repo":"` + src.root + `","sessions":["1.txt"],"check":"check.sh","corrections":2,
			"opening":"Something is missing:","fixes":[{"check":"B","say":"the second file"}]}`,
		claude: `#!/bin/sh
echo one > a
case "$2" in *"second file"*) echo two > b;; esac
echo '{"type":"result","subtype":"success","num_turns":1,"total_cost_usd":0.5}'
`,
	} {
		if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"commit", "-qm", "chore: start"}} {
		if err := src.git(args...); err != nil {
			t.Fatal(err)
		}
	}
	r, _, err := solve(filepath.Join(t.TempDir(), "1-0"), claude, version{Name: "without"}, agentOptions{Task: task, Runs: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !r.Solved || r.Corrections != 1 || len(r.Sessions) != 2 || r.CostUSD != 1 || r.Added != 2 || strings.Join(r.Missed, ",") != "B file" {
		t.Fatalf("%+v", r)
	}
	if _, err := (&taskSpec{}).correction([]string{"X"}); err == nil {
		t.Fatal("a failed check without words must be an error")
	}
}
