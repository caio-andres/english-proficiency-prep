package content

import (
	"strconv"
	"strings"
	"unicode"
)

// Item is the marking of one question. Section, Type, Prompt and Options
// are filled by Enrich so a saved paper can be reviewed without the
// browser fetching the answer key.
type Item struct {
	Number      int      `json:"number"`
	Given       string   `json:"given"`
	Correct     bool     `json:"correct"`
	Answer      []string `json:"answer"`
	Explanation string   `json:"explanation,omitempty"`
	Section     int      `json:"section"`
	Type        string   `json:"type,omitempty"`
	Prompt      string   `json:"prompt,omitempty"`
	Options     []Option `json:"options,omitempty"`
}

// PartScore is the score on one slice of the paper: a section (Part 1,
// Passage 2) or a question type (TRUE/FALSE/NOT GIVEN).
type PartScore struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Score int    `json:"score"`
	Max   int    `json:"max"`
}

// Grade is the marked paper.
type Grade struct {
	Score    int         `json:"score"`
	Max      int         `json:"max"`
	Items    []Item      `json:"items"`
	Sections []PartScore `json:"sections,omitempty"`
	Types    []PartScore `json:"types,omitempty"`
}

// TypeLabels names each question type the way the paper's instructions do.
var TypeLabels = map[string]string{
	TypeMCQ:        "Multiple choice",
	TypeTFNG:       "True / False / Not Given",
	TypeYNNG:       "Yes / No / Not Given",
	TypeMatching:   "Matching",
	TypeCompletion: "Completion (form, note, summary)",
}

// Mark checks answers (keyed by question number) the way an IELTS
// marker does: case does not matter, surrounding punctuation does not
// matter, and only listed spellings are accepted.
func (t *Test) Mark(answers map[string]string) Grade {
	g := Grade{Items: []Item{}}
	for _, s := range t.Sections {
		for _, grp := range s.Groups {
			for _, q := range grp.Questions {
				given := strings.TrimSpace(answers[strconv.Itoa(q.Number)])
				ok := given != "" && accepts(q.Answer, given)
				if ok {
					g.Score++
				}
				g.Max++
				g.Items = append(g.Items, Item{
					Number: q.Number, Given: given, Correct: ok,
					Answer: q.Answer, Explanation: q.Explanation,
				})
			}
		}
	}
	t.Enrich(&g)
	return g
}

// Enrich adds what a review needs to a marked paper — the question text,
// its options, which section and question type it belongs to — and the
// per-section and per-type scores. It runs on every read as well as on
// marking, so papers saved before the breakdown existed get one too.
func (t *Test) Enrich(g *Grade) {
	type where struct {
		section int
		group   Group
		q       Question
	}
	index := map[int]where{}
	for si, s := range t.Sections {
		for _, grp := range s.Groups {
			for _, q := range grp.Questions {
				index[q.Number] = where{si, grp, q}
			}
		}
	}

	sections := make([]PartScore, len(t.Sections))
	for i, s := range t.Sections {
		sections[i] = PartScore{Key: strconv.Itoa(i + 1), Label: s.Title}
	}
	types := map[string]*PartScore{}
	var typeOrder []string

	for i := range g.Items {
		it := &g.Items[i]
		w, ok := index[it.Number]
		if !ok {
			continue
		}
		it.Section = w.section + 1
		it.Type = w.group.Type
		it.Prompt = w.q.Prompt
		it.Options = w.q.Options
		if len(it.Options) == 0 {
			it.Options = w.group.Options
		}

		sections[w.section].Max++
		ts, seen := types[w.group.Type]
		if !seen {
			label := TypeLabels[w.group.Type]
			if label == "" {
				label = w.group.Type
			}
			ts = &PartScore{Key: w.group.Type, Label: label}
			types[w.group.Type] = ts
			typeOrder = append(typeOrder, w.group.Type)
		}
		ts.Max++
		if it.Correct {
			sections[w.section].Score++
			ts.Score++
		}
	}

	g.Sections = sections
	g.Types = make([]PartScore, 0, len(typeOrder))
	for _, k := range typeOrder {
		g.Types = append(g.Types, *types[k])
	}
}

func accepts(alternatives []string, given string) bool {
	n := normalise(given)
	for _, a := range alternatives {
		if normalise(a) == n {
			return true
		}
	}
	return false
}

// normalise folds case, curly quotes, internal whitespace and the
// punctuation a candidate might add around an answer ("£45." → "£45").
func normalise(s string) string {
	s = strings.ToLower(s)
	s = strings.NewReplacer("’", "'", "‘", "'", "–", "-", "—", "-").Replace(s)
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(`.,;:!?"'()`, r)
	})
}
