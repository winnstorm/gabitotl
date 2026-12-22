package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const minRuns = 3 // fewer runs of a real agent are an anecdote, not a measurement

// runRelease measures the last version against the ones before it: tokens first,
// then every task. Each result is saved as soon as it is ready, so a stopped
// release keeps what it already measured.
func runRelease(work string, vs versions, tasks []string, dir string, o agentOptions) error {
	if len(vs) < 2 {
		return errors.New("release needs the previous and the new --version, oldest first")
	}
	name := vs[len(vs)-1].Name
	t, err := measureTokens(filepath.Join(work, "tokens"), vs)
	if err != nil {
		return err
	}
	if err := saveJSON(filepath.Join(dir, "tokens-"+name+".json"), t); err != nil {
		return err
	}
	for _, task := range tasks {
		o.Task = task
		r, err := runAgent(filepath.Join(work, filepath.Base(task)), vs, o)
		if err != nil {
			return err
		}
		if err := saveJSON(filepath.Join(dir, "agent-"+r.Task+"-"+name+".json"), r); err != nil {
			return err
		}
	}
	return nil
}

func saveJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

func loadJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// verdict compares two sets of runs. Only ranges that do not touch count as a
// change; everything else is within the variation between runs.
func verdict(old, new []float64, higherIsBetter bool) string {
	if len(old) < minRuns || len(new) < minRuns {
		return "too few runs"
	}
	up, down := slices.Min(new) > slices.Max(old), slices.Max(new) < slices.Min(old)
	switch {
	case !up && !down:
		return "no change"
	case up == higherIsBetter:
		return "better"
	}
	return "worse"
}

var metrics = []struct {
	name, format string
	higher       bool
	value        func(agentRun) float64
}{
	{"Checks passed", "%.0f", true, func(r agentRun) float64 { return float64(r.Passed) }},
	{"Corrections by the person", "%.0f", false, func(r agentRun) float64 { return float64(r.Corrections) }},
	{"Lines added", "%.0f", false, func(r agentRun) float64 { return float64(r.Added) }},
	{"New tokens", "%.0f", false, func(r agentRun) float64 { return float64(r.Input + r.CacheWrite + r.Output) }},
	{"Cost at API prices", "$%.3f", false, func(r agentRun) float64 { return r.CostUSD }},
	{"Seconds", "%.0f", false, func(r agentRun) float64 { return r.Seconds }},
}

// report renders every saved result, one section per release and task.
func report(dir string) (string, error) {
	var b strings.Builder
	b.WriteString("# Benchmark history\n\nMedian of each case. \"Better\" or \"worse\" only when no run of one version overlaps the other, with at least 3 runs each.\n")
	files, err := filepath.Glob(filepath.Join(dir, "tokens-*.json"))
	if err != nil {
		return "", err
	}
	for _, f := range files {
		var t []tokenResult
		if err := loadJSON(f, &t); err != nil {
			return "", err
		}
		if len(t) > 0 {
			fmt.Fprintf(&b, "\n## %s: tokens without AI\n\n%s", t[len(t)-1].Version, tokenTable(t))
		}
	}
	if files, err = filepath.Glob(filepath.Join(dir, "agent-*.json")); err != nil {
		return "", err
	}
	for _, f := range files {
		var r agentReport
		if err := loadJSON(f, &r); err != nil {
			return "", err
		}
		b.WriteString(compare(r))
	}
	return b.String(), nil
}

// compare sets the newest version of a report against the one before it.
func compare(rep agentReport) string {
	var names []string
	by := map[string][]agentRun{}
	failed := map[string]int{}
	for _, r := range rep.Runs {
		if !slices.Contains(names, r.Case) {
			names = append(names, r.Case)
		}
		if r.Error != "" { // an interrupted run has no comparable numbers
			failed[r.Case]++
			continue
		}
		by[r.Case] = append(by[r.Case], r)
	}
	if len(names) < 2 {
		return ""
	}
	last, prev := names[len(names)-1], names[len(names)-2]
	var b strings.Builder
	fmt.Fprintf(&b, "\n## %s: task `%s`\n\nModel `%s`, %s, %s.\n\n| | %s | %s vs %s |\n|---|%s\n", last, rep.Task, rep.Model, rep.ClaudeVersion, rep.Date,
		strings.Join(names, " | "), last, prev, strings.Repeat("---|", len(names)+1))
	for _, row := range []struct {
		name string
		is   func(agentRun) bool
	}{
		{"Solved", func(r agentRun) bool { return r.Solved }},
		{"Solved without corrections", func(r agentRun) bool { return r.Solved && r.Corrections == 0 }},
	} {
		fmt.Fprintf(&b, "| %s |", row.name)
		for _, n := range names {
			count := 0
			for _, r := range by[n] {
				if row.is(r) {
					count++
				}
			}
			fmt.Fprintf(&b, " %d/%d |", count, len(by[n])+failed[n])
		}
		b.WriteString(" |\n")
	}
	for _, m := range metrics {
		values := func(n string) (xs []float64) {
			for _, r := range by[n] {
				xs = append(xs, m.value(r))
			}
			return xs
		}
		var all []float64
		for _, n := range names {
			all = append(all, values(n)...)
		}
		if len(all) == 0 || slices.Max(all) == 0 { // the task does not measure it
			continue
		}
		fmt.Fprintf(&b, "| %s |", m.name)
		for _, n := range names {
			if xs := values(n); len(xs) > 0 {
				fmt.Fprintf(&b, " "+m.format+" |", median(xs))
			} else {
				b.WriteString(" n/a |")
			}
		}
		fmt.Fprintf(&b, " %s |\n", verdict(values(prev), values(last), m.higher))
	}
	return b.String()
}
