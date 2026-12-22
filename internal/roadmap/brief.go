package roadmap

import (
	"fmt"
	"strings"
)

const (
	briefText  = 140 // runes kept of each text in the brief
	briefItems = 3   // questions listed in the brief
)

func clip(s string) string {
	r := []rune(Line(s))
	if len(r) <= briefText {
		return string(r)
	}
	return string(r[:briefText-1]) + "…"
}

// Brief is the short state of the board: where the project is, what is being
// done, what follows and what waits for the user. It is bounded whatever the
// size of the board, because it is injected at the start of every session.
func (b *Board) Brief() string {
	var o strings.Builder
	fmt.Fprintf(&o, "Project: %s\n", clip(b.Name))
	cur := b.Current()
	switch {
	case len(b.Stages) == 0:
		o.WriteString("Stage: none yet\n")
	case cur == nil:
		fmt.Fprintf(&o, "Stage: all %d stages are finished\n", len(b.Stages))
	default:
		pos := 0
		for i := range b.Stages {
			if &b.Stages[i] == cur {
				pos = i + 1
			}
		}
		done, total := cur.Count()
		fmt.Fprintf(&o, "Stage: %s %s (%d of %d; %d/%d tasks done)\n", cur.ID, clip(cur.Title), pos, len(b.Stages), done, total)
		doing := b.Doing()
		if doing != nil {
			fmt.Fprintf(&o, "In progress: %s %s\n", doing.ID, clip(doing.Title))
			if doing.Next != "" {
				fmt.Fprintf(&o, "Left at: %s\n", clip(doing.Next))
			}
		} else if t := b.NextTask(); t != nil {
			fmt.Fprintf(&o, "Next: %s %s\n", t.ID, clip(t.Title))
		}
		var blocked []string
		for _, t := range cur.Tasks {
			if t.Status == Blocked {
				blocked = append(blocked, t.ID)
			}
		}
		if len(blocked) > 0 {
			if len(blocked) > 10 {
				blocked = append(blocked[:10], "…")
			}
			fmt.Fprintf(&o, "Blocked: %s\n", strings.Join(blocked, ", "))
		}
	}
	if qs := Open(b.Questions); len(qs) > 0 {
		o.WriteString("Waiting for the user:\n")
		for i, q := range qs {
			if i == briefItems {
				fmt.Fprintf(&o, "- and %d more\n", len(qs)-briefItems)
				break
			}
			fmt.Fprintf(&o, "- %s %s\n", q.ID, clip(q.Text))
		}
	}
	return o.String()
}
