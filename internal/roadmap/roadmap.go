// Package roadmap is the opt-in board of a large project: stages, tasks,
// questions for the user and improvement ideas in one committed Markdown file,
// .gabitotl/roadmap.md. The CLI is its writer, so the agent spends tokens only
// on the task at hand; people can still read and edit it by hand.
//
// A project without the file is not in large-project mode and pays nothing.
package roadmap

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/winnstorm/gabitotl/internal/gabitotl"
)

// Status of a task, question or idea, written as the checkbox mark.
type Status byte

// The marks. Questions and ideas only use Todo (open) and Done (closed).
const (
	Todo    Status = ' '
	Doing   Status = '>'
	Blocked Status = '!'
	Done    Status = 'x'
)

func (s Status) String() string {
	switch s {
	case Doing:
		return "doing"
	case Blocked:
		return "blocked"
	case Done:
		return "done"
	}
	return "todo"
}

// Task is one unit of work with an observable check.
type Task struct {
	ID     string
	Title  string
	Status Status
	Check  string // what proves it is done
	Next   string // where the work was left
	Reason string // why it is blocked
	Proof  string // what was observed when it was closed
}

// Stage groups tasks. It is finished when every task is done.
type Stage struct {
	ID    string
	Title string
	Tasks []Task
}

// Item is a question for the user or an improvement idea.
type Item struct {
	ID     string
	Text   string
	Closed bool
	Answer string
}

// Board is the whole roadmap.
type Board struct {
	Name      string
	Paused    bool
	Stages    []Stage
	Questions []Item
	Ideas     []Item
}

type front struct {
	Name   string `yaml:"name"`
	Status string `yaml:"status"`
}

const (
	statusActive = "active"
	statusPaused = "paused"
	headTitle    = "# Roadmap"
	headQuestion = "## Questions"
	headIdeas    = "## Ideas"
)

// ErrNone means the project has no roadmap (large-project mode is off).
var ErrNone = errors.New("this project has no roadmap (large-project mode is off); create it with `gabitotl roadmap init`")

// Load reads the board. A line it does not understand is an error, never
// dropped, so rewriting the file cannot lose what a person wrote by hand.
func Load(l gabitotl.Layout) (*Board, error) {
	d, err := gabitotl.ReadDoc(l.Roadmap())
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNone
	}
	if err != nil {
		return nil, err
	}
	var f front
	if err := d.Decode(&f); err != nil {
		return nil, fmt.Errorf("%s: %w", l.Roadmap(), err)
	}
	if f.Status != statusActive && f.Status != statusPaused {
		return nil, fmt.Errorf("%s: status %q is not active or paused", l.Roadmap(), f.Status)
	}
	b := &Board{Name: f.Name, Paused: f.Status == statusPaused}
	if err := b.parse(d.Body); err != nil {
		return nil, fmt.Errorf("%s: %w", l.Roadmap(), err)
	}
	return b, nil
}

// Save writes the board through the secret and branding guards, atomically.
func Save(l gabitotl.Layout, b *Board) error {
	f := front{Name: b.Name, Status: statusActive}
	if b.Paused {
		f.Status = statusPaused
	}
	return gabitotl.WriteDoc(l.Roadmap(), f, b.render())
}

var (
	stageRe = regexp.MustCompile(`^## (S\d+) (.+)$`)
	itemRe  = regexp.MustCompile(`^- \[([ >!x])\] ([TQI]\d+) (.+)$`)
	fieldRe = regexp.MustCompile(`^\s+- (check|next|blocked|proof|answer): (.+)$`)
)

func (b *Board) parse(body string) error {
	section := byte(0) // S, Q, I
	var task *Task
	var item *Item
	seen := map[string]bool{}
	for n, raw := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		line := strings.TrimRight(raw, " \t")
		bad := func(why string) error { return fmt.Errorf("body line %d: %s: %q", n+1, why, line) }
		unique := func(id string) bool { dup := seen[id]; seen[id] = true; return !dup }
		switch {
		case line == "" || line == headTitle:
			continue
		case line == headQuestion:
			section, task, item = 'Q', nil, nil
			continue
		case line == headIdeas:
			section, task, item = 'I', nil, nil
			continue
		}
		if m := stageRe.FindStringSubmatch(line); m != nil {
			if !unique(m[1]) {
				return bad("repeated id")
			}
			b.Stages = append(b.Stages, Stage{ID: m[1], Title: m[2]})
			section, task, item = 'S', nil, nil
			continue
		}
		if m := itemRe.FindStringSubmatch(line); m != nil {
			mark, id := Status(m[1][0]), m[2]
			if !unique(id) {
				return bad("repeated id")
			}
			task, item = nil, nil
			switch {
			case section == 'S' && id[0] == 'T':
				st := &b.Stages[len(b.Stages)-1]
				st.Tasks = append(st.Tasks, Task{ID: id, Title: m[3], Status: mark})
				task = &st.Tasks[len(st.Tasks)-1]
			case section == 'Q' && id[0] == 'Q' && (mark == Todo || mark == Done):
				b.Questions = append(b.Questions, Item{ID: id, Text: m[3], Closed: mark == Done})
				item = &b.Questions[len(b.Questions)-1]
			case section == 'I' && id[0] == 'I' && (mark == Todo || mark == Done):
				b.Ideas = append(b.Ideas, Item{ID: id, Text: m[3], Closed: mark == Done})
				item = &b.Ideas[len(b.Ideas)-1]
			default:
				return bad("entry in the wrong section")
			}
			continue
		}
		if m := fieldRe.FindStringSubmatch(line); m != nil {
			switch {
			case item != nil && m[1] == "answer":
				item.Answer = m[2]
				continue
			case task != nil && m[1] != "answer":
				*task.field(m[1]) = m[2]
				continue
			}
		}
		return bad("not understood")
	}
	return nil
}

func (t *Task) field(name string) *string {
	switch name {
	case "check":
		return &t.Check
	case "next":
		return &t.Next
	case "blocked":
		return &t.Reason
	}
	return &t.Proof
}

func (b *Board) render() string {
	var o strings.Builder
	o.WriteString("\n" + headTitle + "\n")
	field := func(name, v string) {
		if v != "" {
			fmt.Fprintf(&o, "  - %s: %s\n", name, v)
		}
	}
	for _, s := range b.Stages {
		fmt.Fprintf(&o, "\n## %s %s\n\n", s.ID, s.Title)
		for _, t := range s.Tasks {
			fmt.Fprintf(&o, "- [%c] %s %s\n", t.Status, t.ID, t.Title)
			field("check", t.Check)
			field("next", t.Next)
			field("blocked", t.Reason)
			field("proof", t.Proof)
		}
	}
	items := func(head string, list []Item) {
		if len(list) == 0 {
			return
		}
		o.WriteString("\n" + head + "\n\n")
		for _, it := range list {
			mark := Todo
			if it.Closed {
				mark = Done
			}
			fmt.Fprintf(&o, "- [%c] %s %s\n", mark, it.ID, it.Text)
			field("answer", it.Answer)
		}
	}
	items(headQuestion, b.Questions)
	items(headIdeas, b.Ideas)
	return o.String()
}

// Line folds text to one trimmed line, the only shape the file stores.
func Line(s string) string { return strings.Join(strings.Fields(s), " ") }

func nextID(prefix string, ids []string) string {
	top := 0
	for _, id := range ids {
		if n, err := strconv.Atoi(id[1:]); err == nil && n > top {
			top = n
		}
	}
	return prefix + strconv.Itoa(top+1)
}

func text(s, what string) (string, error) {
	if s = Line(s); s == "" {
		return "", fmt.Errorf("%s is empty", what)
	}
	return s, nil
}

// AddStage appends a stage and returns its id.
func (b *Board) AddStage(title string) (string, error) {
	title, err := text(title, "the stage title")
	if err != nil {
		return "", err
	}
	var ids []string
	for _, s := range b.Stages {
		ids = append(ids, s.ID)
	}
	id := nextID("S", ids)
	b.Stages = append(b.Stages, Stage{ID: id, Title: title})
	return id, nil
}

// AddTask appends a task to a stage (the current one, else the last, when
// stage is empty). The check is required: a task nobody can verify is a wish.
func (b *Board) AddTask(stage, title, check string) (string, error) {
	title, err := text(title, "the task title")
	if err != nil {
		return "", err
	}
	if check, err = text(check, "the check (what proves the task is done)"); err != nil {
		return "", err
	}
	if len(b.Stages) == 0 {
		return "", errors.New("add a stage first")
	}
	target := b.Current()
	if target == nil {
		target = &b.Stages[len(b.Stages)-1]
	}
	if stage != "" {
		target = nil
		for i := range b.Stages {
			if strings.EqualFold(b.Stages[i].ID, stage) {
				target = &b.Stages[i]
			}
		}
		if target == nil {
			return "", fmt.Errorf("no stage %s", stage)
		}
	}
	var ids []string
	for _, s := range b.Stages {
		for _, t := range s.Tasks {
			ids = append(ids, t.ID)
		}
	}
	id := nextID("T", ids)
	target.Tasks = append(target.Tasks, Task{ID: id, Title: title, Status: Todo, Check: check})
	return id, nil
}

func addItem(list *[]Item, prefix, s, what string) (string, error) {
	s, err := text(s, what)
	if err != nil {
		return "", err
	}
	var ids []string
	for _, it := range *list {
		ids = append(ids, it.ID)
	}
	id := nextID(prefix, ids)
	*list = append(*list, Item{ID: id, Text: s})
	return id, nil
}

// Ask records a question for the user.
func (b *Board) Ask(q string) (string, error) {
	return addItem(&b.Questions, "Q", q, "the question")
}

// Idea records an improvement idea.
func (b *Board) Idea(s string) (string, error) { return addItem(&b.Ideas, "I", s, "the idea") }

// Close answers a question or settles an idea.
func (b *Board) Close(id, answer string) error {
	answer, err := text(answer, "the answer")
	if err != nil {
		return err
	}
	for _, list := range [][]Item{b.Questions, b.Ideas} {
		for i := range list {
			if strings.EqualFold(list[i].ID, id) {
				list[i].Closed, list[i].Answer = true, answer
				return nil
			}
		}
	}
	return fmt.Errorf("no question or idea %s", id)
}

// Task finds a task and its stage.
func (b *Board) Task(id string) (*Task, *Stage, error) {
	for i := range b.Stages {
		for j := range b.Stages[i].Tasks {
			if strings.EqualFold(b.Stages[i].Tasks[j].ID, id) {
				return &b.Stages[i].Tasks[j], &b.Stages[i], nil
			}
		}
	}
	return nil, nil, fmt.Errorf("no task %s", id)
}

// Start marks a task as the one being worked on. Only one task is in progress
// at a time, so "where were we" always has a single answer.
func (b *Board) Start(id string) error {
	t, _, err := b.Task(id)
	if err != nil {
		return err
	}
	if cur := b.Doing(); cur != nil && cur != t {
		return fmt.Errorf("%s is in progress; finish it (`done`) or block it (`block`) first", cur.ID)
	}
	t.Status, t.Reason, t.Proof = Doing, "", ""
	return nil
}

// Finish closes a task. The proof is required: what was run or seen.
func (b *Board) Finish(id, proof string) error {
	proof, err := text(proof, "the proof (what you ran or saw)")
	if err != nil {
		return err
	}
	t, _, err := b.Task(id)
	if err != nil {
		return err
	}
	t.Status, t.Proof, t.Next, t.Reason = Done, proof, "", ""
	return nil
}

// Block parks a task with its reason.
func (b *Board) Block(id, reason string) error {
	reason, err := text(reason, "the reason")
	if err != nil {
		return err
	}
	t, _, err := b.Task(id)
	if err != nil {
		return err
	}
	t.Status, t.Reason, t.Proof = Blocked, reason, ""
	return nil
}

// Doing is the task in progress, or nil.
func (b *Board) Doing() *Task {
	for i := range b.Stages {
		for j := range b.Stages[i].Tasks {
			if b.Stages[i].Tasks[j].Status == Doing {
				return &b.Stages[i].Tasks[j]
			}
		}
	}
	return nil
}

// Finished reports whether the stage has tasks and all are done.
func (s Stage) Finished() bool { d, n := s.Count(); return n > 0 && d == n }

// Count returns the done and total tasks.
func (s Stage) Count() (done, total int) {
	for _, t := range s.Tasks {
		if t.Status == Done {
			done++
		}
	}
	return done, len(s.Tasks)
}

// Current is the first stage that is not finished, or nil.
func (b *Board) Current() *Stage {
	for i := range b.Stages {
		if !b.Stages[i].Finished() {
			return &b.Stages[i]
		}
	}
	return nil
}

// NextTask is the task in progress, else the first pending one of the current
// stage; nil when that stage has none left to pick (empty or all blocked).
func (b *Board) NextTask() *Task {
	if t := b.Doing(); t != nil {
		return t
	}
	s := b.Current()
	if s == nil {
		return nil
	}
	for i := range s.Tasks {
		if s.Tasks[i].Status == Todo {
			return &s.Tasks[i]
		}
	}
	return nil
}

// Open returns the items that are not closed.
func Open(list []Item) []Item {
	var out []Item
	for _, it := range list {
		if !it.Closed {
			out = append(out, it)
		}
	}
	return out
}
