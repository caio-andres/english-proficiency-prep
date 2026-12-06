// Package content holds the practice material: Listening and Reading
// tests, the Speaking question bank and the Writing Task 1 visuals.
//
// Material is JSON embedded in the binary, laid out as
// data/<exam>/<module>/*.json. Adding a test is dropping a file in the
// right folder; adding an exam is a new folder. The loader validates
// everything at start-up, so a malformed test fails the boot rather than
// a candidate halfway through it.
package content

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand"
	"path"
	"sort"
	"strings"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/exam"
)

//go:embed data
var dataFS embed.FS

// Question types. They are the formats the Academic papers use; most
// completion variants (form, note, table, summary, sentence, short
// answer) share one type because they are marked identically.
const (
	TypeMCQ        = "mcq"        // one letter from per-question options
	TypeTFNG       = "tfng"       // TRUE / FALSE / NOT GIVEN (facts)
	TypeYNNG       = "ynng"       // YES / NO / NOT GIVEN (writer's views)
	TypeMatching   = "matching"   // one letter/numeral from a shared list
	TypeCompletion = "completion" // free text, checked against alternatives
)

// Option is one choice, keyed by the letter or numeral the candidate
// writes on the answer sheet.
type Option struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

// Question is one numbered item. Answer lists every accepted spelling;
// it is stripped before a test is sent to the browser.
type Question struct {
	Number      int      `json:"number"`
	Prompt      string   `json:"prompt"`
	Options     []Option `json:"options,omitempty"`
	Answer      []string `json:"answer,omitempty"`
	Explanation string   `json:"explanation,omitempty"`
}

// Group is a block of questions under one instruction, the way they are
// printed on the paper ("Questions 1–5 … Write NO MORE THAN TWO WORDS").
type Group struct {
	Type         string     `json:"type"`
	Instructions string     `json:"instructions"`
	Title        string     `json:"title,omitempty"`
	Options      []Option   `json:"options,omitempty"`
	Questions    []Question `json:"questions"`
}

// Paragraph is one block of a reading passage. Label is set when the
// questions refer to paragraphs by letter.
type Paragraph struct {
	Label string `json:"label,omitempty"`
	Text  string `json:"text"`
}

// Speaker is a voice in a listening script.
type Speaker struct {
	Name   string `json:"name"`
	Gender string `json:"gender"` // "female" | "male" — picks the synthetic voice
}

// Line is one turn of a listening script. Pause, in seconds, is the
// silence that follows it — used for the "you now have some time to look
// at questions…" gaps the real recording contains.
type Line struct {
	Speaker string `json:"speaker"`
	Text    string `json:"text"`
	Pause   int    `json:"pause,omitempty"`
}

// Section is a reading passage or a listening part.
type Section struct {
	Title      string      `json:"title"`
	Context    string      `json:"context,omitempty"`
	Heading    string      `json:"heading,omitempty"`
	Paragraphs []Paragraph `json:"paragraphs,omitempty"`
	Speakers   []Speaker   `json:"speakers,omitempty"`
	Script     []Line      `json:"script,omitempty"`
	Groups     []Group     `json:"groups"`
}

// Test is a complete Listening or Reading paper.
type Test struct {
	ID       string        `json:"id"`
	Exam     string        `json:"exam"`
	Module   exam.ModuleID `json:"module"`
	Title    string        `json:"title"`
	Minutes  int           `json:"minutes"`
	Sections []Section     `json:"sections"`
}

// Summary is the list view of a test.
type Summary struct {
	ID        string        `json:"id"`
	Exam      string        `json:"exam"`
	Module    exam.ModuleID `json:"module"`
	Title     string        `json:"title"`
	Minutes   int           `json:"minutes"`
	Questions int           `json:"questions"`
	Sections  []string      `json:"sections"`
}

// Bank is every piece of loaded material.
type Bank struct {
	tests    map[string]*Test
	order    []string
	speaking map[string]*SpeakingBank
	visuals  map[string][]Visual
}

// Load reads and validates the embedded material.
func Load() (*Bank, error) { return load(dataFS) }

func load(fsys fs.FS) (*Bank, error) {
	b := &Bank{
		tests:    map[string]*Test{},
		speaking: map[string]*SpeakingBank{},
		visuals:  map[string][]Visual{},
	}

	exams, err := fs.ReadDir(fsys, "data")
	if err != nil {
		return nil, err
	}
	for _, ex := range exams {
		if !ex.IsDir() {
			continue
		}
		examID := ex.Name()
		if _, ok := exam.Get(examID); !ok {
			return nil, fmt.Errorf("content: unknown exam folder %q", examID)
		}
		root := path.Join("data", examID)

		for _, m := range []exam.ModuleID{exam.Listening, exam.Reading} {
			files, _ := fs.Glob(fsys, path.Join(root, string(m), "*.json"))
			sort.Strings(files)
			for _, f := range files {
				var t Test
				if err := readJSON(fsys, f, &t); err != nil {
					return nil, err
				}
				t.Exam, t.Module = examID, m
				if err := t.validate(); err != nil {
					return nil, fmt.Errorf("content: %s: %w", f, err)
				}
				if _, dup := b.tests[t.ID]; dup {
					return nil, fmt.Errorf("content: duplicate test id %q", t.ID)
				}
				b.tests[t.ID] = &t
				b.order = append(b.order, t.ID)
			}
		}

		if f := path.Join(root, "speaking.json"); exists(fsys, f) {
			var sb SpeakingBank
			if err := readJSON(fsys, f, &sb); err != nil {
				return nil, err
			}
			if err := sb.validate(); err != nil {
				return nil, fmt.Errorf("content: %s: %w", f, err)
			}
			b.speaking[examID] = &sb
		}

		if f := path.Join(root, "writing-task1.json"); exists(fsys, f) {
			var vs []Visual
			if err := readJSON(fsys, f, &vs); err != nil {
				return nil, err
			}
			for _, v := range vs {
				if err := v.validate(); err != nil {
					return nil, fmt.Errorf("content: %s: %s: %w", f, v.ID, err)
				}
			}
			b.visuals[examID] = vs
		}
	}
	return b, nil
}

func readJSON(fsys fs.FS, name string, dst any) error {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("content: %s: %w", name, err)
	}
	return nil
}

func exists(fsys fs.FS, name string) bool {
	_, err := fs.Stat(fsys, name)
	return err == nil
}

// Tests lists the tests for one exam module, in file order.
func (b *Bank) Tests(examID string, m exam.ModuleID) []Summary {
	out := []Summary{}
	for _, id := range b.order {
		t := b.tests[id]
		if t.Exam != examID || (m != "" && t.Module != m) {
			continue
		}
		s := Summary{ID: t.ID, Exam: t.Exam, Module: t.Module, Title: t.Title, Minutes: t.Minutes}
		for _, sec := range t.Sections {
			s.Sections = append(s.Sections, sec.Title)
			for _, g := range sec.Groups {
				s.Questions += len(g.Questions)
			}
		}
		out = append(out, s)
	}
	return out
}

// Test returns the full test, answers included. Callers sending it to a
// candidate must use Public.
func (b *Bank) Test(id string) (*Test, bool) {
	t, ok := b.tests[id]
	return t, ok
}

// Public returns a deep copy with answers and explanations removed.
func (t *Test) Public() Test {
	out := *t
	out.Sections = make([]Section, len(t.Sections))
	for i, s := range t.Sections {
		s.Groups = make([]Group, len(t.Sections[i].Groups))
		for j, g := range t.Sections[i].Groups {
			qs := make([]Question, len(g.Questions))
			for k, q := range g.Questions {
				q.Answer, q.Explanation = nil, ""
				qs[k] = q
			}
			g.Questions = qs
			s.Groups[j] = g
		}
		out.Sections[i] = s
	}
	return out
}

// QuestionCount is the number of marked items.
func (t *Test) QuestionCount() int {
	n := 0
	for _, s := range t.Sections {
		for _, g := range s.Groups {
			n += len(g.Questions)
		}
	}
	return n
}

func (t *Test) validate() error {
	if t.ID == "" || t.Title == "" || t.Minutes <= 0 {
		return fmt.Errorf("id, title and minutes are required")
	}
	if len(t.Sections) == 0 {
		return fmt.Errorf("no sections")
	}
	want := 1
	for si, s := range t.Sections {
		if t.Module == exam.Reading && len(s.Paragraphs) == 0 {
			return fmt.Errorf("section %d: reading section without paragraphs", si+1)
		}
		if t.Module == exam.Listening {
			if len(s.Script) == 0 {
				return fmt.Errorf("section %d: listening section without script", si+1)
			}
			names := map[string]bool{}
			for _, sp := range s.Speakers {
				if sp.Gender != "female" && sp.Gender != "male" {
					return fmt.Errorf("section %d: speaker %q gender must be female or male", si+1, sp.Name)
				}
				names[sp.Name] = true
			}
			for _, l := range s.Script {
				if !names[l.Speaker] {
					return fmt.Errorf("section %d: line by undeclared speaker %q", si+1, l.Speaker)
				}
			}
		}
		for gi, g := range s.Groups {
			for _, q := range g.Questions {
				if q.Number != want {
					return fmt.Errorf("section %d group %d: question %d out of sequence (want %d)", si+1, gi+1, q.Number, want)
				}
				want++
				if err := g.validateQuestion(q); err != nil {
					return fmt.Errorf("question %d: %w", q.Number, err)
				}
			}
		}
	}
	return nil
}

func (g Group) validateQuestion(q Question) error {
	if len(q.Answer) == 0 {
		return fmt.Errorf("no answer")
	}
	inKeys := func(opts []Option) error {
		for _, o := range opts {
			if strings.EqualFold(o.Key, q.Answer[0]) {
				return nil
			}
		}
		return fmt.Errorf("answer %q is not one of the options", q.Answer[0])
	}
	switch g.Type {
	case TypeMCQ:
		if len(q.Options) < 2 {
			return fmt.Errorf("mcq needs options")
		}
		return inKeys(q.Options)
	case TypeMatching:
		if len(g.Options) < 2 {
			return fmt.Errorf("matching group needs options")
		}
		return inKeys(g.Options)
	case TypeTFNG:
		return oneOf(q.Answer[0], "TRUE", "FALSE", "NOT GIVEN")
	case TypeYNNG:
		return oneOf(q.Answer[0], "YES", "NO", "NOT GIVEN")
	case TypeCompletion:
		return nil
	}
	return fmt.Errorf("unknown group type %q", g.Type)
}

func oneOf(v string, allowed ...string) error {
	for _, a := range allowed {
		if v == a {
			return nil
		}
	}
	return fmt.Errorf("answer %q must be one of %v", v, allowed)
}

// ── Speaking ───────────────────────────────────────────────────────────

// SpeakingTopic is a Part 1 topic: a handful of short personal questions.
type SpeakingTopic struct {
	Topic     string   `json:"topic"`
	Opening   bool     `json:"opening,omitempty"` // work/study/home — always asked first
	Questions []string `json:"questions"`
}

// CueCard is a Part 2 task with its linked Part 3 discussion.
type CueCard struct {
	ID      string   `json:"id"`
	Task    string   `json:"task"`
	Bullets []string `json:"bullets"`
	Explain string   `json:"explain"`
	Theme   string   `json:"theme"`
	Part3   []string `json:"part3"`
}

// SpeakingBank is the question pool for one exam.
type SpeakingBank struct {
	Part1 []SpeakingTopic `json:"part1"`
	Part2 []CueCard       `json:"part2"`
}

func (sb *SpeakingBank) validate() error {
	openings := 0
	for _, t := range sb.Part1 {
		if len(t.Questions) < 3 {
			return fmt.Errorf("part1 topic %q needs at least 3 questions", t.Topic)
		}
		if t.Opening {
			openings++
		}
	}
	if openings == 0 || len(sb.Part1)-openings < 2 {
		return fmt.Errorf("part1 needs an opening topic and at least two others")
	}
	for _, c := range sb.Part2 {
		if c.ID == "" || len(c.Bullets) < 3 || len(c.Part3) < 4 {
			return fmt.Errorf("cue card %q needs an id, 3+ bullets and 4+ part 3 questions", c.ID)
		}
	}
	return nil
}

// SpeakingMock is one full interview drawn from the bank.
type SpeakingMock struct {
	Part1 []SpeakingTopic `json:"part1"`
	Part2 CueCard         `json:"part2"`
	Part3 []string        `json:"part3"`
}

// Speaking returns the bank for an exam.
func (b *Bank) Speaking(examID string) (*SpeakingBank, bool) {
	sb, ok := b.speaking[examID]
	return sb, ok
}

// Mock draws an interview the shape of the real one: the opening topic,
// two further Part 1 topics, one cue card and its Part 3 questions.
func (sb *SpeakingBank) Mock(r *rand.Rand) SpeakingMock {
	var opening, others []SpeakingTopic
	for _, t := range sb.Part1 {
		if t.Opening {
			opening = append(opening, t)
		} else {
			others = append(others, t)
		}
	}
	r.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })

	card := sb.Part2[r.Intn(len(sb.Part2))]
	return SpeakingMock{
		Part1: []SpeakingTopic{opening[r.Intn(len(opening))], others[0], others[1]},
		Part2: card,
		Part3: card.Part3,
	}
}

// ── Writing Task 1 visuals ─────────────────────────────────────────────

// Series is one line or bar group.
type Series struct {
	Name   string    `json:"name"`
	Values []float64 `json:"values"`
}

// Slice is one segment of a pie.
type Slice struct {
	Name  string  `json:"name"`
	Value float64 `json:"value"`
}

// Pie is one pie chart; Task 1 usually pairs two or three.
type Pie struct {
	Label  string  `json:"label"`
	Slices []Slice `json:"slices"`
}

// Table is a plain data table.
type Table struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
}

// Step is one stage of a process diagram.
type Step struct {
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
}

// Visual is one Task 1 prompt with the data needed to draw it. The data
// is invented, as on the real paper, so nobody can answer from memory.
type Visual struct {
	ID          string   `json:"id"`
	Kind        string   `json:"kind"` // line | bar | pie | table | process
	Title       string   `json:"title"`
	Prompt      string   `json:"prompt"`
	Unit        string   `json:"unit,omitempty"`
	YLabel      string   `json:"yLabel,omitempty"`
	Categories  []string `json:"categories,omitempty"`
	Series      []Series `json:"series,omitempty"`
	Pies        []Pie    `json:"pies,omitempty"`
	Table       *Table   `json:"table,omitempty"`
	Steps       []Step   `json:"steps,omitempty"`
	KeyFeatures []string `json:"keyFeatures"`
}

func (v Visual) validate() error {
	if v.ID == "" || v.Prompt == "" || len(v.KeyFeatures) == 0 {
		return fmt.Errorf("id, prompt and keyFeatures are required")
	}
	switch v.Kind {
	case "line", "bar":
		if len(v.Categories) == 0 || len(v.Series) == 0 {
			return fmt.Errorf("%s needs categories and series", v.Kind)
		}
		for _, s := range v.Series {
			if len(s.Values) != len(v.Categories) {
				return fmt.Errorf("series %q has %d values for %d categories", s.Name, len(s.Values), len(v.Categories))
			}
		}
	case "pie":
		if len(v.Pies) == 0 {
			return fmt.Errorf("pie needs pies")
		}
	case "table":
		if v.Table == nil || len(v.Table.Rows) == 0 {
			return fmt.Errorf("table needs rows")
		}
		for _, r := range v.Table.Rows {
			if len(r) != len(v.Table.Columns) {
				return fmt.Errorf("table row %v does not match %d columns", r, len(v.Table.Columns))
			}
		}
	case "process":
		if len(v.Steps) < 3 {
			return fmt.Errorf("process needs at least 3 steps")
		}
	default:
		return fmt.Errorf("unknown kind %q", v.Kind)
	}
	return nil
}

// Visuals returns the Task 1 bank for an exam.
func (b *Bank) Visuals(examID string) []Visual {
	return b.visuals[examID]
}

// Visual looks one Task 1 visual up by id.
func (b *Bank) Visual(examID, id string) (Visual, bool) {
	for _, v := range b.visuals[examID] {
		if v.ID == id {
			return v, true
		}
	}
	return Visual{}, false
}
