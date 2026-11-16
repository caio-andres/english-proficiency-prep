package content

import (
	"strconv"
	"strings"
	"unicode"
)

// Item is the marking of one question.
type Item struct {
	Number      int      `json:"number"`
	Given       string   `json:"given"`
	Correct     bool     `json:"correct"`
	Answer      []string `json:"answer"`
	Explanation string   `json:"explanation,omitempty"`
}

// Grade is the marked paper.
type Grade struct {
	Score int    `json:"score"`
	Max   int    `json:"max"`
	Items []Item `json:"items"`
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
	return g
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
