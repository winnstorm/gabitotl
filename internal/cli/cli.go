// Package cli implements a stdlib-only subcommand dispatcher.
package cli

import (
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/winnstorm/gabitotl/internal/version"
)

// Exit codes.
const (
	ExitOK             = 0
	ExitError          = 1
	ExitUsage          = 2
	ExitNotImplemented = 2
)

// Env carries process-level dependencies so commands are testable in-process.
type Env struct {
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
	// Getwd returns the current working directory.
	Getwd func() (string, error)
	// IsTTY reports whether Stdin is an interactive terminal.
	IsTTY bool
	// IsOutTTY reports whether Stdout is an interactive terminal. The full-screen
	// interface needs both; anything else gets the plain flow.
	IsOutTTY bool
}

// DefaultEnv builds an Env bound to the real process streams.
func DefaultEnv() Env {
	return Env{
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Getwd:  os.Getwd,
		IsTTY:  isTerminal(os.Stdin), IsOutTTY: isTerminal(os.Stdout),
	}
}

func isTerminal(f *os.File) bool {
	st, err := f.Stat()
	if err != nil {
		return false
	}
	// /dev/null (CI, `< /dev/null`) is a character device but not a terminal.
	if null, err := os.Stat(os.DevNull); err == nil && os.SameFile(st, null) {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}

// Command is a registered subcommand.
type Command struct {
	Name    string
	Summary string
	Run     func(env Env, args []string) int
}

func commands() map[string]Command {
	list := []Command{
		{"install", "Install GabitoTL: detect, back up, migrate, configure (--dry-run, --yes)", runInstall},
		{"migrate", "Migrate from another harness (migrate gentle-ai)", runMigrate},
		{"doctor", "Check the installation and the project (read-only)", runDoctor},
		{"restore", "Restore configs from a migration snapshot (lists snapshots)", runRestore},
		{"uninstall", "Remove only what GabitoTL installed", runUninstall},
		{"cleanup", "Offer to delete expired legacy snapshots (30 days)", runCleanup},
		{"init", "Create .gabitotl/ in a project", runInit},
		{"memory", "Memory tools (doctor, search, server, serve, token, mcp, migrate)", runMemory},
		{"index", "Code index (status, setup, install): CodeGraph first, code-review-graph second", runIndex},
		{"scan", "Scan the project and print its map", runScan},
		{"vcs", "Git delivery: status, branch, setup (the delivery questions, asked once), login", runVCS},
		{"guard", "Authorship guard: no AI branding (scan, fix, install-hooks, uninstall-hooks, status)", runGuard},
		{"backup", "Local file backups (create, list, restore, prune)", runBackup},
		{"worktree", "Git worktrees for teams (add, list, remove)", runWorktree},
		{"work", "Active work and overlap checks (start, update, status, overlap)", runWork},
		{"roadmap", "Large-project board: stages, tasks, questions, ideas (init, status, next, stage, add, start, note, done, block, ask, idea, answer, pause, resume)", runRoadmap},
		{"who", "Who is active on this project: sessions, worktrees, pushed work (--json)", runWho},
		{"session", "Register agent presence (start, touch, end); advisory", runSession},
		{"runtime", "Runtimes and models (list, detect, plan, apply, verify, remove, set)", runRuntime},
		{"import", "Import knowledge from other harnesses (detect, run)", runImport},
		{"persona", "Show the installed persona (print, mode)", runPersona},
		{"skills", "Optional skills such as gabito-design (list, enable, disable)", runSkills},
		{"context", "Context budget (add, report, check, checkpoint; hook is for the host)", runContext},
		{"stats", "Context use, token savings and always-on cost (stats [--json] [--since 7d])", runStats},
		{"run", "Run a noisy command, print only a digest (run -- <cmd>); full log in .gabitotl/tmp", runRun},
		{"update", "Look for a new GabitoTL and install it (--yes); --notices on|off", runUpdate},
		{"version", "Print the version", runVersion},
	}
	m := make(map[string]Command, len(list)+1)
	for _, c := range list {
		m[c.Name] = c
	}
	m["help"] = Command{Name: "help", Summary: "Show help", Run: runHelp}
	return m
}

// Run dispatches args (without the program name) and returns the exit code.
func Run(args []string, env Env) int {
	if len(args) == 0 {
		return runHome(env)
	}
	switch args[0] {
	case "-h", "--help":
		printHelp(env.Stdout)
		return ExitOK
	case "-v", "--version":
		return runVersion(env, nil)
	}
	cmd, ok := commands()[args[0]]
	if !ok {
		fmt.Fprintf(env.Stderr, "gabitotl: unknown command %q\n\n", args[0])
		printHelp(env.Stderr)
		return ExitUsage
	}
	return cmd.Run(env, args[1:])
}

func runVersion(env Env, _ []string) int {
	fmt.Fprintln(env.Stdout, version.String())
	return ExitOK
}

func runHelp(env Env, _ []string) int {
	printHelp(env.Stdout)
	return ExitOK
}

func printHelp(w io.Writer) {
	cmds := commands()
	names := make([]string, 0, len(cmds))
	for n := range cmds {
		names = append(names, n)
	}
	sort.Strings(names)
	fmt.Fprintln(w, "Usage: gabitotl <command> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	for _, n := range names {
		fmt.Fprintf(w, "  %-10s %s\n", n, cmds[n].Summary)
	}
}
