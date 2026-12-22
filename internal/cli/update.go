package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"

	"github.com/winnstorm/gabitotl/internal/desktop"
	"github.com/winnstorm/gabitotl/internal/gabitotl"
	"github.com/winnstorm/gabitotl/internal/procattr"
	"github.com/winnstorm/gabitotl/internal/roadmap"
	"github.com/winnstorm/gabitotl/internal/selfupdate"
	"github.com/winnstorm/gabitotl/internal/version"
)

// Composition-root hooks, replaced by tests: no test reaches the network or
// starts the real binary.
var (
	latestReleaseFn = selfupdate.Latest
	updaterFn       = selfupdate.New
	refreshLaterFn  = refreshLater
)

func runUpdate(env Env, args []string) int {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	yes := fs.Bool("yes", false, "install the new version; without it only say what would be done")
	notices := fs.String("notices", "", "on or off: the daily check and the notice of a new version")
	refresh := fs.Bool("refresh", false, "only look for a new version and remember it (used by the session hook)")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}
	fail := func(err error) int {
		fmt.Fprintf(env.Stderr, "gabitotl update: %v\n", err)
		return ExitError
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fail(err)
	}
	if *notices != "" {
		if *notices != "on" && *notices != "off" {
			fmt.Fprintln(env.Stderr, "Usage: gabitotl update [--yes] [--notices on|off]")
			return ExitUsage
		}
		s := selfupdate.LoadState(home)
		s.Off = *notices == "off"
		if err := selfupdate.SaveState(home, s); err != nil {
			return fail(err)
		}
		fmt.Fprintf(env.Stdout, "update notices: %s\n", *notices)
		return ExitOK
	}
	ctx := context.Background()
	st, err := selfupdate.Refresh(ctx, home, nowFn(), latestReleaseFn)
	if err != nil {
		return fail(err)
	}
	if *refresh {
		return ExitOK
	}
	if !selfupdate.Newer(version.Version, st.Latest) {
		fmt.Fprintf(env.Stdout, "nothing to update: installed %s, latest release %s\n", version.Version, st.Latest)
		return ExitOK
	}
	fmt.Fprintf(env.Stdout, "new version: %s (installed %s)\nwhat changed: %s\n", st.Latest, version.Version, selfupdate.LatestURL)
	u, err := updaterFn()
	if err != nil {
		return fail(err)
	}
	if goruntime.GOOS == "windows" {
		if _, err := os.Stat(filepath.Join(filepath.Dir(u.Exe), desktop.ManagerExe)); err == nil {
			fmt.Fprintln(env.Stdout, "this copy came with the Windows setup: download and run the new setup from that page")
			return ExitOK
		}
	}
	agents, err := managedRuntimes()
	if err != nil {
		return fail(err)
	}
	if !*yes {
		fmt.Fprintf(env.Stdout, "would replace %s and configure again: %v\nrun again with --yes to do it\n", u.Exe, agents)
		return ExitOK
	}
	if err := u.Update(ctx, st.Latest, agents); err != nil {
		return fail(err)
	}
	fmt.Fprintf(env.Stdout, "updated to %s; agents configured: %v. Open a new session to use it\n", st.Latest, agents)
	return ExitOK
}

// managedRuntimes are the agents GabitoTL already configured on this machine.
func managedRuntimes() ([]string, error) {
	renv, err := runtimeEnvFn("")
	if err != nil {
		return nil, err
	}
	st, err := renv.Store().Load()
	if err != nil {
		return nil, err
	}
	var out []string
	for _, a := range registryFn().All() {
		if len(st.ForRuntime(a.Name())) > 0 {
			out = append(out, a.Name())
		}
	}
	return out, nil
}

// refreshLater looks for a new version in a separate process, so a session
// never waits for the network.
func refreshLater() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	cmd := procattr.NoWindow(exec.Command(exe, "update", "--refresh"))
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}

// updateNotice is the one-time line about a newer version, "" most of the time.
func updateNotice() string {
	home, err := os.UserHomeDir()
	if err != nil || !selfupdate.Newer(version.Version, "999999.0.0") { // a development build
		return ""
	}
	if selfupdate.LoadState(home).Due(nowFn()) {
		refreshLaterFn()
	}
	v := selfupdate.Pending(home, version.Version)
	if v == "" {
		return ""
	}
	return fmt.Sprintf("\nGabitoTL %s is available (installed: %s). Tell the user in one short line at the end of your first reply. If they want it, run `gabitotl update --yes`; never on your own.\n", v, version.Version)
}

// A project this size gets the large-project mode offered once.
const (
	largeCommits = 40
	largeFiles   = 100
)

// roadmapOffer suggests the large-project mode once per person in a project
// that is already big and has no board: projects started with an earlier
// version would never hear about it otherwise.
func roadmapOffer(root string) string {
	if root == "" {
		return ""
	}
	l := layoutOf(root)
	if _, err := os.Stat(l.Workflow()); err != nil {
		return ""
	}
	if _, err := os.Stat(l.Roadmap()); err == nil {
		return ""
	}
	user := activeID(root)
	mark, err := l.LocalRoadmapOffer(user)
	if err != nil {
		return ""
	}
	if _, err := os.Stat(mark); err == nil {
		return ""
	}
	count := gitLines(root, "rev-list", "--count", "HEAD")
	if len(count) != 1 {
		return ""
	}
	if n, _ := strconv.Atoi(roadmap.Line(count[0])); n < largeCommits || len(gitLines(root, "ls-files")) < largeFiles {
		return ""
	}
	if _, err := gabitotl.EnsureLocalUserDir(l, user); err != nil {
		return ""
	}
	if gabitotl.WriteFile(mark, []byte("The large-project mode was offered to this person. `gabitotl roadmap init` turns it on.\n")) != nil {
		return ""
	}
	return "\nThis project is large and has no roadmap. When it fits the conversation, offer the large-project mode once, in one sentence; on a yes, load the `gabito-proyecto` skill and adopt the project.\n"
}
