package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const taskDir = "../../bench/tasks/fix-bug"

func TestHiddenTestsRejectTheStartAndAcceptTheFix(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("needs go")
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(taskDir, "repo"))); err != nil {
		t.Fatal(err)
	}
	if ok, err := verify(root, filepath.Join(taskDir, "hidden")); ok || err != nil {
		t.Fatalf("the unsolved task passed: %v %v", ok, err)
	}
	p := filepath.Join(root, "cart", "cart.go")
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	i := strings.Index(string(b), "// Total is")
	fixed := string(b[:i]) + "// Total is what the customer pays.\nfunc (c *Cart) Total() int {\n\ts := c.Subtotal()\n\treturn s - (s*c.coupon.Percent+50)/100\n}\n"
	if err := os.WriteFile(p, []byte(fixed), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, err := verify(root, filepath.Join(taskDir, "hidden")); !ok || err != nil {
		t.Fatalf("the right fix was refused: %v %v", ok, err)
	}
}

func TestParseStream(t *testing.T) {
	r, plan, err := parseStream([]byte(`{"type":"rate_limit_event","rate_limit_info":{"unifiedWindows":{"five_hour":{"utilization":0.13}}}}
{"type":"result","subtype":"success","num_turns":4,"total_cost_usd":0.5,"modelUsage":{"a":{"inputTokens":1,"outputTokens":2,"cacheReadInputTokens":3,"cacheCreationInputTokens":4},"b":{"inputTokens":10}}}
`))
	if err != nil || r.Input != 11 || r.Output != 2 || r.CacheRead != 3 || r.CacheWrite != 4 || r.Turns != 4 || len(plan) != 1 || r.Error != "" {
		t.Errorf("%+v %v %v", r, plan, err)
	}
	if _, _, err := parseStream([]byte("nothing\n")); err == nil {
		t.Error("a run without a result was accepted")
	}
}

func TestChange(t *testing.T) {
	for _, c := range [][3]string{{"100", "90", "-10.0%"}, {"100", "110", "+10.0%"}, {"5", "5", "same"}, {"0", "5", "n/a"}, {"no", "yes", "no → yes"}, {"yes", "yes", "same"}} {
		if got := change(c[0], c[1]); got != c[2] {
			t.Errorf("%s to %s: %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
