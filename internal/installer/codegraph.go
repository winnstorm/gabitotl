package installer

import (
	"context"
	"path/filepath"
	"runtime"

	"github.com/winnstorm/gabitotl/internal/codegraph"
	rt "github.com/winnstorm/gabitotl/internal/runtime"
)

// CodeGraphTools returns the CodeGraph MCP entry the agents should have: when
// force is set (the caller installs CodeGraph in the same run) or when CodeGraph
// is already installed.
func CodeGraphTools(renv rt.Env, force bool) []rt.MemoryMCP {
	goos := renv.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	if !force {
		_, onPath := renv.Look("codegraph")
		local := renv.Var("LOCALAPPDATA")
		managed := goos == "windows" && local != "" && renv.Has(filepath.Join(local, "codegraph", "current", "bin", "codegraph.cmd"))
		if link := filepath.Join(renv.Home, ".local", "bin", "codegraph"); goos != "windows" && !onPath && renv.Home != "" && renv.Has(link) {
			m := codegraph.MCP(goos) // ours, in a directory that is not on PATH
			m.Command = link
			return []rt.MemoryMCP{m}
		}
		if !onPath && !managed {
			return nil
		}
	}
	return []rt.MemoryMCP{codegraph.MCP(goos)}
}

// CodeGraphNeeded reports whether GabitoTL has to install CodeGraph: this
// caller manages it, a pinned release exists here and it is missing or older.
func CodeGraphNeeded(ctx context.Context, env Env) bool {
	if env.CodeGraphSetup == nil || !env.CodeGraphSetup.Supported() {
		return false
	}
	return len(env.CodeGraphSetup.Plan(ctx).Steps) > 0
}

// EnsureCodeGraph installs the pinned CodeGraph when CodeGraphNeeded says so,
// reporting each step id, and rebuilds the plan so the agents get its server
// entry. A dry run never downloads. On failure the original plan comes back
// with the error: the install goes on without an index.
func EnsureCodeGraph(ctx context.Context, env Env, inv Inventory, pl Plan, step func(id string)) (Plan, codegraph.Result, error) {
	if pl.Options.DryRun || !CodeGraphNeeded(ctx, env) {
		return pl, codegraph.Result{Action: codegraph.ActionSkip}, nil
	}
	res, err := env.CodeGraphSetup.Install(ctx, step)
	if err != nil {
		return pl, res, err
	}
	pl2, err := BuildPlan(ctx, env, inv, pl.Options)
	if err != nil {
		return pl, res, err
	}
	return pl2, res, nil
}
