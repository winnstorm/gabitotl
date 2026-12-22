package cli

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/winnstorm/gabitotl/internal/gabitotl"
	"github.com/winnstorm/gabitotl/internal/roadmap"
)

func runRoadmap(env Env, args []string) int {
	edit := func(name, usage string, fn func(*roadmap.Board, roadmapArgs) (string, error)) func(Env, []string) int {
		return func(e Env, a []string) int { return editRoadmap(e, name, usage, a, fn) }
	}
	return subcommands(env, "roadmap", args, map[string]func(Env, []string) int{
		"init":   runRoadmapInit,
		"status": runRoadmapStatus,
		"next":   runRoadmapNext,
		"stage": edit("stage", `"TITLE"`, func(b *roadmap.Board, a roadmapArgs) (string, error) {
			id, err := b.AddStage(a.rest(0))
			return "added " + id, err
		}),
		"add": edit("add", `"TITLE" --check "WHAT PROVES IT" [--stage S1]`, func(b *roadmap.Board, a roadmapArgs) (string, error) {
			id, err := b.AddTask(a.stage, a.rest(0), a.check)
			return "added " + id, err
		}),
		"start": edit("start", "T1", func(b *roadmap.Board, a roadmapArgs) (string, error) {
			return "started " + a.id(), b.Start(a.id())
		}),
		"note": edit("note", `T1 "WHERE IT WAS LEFT"`, func(b *roadmap.Board, a roadmapArgs) (string, error) {
			t, _, err := b.Task(a.id())
			if err != nil {
				return "", err
			}
			if t.Next = roadmap.Line(a.rest(1)); t.Next == "" {
				return "", errors.New("the note is empty")
			}
			return "noted " + t.ID, nil
		}),
		"done": edit("done", `T1 --proof "WHAT YOU RAN OR SAW"`, func(b *roadmap.Board, a roadmapArgs) (string, error) {
			if err := b.Finish(a.id(), a.proof); err != nil {
				return "", err
			}
			_, st, _ := b.Task(a.id())
			msg := "done " + a.id()
			if st.Finished() {
				msg += "\nstage " + st.ID + " has no tasks left: run the stage review of the gabito-proyecto skill before the next one"
			} else if t := b.NextTask(); t != nil {
				msg += "\nnext: " + t.ID + " " + t.Title
			}
			return msg, nil
		}),
		"block": edit("block", `T1 "REASON"`, func(b *roadmap.Board, a roadmapArgs) (string, error) {
			return "blocked " + a.id(), b.Block(a.id(), a.rest(1))
		}),
		"ask": edit("ask", `"QUESTION FOR THE USER"`, func(b *roadmap.Board, a roadmapArgs) (string, error) {
			id, err := b.Ask(a.rest(0))
			return "added " + id, err
		}),
		"idea": edit("idea", `"IMPROVEMENT"`, func(b *roadmap.Board, a roadmapArgs) (string, error) {
			id, err := b.Idea(a.rest(0))
			return "added " + id, err
		}),
		"answer": edit("answer", `Q1|I1 "DECISION"`, func(b *roadmap.Board, a roadmapArgs) (string, error) {
			return "closed " + a.id(), b.Close(a.id(), a.rest(1))
		}),
		"pause": edit("pause", "", func(b *roadmap.Board, _ roadmapArgs) (string, error) {
			b.Paused = true
			return "large-project mode is off (the roadmap is kept)", nil
		}),
		"resume": edit("resume", "", func(b *roadmap.Board, _ roadmapArgs) (string, error) {
			b.Paused = false
			return "large-project mode is on", nil
		}),
	})
}

// roadmapArgs are the parsed arguments of an editing subcommand.
type roadmapArgs struct {
	pos                 []string
	stage, check, proof string
}

func (a roadmapArgs) id() string {
	if len(a.pos) == 0 {
		return ""
	}
	return strings.ToUpper(a.pos[0])
}

func (a roadmapArgs) rest(from int) string {
	if len(a.pos) <= from {
		return ""
	}
	return strings.Join(a.pos[from:], " ")
}

func roadmapFail(env Env, name string, err error) int {
	fmt.Fprintf(env.Stderr, "gabitotl roadmap %s: %v\n", name, err)
	return ExitError
}

func editRoadmap(env Env, name, usage string, args []string, fn func(*roadmap.Board, roadmapArgs) (string, error)) int {
	fs := flag.NewFlagSet("roadmap "+name, flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	root := fs.String("root", "", "project root")
	var a roadmapArgs
	switch name {
	case "add":
		fs.StringVar(&a.stage, "stage", "", "stage id (default: the current one)")
		fs.StringVar(&a.check, "check", "", "what proves the task is done (required)")
	case "done":
		fs.StringVar(&a.proof, "proof", "", "what you ran or saw (required)")
	}
	for rest := args; ; { // flags may come before or after the text
		if err := fs.Parse(rest); err != nil {
			return flagExit(err)
		}
		if fs.NArg() == 0 {
			break
		}
		a.pos, rest = append(a.pos, fs.Arg(0)), fs.Args()[1:]
	}
	if (usage == "") != (len(a.pos) == 0) {
		fmt.Fprintln(env.Stderr, strings.TrimSpace("Usage: gabitotl roadmap "+name+" "+usage)+" [--root DIR]")
		return ExitUsage
	}
	dir, err := resolveRoot(env, *root)
	if err != nil {
		return roadmapFail(env, name, err)
	}
	b, err := roadmap.Load(layoutOf(dir))
	if err != nil {
		return roadmapFail(env, name, err)
	}
	msg, err := fn(b, a)
	if err != nil {
		return roadmapFail(env, name, err)
	}
	if err := roadmap.Save(layoutOf(dir), b); err != nil {
		return roadmapFail(env, name, err)
	}
	fmt.Fprintln(env.Stdout, msg)
	return ExitOK
}

func runRoadmapInit(env Env, args []string) int {
	fs := flag.NewFlagSet("roadmap init", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	root := fs.String("root", "", "project root")
	name := fs.String("name", "", "project name (default: the folder name)")
	if err := fs.Parse(args); err != nil {
		return flagExit(err)
	}
	dir, err := resolveRoot(env, *root)
	if err != nil {
		return roadmapFail(env, "init", err)
	}
	l := layoutOf(dir)
	if _, err := gabitotl.LoadWorkflow(l); err != nil {
		return roadmapFail(env, "init", fmt.Errorf("run `gabitotl init` first: %w", err))
	}
	if _, err := roadmap.Load(l); !errors.Is(err, roadmap.ErrNone) {
		if err == nil {
			err = errors.New("the roadmap already exists")
		}
		return roadmapFail(env, "init", err)
	}
	title := roadmap.Line(*name)
	if title == "" {
		title = filepath.Base(dir)
	}
	if err := roadmap.Save(l, &roadmap.Board{Name: title}); err != nil {
		return roadmapFail(env, "init", err)
	}
	fmt.Fprintf(env.Stdout, "large-project mode is on: %s\nnext: `gabitotl roadmap stage \"TITLE\"`\n", l.Roadmap())
	return ExitOK
}

// openRoadmap parses the shared flags of the read-only subcommands.
func openRoadmap(env Env, name string, args []string, extra func(*flag.FlagSet)) (*roadmap.Board, int) {
	fs := flag.NewFlagSet("roadmap "+name, flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	root := fs.String("root", "", "project root")
	if extra != nil {
		extra(fs)
	}
	if err := fs.Parse(args); err != nil {
		return nil, flagExit(err)
	}
	dir, err := resolveRoot(env, *root)
	if err != nil {
		return nil, roadmapFail(env, name, err)
	}
	b, err := roadmap.Load(layoutOf(dir))
	if err != nil {
		return nil, roadmapFail(env, name, err)
	}
	return b, ExitOK
}

func runRoadmapStatus(env Env, args []string) int {
	var all bool
	b, code := openRoadmap(env, "status", args, func(fs *flag.FlagSet) {
		fs.BoolVar(&all, "all", false, "every stage and task, open questions and ideas")
	})
	if b == nil {
		return code
	}
	if b.Paused {
		fmt.Fprintln(env.Stdout, "Paused (large-project mode is off)")
	}
	fmt.Fprint(env.Stdout, b.Brief())
	ideas := roadmap.Open(b.Ideas)
	if !all {
		if len(ideas) > 0 {
			fmt.Fprintf(env.Stdout, "Open ideas: %d (--all lists them)\n", len(ideas))
		}
		return ExitOK
	}
	for _, s := range b.Stages {
		done, total := s.Count()
		fmt.Fprintf(env.Stdout, "%s %s (%d/%d)\n", s.ID, s.Title, done, total)
		for _, t := range s.Tasks {
			fmt.Fprintf(env.Stdout, "  [%c] %s %s\n", t.Status, t.ID, t.Title)
			if t.Status == roadmap.Blocked {
				fmt.Fprintf(env.Stdout, "      blocked: %s\n", t.Reason)
			}
		}
	}
	for _, i := range ideas {
		fmt.Fprintf(env.Stdout, "idea %s %s\n", i.ID, i.Text)
	}
	return ExitOK
}

func runRoadmapNext(env Env, args []string) int {
	b, code := openRoadmap(env, "next", args, nil)
	if b == nil {
		return code
	}
	t := b.NextTask()
	if t == nil {
		fmt.Fprint(env.Stdout, "no task to pick\n"+b.Brief())
		return ExitOK
	}
	_, st, _ := b.Task(t.ID)
	fmt.Fprintf(env.Stdout, "%s %s [%s]\nstage: %s %s\n", t.ID, t.Title, t.Status, st.ID, st.Title)
	if t.Check != "" {
		fmt.Fprintf(env.Stdout, "check: %s\n", t.Check)
	}
	if t.Next != "" {
		fmt.Fprintf(env.Stdout, "left at: %s\n", t.Next)
	}
	return ExitOK
}
