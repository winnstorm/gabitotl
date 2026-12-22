// Command gabitotl-bench measures released gabitotl binaries as black boxes, so
// two releases can be compared. It is a development tool and is never shipped.
// The method and its limits are in bench/README.md.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// version is one binary under test. An empty Bin means "without GabitoTL".
type version struct{ Name, Bin string }

type versions []version

func (v *versions) String() string { return "" }

func (v *versions) Set(s string) error {
	name, bin, ok := strings.Cut(s, "=")
	if !ok || name == "" || bin == "" {
		return errors.New("want NAME=PATH")
	}
	abs, err := filepath.Abs(bin)
	if err != nil {
		return err
	}
	if _, err := os.Stat(abs); err != nil {
		return err
	}
	*v = append(*v, version{name, abs})
	return nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gabitotl-bench:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return errors.New("usage: gabitotl-bench <tokens|agent|release|report> --version NAME=PATH [flags]")
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	var vs versions
	fs.Var(&vs, "version", "NAME=PATH of a gabitotl binary, oldest first (repeatable)")
	out := fs.String("json", "", "also write the raw results to this file")
	o := agentOptions{}
	dir := fs.String("results", "bench/results", "directory of the saved results")
	var tasks []string
	if args[0] == "agent" || args[0] == "release" {
		fs.Func("task", "task directory (see bench/tasks); release accepts several", func(s string) error {
			o.Task, tasks = s, append(tasks, s)
			return nil
		})
		fs.StringVar(&o.Model, "model", "sonnet", "model of the agent")
		fs.StringVar(&o.Keep, "keep", "", "keep transcripts, diffs and check output in this directory")
		fs.IntVar(&o.Runs, "runs", minRuns, "repetitions of every case")
		fs.BoolVar(&o.Baseline, "baseline", false, "also solve the task without GabitoTL (development only)")
		fs.Float64Var(&o.MaxUSD, "max-usd", 1, "spending cap of one run")
	}
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if args[0] == "report" {
		out, err := report(*dir)
		fmt.Print(out)
		return err
	}
	if len(vs) == 0 {
		return errors.New("at least one --version is needed")
	}
	work, err := os.MkdirTemp("", "gabitotl-bench-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	var res any
	var table string
	switch args[0] {
	case "tokens":
		r, err := measureTokens(work, vs)
		if err != nil {
			return err
		}
		res, table = r, tokenTable(r)
	case "agent":
		r, err := runAgent(work, vs, o)
		if err != nil {
			return err
		}
		res, table = r, agentTable(r)
	case "release":
		if err := runRelease(work, vs, tasks, *dir, o); err != nil {
			return err
		}
		out, err := report(*dir)
		fmt.Print(out)
		return err
	default:
		return fmt.Errorf("unknown command %q (want tokens, agent, release or report)", args[0])
	}
	fmt.Print(table)
	if *out == "" {
		return nil
	}
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(*out, append(b, '\n'), 0o644)
}

// machine is a throwaway home and project where one binary is set up.
type machine struct{ bin, home, root string }

func newMachine(dir, bin string) (*machine, error) {
	m := &machine{bin: bin, home: filepath.Join(dir, "home"), root: filepath.Join(dir, "project")}
	for _, d := range []string{m.home, m.root} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	return m, nil
}

func (m *machine) exec(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Dir = m.root
	cmd.Env = []string{"HOME=" + m.home, "PATH=" + filepath.Join(m.home, ".local", "bin") + ":/usr/bin:/bin", "LANG=C.UTF-8"}
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(ee.Stderr)))
		}
		return string(out), fmt.Errorf("%s %s: %w", filepath.Base(name), strings.Join(args, " "), err)
	}
	return string(out), nil
}

// setup configures Claude Code in the fake home and the project, as a person would.
func (m *machine) setup() error {
	for _, args := range [][]string{
		{"init", "--yes", "--mode", "solo", "--vcs", "git", "--provider", "engram", "--user-name", "Bench"},
		{"runtime", "apply", "--runtime", "claude-code"},
	} {
		if _, err := m.exec(m.bin, args...); err != nil {
			return err
		}
	}
	return nil
}

func (m *machine) git(args ...string) error {
	_, err := m.exec("git", append([]string{"-c", "user.name=Bench", "-c", "user.email=bench@example.com", "-c", "core.hooksPath=/dev/null"}, args...)...)
	return err
}
