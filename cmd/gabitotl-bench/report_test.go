package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestVerdictOnlyCallsAChangeWhenRangesDoNotTouch(t *testing.T) {
	for _, c := range []struct {
		old, new []float64
		higher   bool
		want     string
	}{
		{[]float64{10, 11, 12}, []float64{7, 8, 9}, false, "better"},
		{[]float64{10, 11, 12}, []float64{13, 14, 15}, false, "worse"},
		{[]float64{10, 11, 12}, []float64{13, 14, 15}, true, "better"},
		{[]float64{10, 11, 12}, []float64{7, 8, 10}, false, "no change"},
		{[]float64{10}, []float64{1}, false, "too few runs"},
	} {
		if got := verdict(c.old, c.new, c.higher); got != c.want {
			t.Errorf("verdict(%v, %v, %v) = %q, want %q", c.old, c.new, c.higher, got, c.want)
		}
	}
}

func TestReportReadsSavedResultsAndCountsBrokenRunsAsUnsolved(t *testing.T) {
	dir := t.TempDir()
	rep := agentReport{Task: "demo"}
	for i := 0; i < 3; i++ {
		rep.Runs = append(rep.Runs, agentRun{Case: "1.0", Solved: true, CostUSD: 2, Seconds: 9}, agentRun{Case: "1.1", Solved: true, CostUSD: 1, Seconds: 9})
	}
	rep.Runs = append(rep.Runs, agentRun{Case: "1.1", Error: "stopped", CostUSD: 50})
	if err := saveJSON(filepath.Join(dir, "agent-demo-1.1.json"), rep); err != nil {
		t.Fatal(err)
	}
	out, err := report(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"| Solved | 3/3 | 3/4 |", "| Cost at API prices | $2.000 | $1.000 | better |", "| Seconds | 9 | 9 | no change |"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
}
