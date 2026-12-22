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
	"sort"
	"strings"
	"sync"
	"time"
)

const runTimeout = 40 * time.Minute // of one session

type agentOptions struct {
	Task, Model string
	Keep        string // directory for transcripts, diffs and check output
	Runs        int
	MaxUSD      float64
	Baseline    bool // also solve it without GabitoTL
}

// agentRun is one run of one case, with the numbers the runtime reported.
type agentRun struct {
	Case       string     `json:"case,omitempty"`
	Round      int        `json:"round,omitempty"`
	Solved     bool       `json:"solved"` // decided by the hidden tests
	Input      int        `json:"input_tokens"`
	CacheWrite int        `json:"cache_write_tokens"`
	CacheRead  int        `json:"cache_read_tokens"`
	Output     int        `json:"output_tokens"`
	CostUSD    float64    `json:"cost_usd"` // at API prices; a plan is not charged this
	Turns      int        `json:"turns"`
	Seconds    float64    `json:"seconds"`
	Passed     int        `json:"checks_passed,omitempty"`
	Failed     []string   `json:"checks_failed,omitempty"`
	Sessions   []agentRun `json:"sessions,omitempty"`
	// Corrections is how many times the person had to come back; Missed is what
	// was wrong before the first one.
	Corrections int      `json:"corrections"`
	Missed      []string `json:"missed_first,omitempty"`
	Added       int      `json:"lines_added,omitempty"`
	Removed     int      `json:"lines_removed,omitempty"`
	Error       string   `json:"error,omitempty"`
}

type agentReport struct {
	Task          string     `json:"task"`
	Model         string     `json:"model"`
	ClaudeVersion string     `json:"claude_version"`
	Date          string     `json:"date"`
	PlanBefore    float64    `json:"plan_5h_used_first"`
	PlanAfter     float64    `json:"plan_5h_used_last"`
	Runs          []agentRun `json:"runs"`
}

// runAgent solves the task with every version, and without GabitoTL when asked. The cases
// of a round run at the same time, so all of them see the same conditions.
func runAgent(work string, vs versions, o agentOptions) (agentReport, error) {
	rep := agentReport{Task: filepath.Base(o.Task), Model: o.Model, Date: time.Now().Format("2006-01-02")}
	if o.Task == "" || o.Runs < 1 {
		return rep, errors.New("--task and a positive --runs are needed")
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		return rep, err
	}
	if b, err := exec.Command(claude, "--version").Output(); err == nil {
		rep.ClaudeVersion = strings.TrimSpace(string(b))
	}
	cases := vs
	if o.Baseline {
		cases = append(versions{{Name: "without"}}, vs...)
	}
	for round := 1; round <= o.Runs; round++ {
		runs, plans := make([]agentRun, len(cases)), make([][]float64, len(cases))
		var wg sync.WaitGroup
		for i, c := range cases {
			wg.Add(1)
			go func() {
				defer wg.Done()
				r, plan, err := solve(filepath.Join(work, fmt.Sprintf("%d-%d", round, i)), claude, c, o)
				if err != nil {
					r.Error = err.Error()
				}
				r.Case, r.Round = c.Name, round
				runs[i], plans[i] = r, plan
			}()
		}
		wg.Wait()
		rep.Runs = append(rep.Runs, runs...)
		for _, ps := range plans {
			for _, p := range ps {
				if rep.PlanBefore == 0 || p < rep.PlanBefore {
					rep.PlanBefore = p
				}
				rep.PlanAfter = max(rep.PlanAfter, p)
			}
		}
	}
	return rep, nil
}

func solve(dir, claude string, c version, o agentOptions) (agentRun, []float64, error) {
	var r agentRun
	m, err := newMachine(dir, c.Bin)
	if err != nil {
		return r, nil, err
	}
	spec, err := loadTask(o.Task)
	if err != nil {
		return r, nil, err
	}
	files := []string{"prompt.txt"}
	if spec != nil {
		files = spec.Sessions
		err = m.clone(spec, c.Bin == "")
	} else {
		err = errors.Join(os.CopyFS(m.root, os.DirFS(filepath.Join(o.Task, "repo"))), m.git("init", "-q", "-b", "main"))
	}
	if err != nil {
		return r, nil, err
	}
	var prompts []string
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(o.Task, f))
		if err != nil {
			return r, nil, err
		}
		prompts = append(prompts, string(b))
	}
	var env []string
	if spec != nil && spec.Setup != "" {
		out, err := m.script(o.Task, spec.Setup, nil)
		if err != nil {
			return r, nil, err
		}
		env = strings.Fields(out)
	}
	path := "/usr/bin:/bin"
	for _, tool := range []string{"node", "go"} {
		if t, err := exec.LookPath(tool); err == nil {
			path = filepath.Dir(t) + ":" + path
		}
	}
	mcp := ""
	if c.Bin != "" {
		// The code index leaves a service running; the home's path is unique to this run.
		defer func() { _ = exec.Command("pkill", "-f", m.home+"/").Run() }()
		if err := m.setup(); err != nil {
			return r, nil, err
		}
		bin := filepath.Join(dir, "bin")
		if err := m.install(bin); err != nil {
			return r, nil, err
		}
		path = bin + ":" + path
		if spec != nil { // as a person has it: memory and, if the release brings it, the code index
			if mcp, err = m.connect(bin); err != nil {
				return r, nil, err
			}
		}
	}
	if err := errors.Join(m.git("add", "-A"), m.git("commit", "--allow-empty", "-qm", "chore: start")); err != nil {
		return r, nil, err
	}
	head, err := m.exec("git", "rev-parse", "HEAD")
	if err != nil {
		return r, nil, err
	}
	var plans []float64
	head = strings.TrimSpace(head)
	keep := func(name string) string { return filepath.Join(keepDir(o.Keep, dir), name) }
	chat := func(prompt string) error {
		one, plan, err := m.session(claude, prompt, path, mcp, env, spec, o, keep(fmt.Sprintf("session-%d.jsonl", len(r.Sessions)+1)))
		plans = append(plans, plan...)
		r.add(one)
		r.Sessions = append(r.Sessions, one)
		return err
	}
	for _, prompt := range prompts {
		if err := chat(prompt); err != nil {
			return r, plans, err
		}
	}
	if spec == nil {
		r.Sessions = nil
		r.Solved, err = verify(m.root, filepath.Join(o.Task, "hidden"))
		return r, plans, err
	}
	for {
		if r.Added, r.Removed, err = m.size(head); err != nil {
			return r, plans, err
		}
		if o.Keep != "" {
			diff, err := m.exec("git", "diff", head)
			if err = errors.Join(err, os.WriteFile(keep(fmt.Sprintf("work-%d.diff", r.Corrections)), []byte(diff), 0o600)); err != nil {
				return r, plans, err
			}
		}
		out, err := m.script(o.Task, spec.Check, append(env, "BENCH_START="+head))
		if o.Keep != "" {
			err = errors.Join(err, os.WriteFile(keep(fmt.Sprintf("checks-%d.txt", r.Corrections)), []byte(out), 0o600))
		}
		r.Passed, r.Failed = parseChecks(out)
		r.Solved = err == nil && r.Passed > 0 && len(r.Failed) == 0
		if r.Corrections == 0 {
			r.Missed = r.Failed
		}
		if err != nil || len(r.Failed) == 0 || r.Corrections == spec.Corrections {
			return r, plans, err
		}
		prompt, err := spec.correction(r.Failed)
		if err != nil {
			return r, plans, err
		}
		r.Corrections++
		if err := chat(prompt); err != nil {
			return r, plans, err
		}
	}
}

func keepDir(keep, dir string) string { return filepath.Join(keep, filepath.Base(dir)) }

// session is one conversation with the agent, from a clean context.
func (m *machine) session(claude, prompt, path, mcp string, env []string, spec *taskSpec, o agentOptions, log string) (agentRun, []float64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), runTimeout)
	defer cancel()
	allow := "Read,Edit,Write,Grep,Glob,Skill,Bash(go test:*),Bash(go vet:*),Bash(go build:*),Bash(gofmt:*),Bash(git status:*),Bash(git diff:*),Bash(git log:*),Bash(ls:*),Bash(gabitotl:*)"
	if spec != nil {
		allow = strings.Join(append([]string{allow}, spec.Allow...), ",")
	}
	// Only the project's settings are read, so the person's own instructions,
	// skills, plugins and MCP servers never reach a case. Anything outside the
	// allowed tools is refused, not asked.
	args := []string{"-p", prompt, "--model", o.Model,
		"--setting-sources", "project", "--strict-mcp-config", "--no-session-persistence",
		"--permission-mode", "dontAsk", "--tools", "Read,Edit,Write,Grep,Glob,Bash,Skill",
		"--allowedTools", allow,
		"--max-budget-usd", fmt.Sprint(o.MaxUSD), "--output-format", "stream-json", "--verbose"}
	if mcp != "" {
		args = append(args, "--mcp-config", mcp)
	}
	cmd := exec.CommandContext(ctx, claude, args...)
	cmd.Dir = m.root
	cmd.Env = append([]string{"PATH=" + path}, env...)
	for _, e := range os.Environ() {
		if k, _, _ := strings.Cut(e, "="); k != "PATH" && !strings.HasPrefix(k, "CLAUDE") && !strings.HasPrefix(k, "ENGRAM") {
			cmd.Env = append(cmd.Env, e)
		}
	}
	cmd.WaitDelay = 5 * time.Second
	start := time.Now()
	out, runErr := cmd.Output()
	r, plan, err := parseStream(out)
	r.Seconds = time.Since(start).Seconds()
	if err != nil {
		err = errors.Join(err, runErr)
	}
	if o.Keep != "" {
		err = errors.Join(err, os.MkdirAll(filepath.Dir(log), 0o700), os.WriteFile(log, out, 0o600))
	}
	return r, plan, err
}

// install puts the configured version inside the project, where the agent reads
// it, and a gabitotl on PATH that always uses the throwaway home.
func (m *machine) install(bin string) error {
	dst := filepath.Join(m.root, ".claude")
	if err := os.CopyFS(dst, os.DirFS(filepath.Join(m.home, ".claude"))); err != nil {
		return err
	}
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	if e, err := exec.LookPath("engram"); err == nil { // the memory, with an empty database
		if err := m.wrap(bin, "engram", e); err != nil {
			return err
		}
	}
	return m.wrap(bin, "gabitotl", m.bin)
}

// wrap puts a program on the agent's PATH that always uses the throwaway home.
func (m *machine) wrap(bin, name, target string) error {
	q := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	return os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nHOME="+q(m.home)+" exec "+q(target)+" \"$@\"\n"), 0o755)
}

// connect installs the code index when the release offers it, and returns the
// file with the MCP servers the release registered.
func (m *machine) connect(bin string) (string, error) {
	if out, err := m.exec(m.bin, "index", "status"); err == nil && strings.Contains(out, "index install") {
		if _, err := m.exec(m.bin, "index", "install", "--yes"); err != nil {
			return "", err
		}
		if err := m.wrap(bin, "codegraph", filepath.Join(m.home, ".local", "bin", "codegraph")); err != nil {
			return "", err
		}
		for _, args := range [][]string{{"index", "setup", "--yes"}, {"runtime", "apply", "--runtime", "claude-code"}} {
			if _, err := m.exec(m.bin, args...); err != nil {
				return "", err
			}
		}
		if err := os.WriteFile(filepath.Join(m.root, ".git", "info", "exclude"), []byte(".codegraph/\n"), 0o644); err != nil {
			return "", err
		}
	}
	return filepath.Join(m.home, ".claude.json"), nil
}

func parseStream(out []byte) (agentRun, []float64, error) {
	var r agentRun
	var plan []float64
	found := false
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var e struct {
			Type    string  `json:"type"`
			Subtype string  `json:"subtype"`
			IsError bool    `json:"is_error"`
			Turns   int     `json:"num_turns"`
			Cost    float64 `json:"total_cost_usd"`
			Models  map[string]struct {
				In         int `json:"inputTokens"`
				Out        int `json:"outputTokens"`
				CacheRead  int `json:"cacheReadInputTokens"`
				CacheWrite int `json:"cacheCreationInputTokens"`
			} `json:"modelUsage"`
			Rate struct {
				Windows map[string]struct {
					Used float64 `json:"utilization"`
				} `json:"unifiedWindows"`
			} `json:"rate_limit_info"`
		}
		if json.Unmarshal(sc.Bytes(), &e) != nil {
			continue
		}
		if w, ok := e.Rate.Windows["five_hour"]; ok {
			plan = append(plan, w.Used)
		}
		if e.Type != "result" {
			continue
		}
		found, r.Turns, r.CostUSD = true, e.Turns, e.Cost
		for _, u := range e.Models { // helpers may use another model
			r.Input, r.Output = r.Input+u.In, r.Output+u.Out
			r.CacheRead, r.CacheWrite = r.CacheRead+u.CacheRead, r.CacheWrite+u.CacheWrite
		}
		if e.IsError || e.Subtype != "success" {
			r.Error = "the agent ended with " + e.Subtype
		}
	}
	if err := sc.Err(); err != nil {
		return r, plan, err
	}
	if !found {
		return r, plan, errors.New("the agent gave no result")
	}
	return r, plan, nil
}

// verify adds the hidden tests, which the agent never saw, and runs everything.
func verify(root, hidden string) (bool, error) {
	err := filepath.WalkDir(hidden, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() == "go.mod" {
			return err
		}
		rel, err := filepath.Rel(hidden, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(root, rel), b, 0o644)
	})
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "./...")
	cmd.Dir = root
	err = cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return false, nil
	}
	return err == nil, err
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	xs = append([]float64(nil), xs...)
	sort.Float64s(xs)
	if n := len(xs); n%2 == 0 {
		return (xs[n/2-1] + xs[n/2]) / 2
	}
	return xs[len(xs)/2]
}

func agentTable(rep agentReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Task `%s`, model `%s`, median of each case (range in brackets).\n\n", rep.Task, rep.Model)
	b.WriteString("| Case | Solved | Checks passed | New tokens | Reused tokens | Cost at API prices | Steps | Seconds |\n|---|---|---|---|---|---|---|---|\n")
	var names []string
	by := map[string][]agentRun{}
	for _, r := range rep.Runs {
		if _, ok := by[r.Case]; !ok {
			names = append(names, r.Case)
		}
		by[r.Case] = append(by[r.Case], r)
	}
	for _, n := range names {
		solved := 0
		cell := func(format string, f func(agentRun) float64) string {
			var xs []float64
			for _, r := range by[n] {
				if r.Turns > 0 { // a run that never answered has no numbers
					xs = append(xs, f(r))
				}
			}
			if len(xs) == 0 {
				return "n/a"
			}
			s := fmt.Sprintf(format, median(xs))
			if len(xs) > 1 {
				sort.Float64s(xs)
				s += fmt.Sprintf(" ["+format+"–"+format+"]", xs[0], xs[len(xs)-1])
			}
			return s
		}
		for _, r := range by[n] {
			if r.Solved {
				solved++
			}
		}
		checks := "n/a"
		if r := by[n][0]; r.Passed+len(r.Failed) > 0 {
			checks = cell("%.0f", func(r agentRun) float64 { return float64(r.Passed) }) + fmt.Sprintf(" of %d", r.Passed+len(r.Failed))
		}
		fmt.Fprintf(&b, "| %s | %d/%d | %s | %s | %s | %s | %s | %s |\n", n, solved, len(by[n]), checks,
			cell("%.0f", func(r agentRun) float64 { return float64(r.Input + r.CacheWrite + r.Output) }),
			cell("%.0f", func(r agentRun) float64 { return float64(r.CacheRead) }),
			cell("$%.3f", func(r agentRun) float64 { return r.CostUSD }),
			cell("%.0f", func(r agentRun) float64 { return float64(r.Turns) }),
			cell("%.0f", func(r agentRun) float64 { return r.Seconds }))
	}
	fmt.Fprintf(&b, "\n5-hour plan window: %.0f%% used at the start, %.0f%% at the end.\n", rep.PlanBefore*100, rep.PlanAfter*100)
	return b.String()
}
