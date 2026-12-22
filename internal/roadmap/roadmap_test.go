package roadmap

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/winnstorm/gabitotl/internal/gabitotl"
	"github.com/winnstorm/gabitotl/internal/tokens"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func sample(t *testing.T) *Board {
	t.Helper()
	b := &Board{Name: "Shop"}
	for _, s := range []string{"Base", "Launch"} {
		_, err := b.AddStage(s)
		must(t, err)
	}
	for _, x := range []string{"Login", "Cart", "Pay"} {
		_, err := b.AddTask("S1", x, "test "+x)
		must(t, err)
	}
	_, err := b.AddTask("s2", "Deploy", "site answers")
	must(t, err)
	_, err = b.Ask("Which card\nprovider?")
	must(t, err)
	_, err = b.Idea("Faster checkout")
	must(t, err)
	return b
}

func TestSaveLoadRoundTrip(t *testing.T) {
	l := gabitotl.NewLayout(t.TempDir())
	if _, err := Load(l); !errors.Is(err, ErrNone) {
		t.Fatalf("want ErrNone, got %v", err)
	}
	b := sample(t)
	must(t, b.Start("T1"))
	must(t, b.Finish("T1", "go test: ok"))
	must(t, b.Block("T2", "waiting for Q1"))
	must(t, b.Start("T3"))
	b.Doing().Next = "form is ready"
	must(t, b.Close("q1", "the usual one"))
	must(t, Save(l, b))
	got, err := Load(l)
	must(t, err)
	if !reflect.DeepEqual(got, b) {
		t.Fatalf("got  %+v\nwant %+v", got, b)
	}
}

func TestHandEditsAreNeverDropped(t *testing.T) {
	l := gabitotl.NewLayout(t.TempDir())
	must(t, Save(l, sample(t)))
	good, err := os.ReadFile(l.Roadmap())
	must(t, err)
	for _, extra := range []string{"a loose note", "- [ ] T1 repeated", "- [ ] T9 task among the ideas", "- [?] I9 odd mark"} {
		must(t, os.WriteFile(l.Roadmap(), append(append([]byte{}, good...), extra+"\n"...), 0o644))
		if _, err := Load(l); err == nil || !strings.Contains(err.Error(), "line") {
			t.Errorf("%q must be reported with its line, got %v", extra, err)
		}
	}
}

func TestTaskFlow(t *testing.T) {
	b := sample(t)
	if n := b.NextTask(); n == nil || n.ID != "T1" {
		t.Fatalf("next = %+v", n)
	}
	must(t, b.Start("t1"))
	if b.Start("T2") == nil {
		t.Error("two tasks in progress must be refused")
	}
	if b.Finish("T1", "  ") == nil {
		t.Error("a task cannot be closed without a proof")
	}
	must(t, b.Finish("T1", "seen"))
	must(t, b.Block("T2", "no card"))
	must(t, b.Finish("T3", "seen"))
	if n := b.NextTask(); n != nil {
		t.Errorf("a blocked stage must not jump to the next one: %+v", n)
	}
	must(t, b.Finish("T2", "seen"))
	if n := b.NextTask(); n == nil || n.ID != "T4" {
		t.Errorf("next = %+v", n)
	}
	if _, err := b.AddTask("", "x", ""); err == nil {
		t.Error("a task without a check must be refused")
	}
	if _, err := b.AddTask("S9", "x", "y"); err == nil {
		t.Error("an unknown stage must be refused")
	}
}

func TestBriefIsBounded(t *testing.T) {
	b := &Board{Name: strings.Repeat("n", 5000)}
	_, err := b.AddStage(strings.Repeat("s", 5000))
	must(t, err)
	for i := 0; i < 300; i++ {
		id, err := b.AddTask("", strings.Repeat("t", 5000), "c")
		must(t, err)
		if i > 0 {
			must(t, b.Block(id, "r"))
		}
		_, err = b.Ask(strings.Repeat("q", 5000))
		must(t, err)
	}
	must(t, b.Start("T1"))
	b.Doing().Next = strings.Repeat("x", 5000)
	if n := tokens.Estimate(b.Brief()); n > 400 {
		t.Errorf("brief is ~%d tokens", n)
	}
}
