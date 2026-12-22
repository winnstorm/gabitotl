package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const scriptTimeout = 5 * time.Minute

// taskSpec is the optional task.json: a task on a clone of a real repository,
// worked in several sessions that share the files but not the conversation.
type taskSpec struct {
	Repo     string   `json:"repo"`     // local git repository; only its last commit is cloned
	Remove   []string `json:"remove"`   // paths the case without GabitoTL must not see
	Sessions []string `json:"sessions"` // one prompt file per session, in order
	Allow    []string `json:"allow"`    // extra allowed tools
	Setup    string   `json:"setup"`    // script; the KEY=VALUE lines it prints become the environment
	Check    string   `json:"check"`    // script; prints "ok NAME" or "not ok NAME" for every hidden check
	// Corrections is how many times the person comes back in a new chat to say
	// what is missing. Everything spent until the work is finished counts.
	Corrections int    `json:"corrections"`
	Opening     string `json:"opening"` // first line of every correction
	Fixes       []fix  `json:"fixes"`
}

// fix is what a person would say, in their own words, about a failed check.
type fix struct {
	Check string `json:"check"` // start of the check's name
	Say   string `json:"say"`
}

// correction is the message about the failed checks. It is the same for every
// case and never names the hidden checks.
func (t *taskSpec) correction(failed []string) (string, error) {
	lines := []string{t.Opening}
	for _, name := range failed {
		i := slices.IndexFunc(t.Fixes, func(f fix) bool { return strings.HasPrefix(name, f.Check) })
		if i < 0 {
			return "", fmt.Errorf("task.json has no fix for the check %q", name)
		}
		if say := "- " + t.Fixes[i].Say; !slices.Contains(lines, say) {
			lines = append(lines, say)
		}
	}
	return strings.Join(lines, "\n"), nil
}

// size counts what the work added and removed since the start.
func (m *machine) size(head string) (added, removed int, err error) {
	if err := m.git("add", "-A", "-N"); err != nil { // so new files count too
		return 0, 0, err
	}
	out, err := m.exec("git", "diff", "--numstat", head)
	for _, ln := range strings.Split(out, "\n") {
		var a, r int
		if n, _ := fmt.Sscan(ln, &a, &r); n == 2 { // binary files print "-"
			added, removed = added+a, removed+r
		}
	}
	return added, removed, err
}

func loadTask(dir string) (*taskSpec, error) {
	b, err := os.ReadFile(filepath.Join(dir, "task.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var t taskSpec
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, fmt.Errorf("task.json: %w", err)
	}
	if t.Repo == "" || len(t.Sessions) == 0 || t.Check == "" {
		return nil, errors.New("task.json needs repo, sessions and check")
	}
	return &t, nil
}

// clone copies the repository without its remote, so nothing can be pushed.
func (m *machine) clone(t *taskSpec, without bool) error {
	if err := m.git("clone", "-q", "--no-hardlinks", t.Repo, m.root); err != nil {
		return err
	}
	for _, args := range [][]string{
		{"remote", "remove", "origin"},
		{"config", "user.name", "Bench"}, {"config", "user.email", "bench@example.com"}, // so the agent can commit
	} {
		if err := m.git(args...); err != nil {
			return err
		}
	}
	if without {
		for _, p := range t.Remove {
			if err := os.RemoveAll(filepath.Join(m.root, p)); err != nil {
				return err
			}
		}
	}
	return nil
}

// script runs one of the task's scripts in the project and returns its output.
func (m *machine) script(task, name string, env []string) (string, error) {
	abs, err := filepath.Abs(filepath.Join(task, name))
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), scriptTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", abs)
	cmd.Dir, cmd.Env, cmd.WaitDelay = m.root, append(os.Environ(), env...), 5*time.Second
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			err = fmt.Errorf("%w: %s", err, bytes.TrimSpace(ee.Stderr))
		}
		return string(out), fmt.Errorf("%s: %w", name, err)
	}
	return string(out), nil
}

// parseChecks counts the "ok" and "not ok" lines of a check script.
func parseChecks(out string) (passed int, failed []string) {
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		if n, ok := strings.CutPrefix(sc.Text(), "not ok "); ok {
			failed = append(failed, n)
		} else if strings.HasPrefix(sc.Text(), "ok ") {
			passed++
		}
	}
	return passed, failed
}

// add joins the numbers of a later session of the same run.
func (r *agentRun) add(s agentRun) {
	r.Input, r.Output = r.Input+s.Input, r.Output+s.Output
	r.CacheRead, r.CacheWrite = r.CacheRead+s.CacheRead, r.CacheWrite+s.CacheWrite
	r.CostUSD, r.Turns, r.Seconds = r.CostUSD+s.CostUSD, r.Turns+s.Turns, r.Seconds+s.Seconds
	if s.Error != "" {
		r.Error = s.Error
	}
}
