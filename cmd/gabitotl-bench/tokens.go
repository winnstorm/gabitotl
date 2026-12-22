package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/winnstorm/gabitotl/internal/tokens"
)

const (
	nextStep = "Write the coupon test in cart/coupon_test.go"
	logError = "--- FAIL: TestCouponRounding (0.00s)"
)

// tokenResult holds estimated tokens (internal/tokens), not a provider's count.
type tokenResult struct {
	Version string `json:"version"`
	// What every chat pays before the first message.
	Persona int `json:"persona"`
	Skills  int `json:"skill_descriptions"`
	Start   int `json:"session_start"`
	// Session start after a checkpoint, and whether it says what comes next.
	ResumeStart int  `json:"resume_session_start"`
	Resumes     bool `json:"resume_has_next_step"`
	// A 400-test log with one failure, read raw and through `gabitotl run`.
	LogRaw    int  `json:"log_raw"`
	LogDigest int  `json:"log_digest"`
	LogError  bool `json:"log_digest_has_failure"`
}

func (r tokenResult) always() int { return r.Persona + r.Skills + r.Start }

func measureTokens(work string, vs versions) ([]tokenResult, error) {
	var out []tokenResult
	for i, v := range vs {
		m, err := newMachine(filepath.Join(work, fmt.Sprint(i)), v.Bin)
		if err != nil {
			return nil, err
		}
		r, err := measureOne(m)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", v.Name, err)
		}
		r.Version = v.Name
		out = append(out, r)
	}
	return out, nil
}

func measureOne(m *machine) (tokenResult, error) {
	var r tokenResult
	log := testLog()
	if err := os.WriteFile(filepath.Join(m.root, "test-output.txt"), []byte(log), 0o644); err != nil {
		return r, err
	}
	if err := m.git("init", "-q", "-b", "main"); err != nil {
		return r, err
	}
	if err := m.setup(); err != nil {
		return r, err
	}
	persona, err := os.ReadFile(filepath.Join(m.home, ".claude", "CLAUDE.md"))
	if err != nil {
		return r, err
	}
	r.Persona = tokens.Estimate(string(persona))
	files, err := filepath.Glob(filepath.Join(m.home, ".claude", "skills", "*", "SKILL.md"))
	if err != nil || len(files) == 0 {
		return r, fmt.Errorf("no skills were installed (%v)", err)
	}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return r, err
		}
		d, err := description(string(b))
		if err != nil {
			return r, fmt.Errorf("%s: %w", f, err)
		}
		r.Skills += tokens.Estimate(filepath.Base(filepath.Dir(f)) + ": " + d)
	}
	start := func() (string, error) { return m.exec(m.bin, "persona", "mode", "--hook", "--format", "text") }
	s, err := start()
	if err != nil {
		return r, err
	}
	r.Start = tokens.Estimate(s)
	if _, err := m.exec(m.bin, "context", "checkpoint", "--progress", "Cart totals are done and tested", "--next", nextStep); err != nil {
		return r, err
	}
	if s, err = start(); err != nil {
		return r, err
	}
	r.ResumeStart, r.Resumes = tokens.Estimate(s), strings.Contains(s, nextStep)
	d, err := m.exec(m.bin, "run", "--", "cat", "test-output.txt")
	if err != nil {
		return r, err
	}
	r.LogRaw, r.LogDigest, r.LogError = tokens.Estimate(log), tokens.Estimate(d), strings.Contains(d, logError)
	return r, nil
}

// description returns the front matter description, the only part of a skill
// that is in every chat.
func description(skill string) (string, error) {
	for _, l := range strings.Split(skill, "\n") {
		if d, ok := strings.CutPrefix(l, "description:"); ok && len(strings.TrimSpace(d)) > 20 {
			return strings.TrimSpace(d), nil
		}
	}
	return "", fmt.Errorf("no one-line description")
}

// testLog is the output of a verbose test run: long, with one failure in the middle.
func testLog() string {
	var b strings.Builder
	for i := 0; i < 400; i++ {
		if i == 217 {
			b.WriteString("=== RUN   TestCouponRounding\n    coupon_test.go:41: total = 1799, want 1800\n" + logError + "\n")
			continue
		}
		fmt.Fprintf(&b, "=== RUN   TestCatalogItem%03d\n--- PASS: TestCatalogItem%03d (0.0%ds)\n", i, i, i%10)
	}
	b.WriteString("FAIL\nFAIL\tshop/cart\t1.204s\nFAIL\n")
	return b.String()
}

func tokenTable(rs []tokenResult) string {
	var b strings.Builder
	row := func(label string, cell func(tokenResult) string) {
		fmt.Fprintf(&b, "| %s |", label)
		for _, r := range rs {
			fmt.Fprintf(&b, " %s |", cell(r))
		}
		if len(rs) > 1 {
			fmt.Fprintf(&b, " %s |", change(cell(rs[len(rs)-2]), cell(rs[len(rs)-1])))
		}
		b.WriteString("\n")
	}
	b.WriteString("| Estimated tokens (lower is better) |")
	for _, r := range rs {
		fmt.Fprintf(&b, " %s |", r.Version)
	}
	cols := len(rs) + 1
	if len(rs) > 1 {
		b.WriteString(" Change |")
		cols++
	}
	b.WriteString("\n|" + strings.Repeat("---|", cols) + "\n")
	num := func(f func(tokenResult) int) func(tokenResult) string {
		return func(r tokenResult) string { return fmt.Sprint(f(r)) }
	}
	yes := func(f func(tokenResult) bool) func(tokenResult) string {
		return func(r tokenResult) string {
			if f(r) {
				return "yes"
			}
			return "no"
		}
	}
	row("Fixed cost of every chat", num(tokenResult.always))
	row("Opening a chat after a checkpoint", num(func(r tokenResult) int { return r.Persona + r.Skills + r.ResumeStart }))
	row("…and it already says what comes next", yes(func(r tokenResult) bool { return r.Resumes }))
	row("Reading a 400-test log with one failure", num(func(r tokenResult) int { return r.LogDigest }))
	row("…and the failure is still there", yes(func(r tokenResult) bool { return r.LogError }))
	return b.String()
}

// change compares two cells: a signed percentage for numbers.
func change(old, new string) string {
	var a, b float64
	if _, err := fmt.Sscan(old, &a); err != nil {
		if old == new {
			return "same"
		}
		return old + " → " + new
	}
	if _, err := fmt.Sscan(new, &b); err != nil || a == 0 {
		return "n/a"
	}
	if a == b {
		return "same"
	}
	return fmt.Sprintf("%+.1f%%", (b-a)/a*100)
}
