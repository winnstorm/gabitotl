package memory

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/winnstorm/gabitotl/internal/persona"
	"github.com/winnstorm/gabitotl/internal/tokens"
)

// Bundle limits, in estimated tokens (estimateTokens).
const (
	DefaultBundleTokens   = 1500
	DefaultPerEntryTokens = 250
	charsPerToken         = 3.6
)

func estimateTokens(s string) int { return tokens.Estimate(s) }

// cutMark tells the reader that the note goes on. A cut at the end of a sentence looks whole.
const cutMark = " [cut: memory_search has the rest]"

// BundleItem is one packed entry: a header line and a capped body.
type BundleItem struct {
	ID     ID        `json:"id,omitempty"`
	Type   EntryType `json:"type"`
	Title  string    `json:"title"`
	Body   string    `json:"body"`
	Tokens int       `json:"tokens"`
	Cut    bool      `json:"cut,omitempty"` // the note goes on; memory_search returns it whole
}

// Bundle is the capped result handed to the agent.
type Bundle struct {
	Items   []BundleItem `json:"entries"`
	Tokens  int          `json:"tokens"`
	Omitted int          `json:"omitted"`
}

// Header renders the single header line of an item.
func (i BundleItem) Header() string {
	h := fmt.Sprintf("%s · %s", i.Type, i.Title)
	if i.ID != "" {
		h += " · #" + string(i.ID)
	}
	return h
}

func (i BundleItem) text() string {
	if i.Body == "" {
		return i.Header()
	}
	if i.Cut {
		return i.Header() + "\n" + i.Body + cutMark
	}
	return i.Header() + "\n" + i.Body
}

// Summary is the final line of a rendered bundle.
func (b Bundle) Summary() string {
	return fmt.Sprintf("memory: %d entries, ~%d tokens (%d omitted)", len(b.Items), b.Tokens, b.Omitted)
}

// Render returns the compact text form: per entry a header and a body, then the summary.
func (b Bundle) Render() string {
	var sb strings.Builder
	for _, it := range b.Items {
		sb.WriteString(it.text())
		sb.WriteString("\n")
	}
	sb.WriteString(b.Summary())
	return sb.String()
}

// PackBundle packs entries, in the given (relevance) order, under a per-entry and a
// total token cap. Bodies are cut at a sentence or word boundary. Entries that do not
// fit in the remaining total are counted as omitted, and the first one that does not
// fit ends the packing so lower-ranked entries never jump the queue. Without an
// explicit per-entry cap the default applies, and what is left of the total goes to
// the cut entries, most relevant first.
func PackBundle(entries []Entry, maxTokens, perEntryTokens int) Bundle {
	if maxTokens <= 0 {
		maxTokens = DefaultBundleTokens
	}
	share := perEntryTokens <= 0
	if share {
		perEntryTokens = DefaultPerEntryTokens
	}
	var b Bundle
	for n, e := range entries {
		it := packItem(e, perEntryTokens)
		if b.Tokens+it.Tokens > maxTokens {
			b.Omitted = len(entries) - n
			break
		}
		b.Items = append(b.Items, it)
		b.Tokens += it.Tokens
	}
	if share && b.Omitted == 0 {
		for n, it := range b.Items {
			if !it.Cut {
				continue
			}
			more := packItem(entries[n], it.Tokens+maxTokens-b.Tokens)
			if d := more.Tokens - it.Tokens; d > 0 && b.Tokens+d <= maxTokens {
				b.Items[n] = more
				b.Tokens += d
			}
		}
	}
	return b
}

// packItem renders one entry in at most about limit tokens.
func packItem(e Entry, limit int) BundleItem {
	it := BundleItem{ID: e.ID, Type: e.Type, Title: strings.Join(strings.Fields(e.Title), " ")}
	whole := strings.Join(strings.Fields(e.Content), " ")
	room := int(float64(limit-estimateTokens(it.Header())-1) * charsPerToken)
	switch {
	case utf8.RuneCountInString(whole) <= room:
		it.Body = whole
	case room > len(cutMark):
		it.Body, it.Cut = persona.Truncate(whole, room-len(cutMark)), true
	}
	it.Tokens = estimateTokens(it.text())
	return it
}
