// Package lint analyses IELTS Academic writing answers and reports
// mechanical errors, register problems and structural gaps.
//
// It is deliberately rule-based rather than model-based: every finding
// points at a named rule a learner can study, and the same input always
// produces the same output. An LLM pass can be layered on top later for
// the judgements regexes cannot make (argument quality, coherence).
package lint

import (
	"regexp"
	"sort"
	"strings"
)

// Task identifies which IELTS Academic writing task an answer belongs to.
// The two tasks are graded against different expectations, so several
// rules only apply to one of them.
type Task string

const (
	Task1 Task = "task1" // describe visual data; 150 words, 20 minutes
	Task2 Task = "task2" // opinion essay; 250 words, 40 minutes
)

// MinWords is the official minimum below which IELTS applies a penalty.
var MinWords = map[Task]int{Task1: 150, Task2: 250}

// TargetWords is the comfortable target: above the minimum with enough
// margin that a miscount in the exam cannot drop you below it.
var TargetWords = map[Task]int{Task1: 170, Task2: 280}

// Severity ranks how much a finding costs in the exam.
type Severity string

const (
	// SevError is a mechanical mistake an examiner marks as an error.
	SevError Severity = "error"
	// SevWarning is a likely mistake, or something correct but penalised
	// (register, over-use, prompt-word reuse).
	SevWarning Severity = "warning"
	// SevHint is a missed opportunity rather than a mistake.
	SevHint Severity = "hint"
)

// Category groups findings by the eight error families that account for
// nearly all Brazilian-Portuguese transfer errors in IELTS writing.
type Category int

const (
	CatUncountable  Category = 1 // plural -s on uncountable nouns
	CatGerund       Category = 2 // bare verb after a preposition
	CatSubject      Category = 3 // clause with no subject
	CatPreposition  Category = 4 // preposition that does not transfer
	CatArticle      Category = 5 // missing or spurious article
	CatWordClass    Category = 6 // noun used where the verb belongs
	CatRelative     Category = 7 // wrong relative connector
	CatTense        Category = 8 // tense disagreement
	CatRegister     Category = 9 // informal or imprecise for academic writing
	CatStructure    Category = 10 // task structure, length, required moves
)

var categoryNames = map[Category]string{
	CatUncountable: "Uncountable nouns",
	CatGerund:      "Gerund after preposition",
	CatSubject:     "Missing subject",
	CatPreposition: "Prepositions",
	CatArticle:     "Articles",
	CatWordClass:   "Noun vs verb",
	CatRelative:    "Relative clauses",
	CatTense:       "Tense agreement",
	CatRegister:    "Academic register",
	CatStructure:   "Task structure",
}

// Name returns the human-readable label for a category.
func (c Category) Name() string {
	if n, ok := categoryNames[c]; ok {
		return n
	}
	return "Other"
}

// Finding is one reported problem, located in the submitted text.
type Finding struct {
	Rule       string   `json:"rule"`
	Category   Category `json:"category"`
	CategoryNm string   `json:"categoryName"`
	Severity   Severity `json:"severity"`
	Match      string   `json:"match,omitempty"`
	Line       int      `json:"line,omitempty"`
	Col        int      `json:"col,omitempty"`
	Message    string   `json:"message"`
	Suggestion string   `json:"suggestion,omitempty"`
}

// Report is the full result of analysing one answer.
type Report struct {
	Task       Task      `json:"task"`
	WordCount  int       `json:"wordCount"`
	MinWords   int       `json:"minWords"`
	TargetWord int       `json:"targetWords"`
	Paragraphs int       `json:"paragraphs"`
	Findings   []Finding `json:"findings"`
	Counts     Counts    `json:"counts"`
	Checklist  []Check   `json:"checklist"`
}

// Counts summarises findings by severity so a UI can show a headline.
type Counts struct {
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
	Hints    int `json:"hints"`
}

// Check is one structural requirement and whether the answer meets it.
// Unlike findings, checks are the same list every time, so progress
// across many essays is comparable.
type Check struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Passed bool   `json:"passed"`
	Detail string `json:"detail,omitempty"`
}

// Rule is a single regex-backed check. Tasks limits the rule to one task
// when non-empty; an empty Tasks means it applies to both.
type Rule struct {
	Name     string
	Category Category
	Severity Severity
	Tasks    []Task
	Pattern  *regexp.Regexp
	Message  string
	// Suggest builds the correction from the regex submatches. It may be
	// nil when a fixed Message is enough.
	Suggest func(m []string) string
}

func (r Rule) appliesTo(t Task) bool {
	if len(r.Tasks) == 0 {
		return true
	}
	for _, rt := range r.Tasks {
		if rt == t {
			return true
		}
	}
	return false
}

var wordRe = regexp.MustCompile(`[A-Za-z][A-Za-z'’-]*`)

// WordCount counts words the way IELTS does: hyphenated compounds and
// contractions count once, bare numerals count as words.
func WordCount(text string) int {
	n := len(wordRe.FindAllString(text, -1))
	n += len(regexp.MustCompile(`(?:^|\s)\d[\d.,%]*(?:\s|$)`).FindAllString(text, -1))
	return n
}

// Analyse runs every applicable rule plus the structural checks.
func Analyse(text string, task Task) Report {
	rep := Report{
		Task:       task,
		WordCount:  WordCount(text),
		MinWords:   MinWords[task],
		TargetWord: TargetWords[task],
		Paragraphs: countParagraphs(text),
		Findings:   []Finding{},
	}

	for _, r := range Rules() {
		if !r.appliesTo(task) {
			continue
		}
		for _, loc := range r.Pattern.FindAllStringSubmatchIndex(text, -1) {
			groups := submatches(text, loc)
			line, col := position(text, loc[0])
			f := Finding{
				Rule:       r.Name,
				Category:   r.Category,
				CategoryNm: r.Category.Name(),
				Severity:   r.Severity,
				Match:      strings.TrimSpace(groups[0]),
				Line:       line,
				Col:        col,
				Message:    r.Message,
			}
			if r.Suggest != nil {
				f.Suggestion = r.Suggest(groups)
			}
			rep.Findings = append(rep.Findings, f)
		}
	}

	rep.Findings = append(rep.Findings, lengthFindings(rep)...)
	rep.Findings = append(rep.Findings, overuseFindings(text)...)

	sort.SliceStable(rep.Findings, func(i, j int) bool {
		a, b := rep.Findings[i], rep.Findings[j]
		if a.Severity != b.Severity {
			return sevRank(a.Severity) < sevRank(b.Severity)
		}
		return a.Line < b.Line
	})

	// Tally before building the checklist: one of the checks reads the
	// error count, so it must see the final figure.
	for _, f := range rep.Findings {
		switch f.Severity {
		case SevError:
			rep.Counts.Errors++
		case SevWarning:
			rep.Counts.Warnings++
		case SevHint:
			rep.Counts.Hints++
		}
	}

	rep.Checklist = checklist(text, task, rep)
	return rep
}

func sevRank(s Severity) int {
	switch s {
	case SevError:
		return 0
	case SevWarning:
		return 1
	default:
		return 2
	}
}

func submatches(text string, loc []int) []string {
	out := make([]string, len(loc)/2)
	for i := range out {
		if loc[2*i] < 0 {
			out[i] = ""
			continue
		}
		out[i] = text[loc[2*i]:loc[2*i+1]]
	}
	return out
}

func position(text string, off int) (line, col int) {
	line = 1 + strings.Count(text[:off], "\n")
	if nl := strings.LastIndexByte(text[:off], '\n'); nl >= 0 {
		return line, off - nl
	}
	return line, off + 1
}

func countParagraphs(text string) int {
	n := 0
	for _, block := range regexp.MustCompile(`\n\s*\n`).Split(text, -1) {
		if strings.TrimSpace(block) != "" {
			n++
		}
	}
	return n
}

func lengthFindings(rep Report) []Finding {
	var out []Finding
	switch {
	case rep.WordCount < rep.MinWords:
		out = append(out, Finding{
			Rule:       "under-minimum",
			Category:   CatStructure,
			CategoryNm: CatStructure.Name(),
			Severity:   SevError,
			Message: "Below the official minimum of " +
				itoa(rep.MinWords) + " words. This is an automatic penalty regardless of quality.",
			Suggestion: "Add " + itoa(rep.MinWords-rep.WordCount) +
				" more words to a body paragraph, never to the conclusion.",
		})
	case rep.WordCount < rep.TargetWord:
		out = append(out, Finding{
			Rule:       "below-target",
			Category:   CatStructure,
			CategoryNm: CatStructure.Name(),
			Severity:   SevHint,
			Message: "Above the minimum but with no safety margin. Aim for " +
				itoa(rep.TargetWord) + " words so a miscount cannot drop you under.",
		})
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// SpeechReport is the analysis of a spoken-answer transcript.
type SpeechReport struct {
	WordCount int       `json:"wordCount"`
	Findings  []Finding `json:"findings"`
}

// AnalyseSpeech runs only the grammar rules that apply to any task —
// the eight transfer-error families — over a transcript. Register,
// length and structure rules are written for essays and would only add
// noise to speech, where contractions are natural and paragraphs do not
// exist.
func AnalyseSpeech(text string) SpeechReport {
	rep := SpeechReport{WordCount: WordCount(text), Findings: []Finding{}}
	for _, r := range Rules() {
		if len(r.Tasks) > 0 || r.Category > CatTense {
			continue
		}
		for _, loc := range r.Pattern.FindAllStringSubmatchIndex(text, -1) {
			groups := submatches(text, loc)
			f := Finding{
				Rule:       r.Name,
				Category:   r.Category,
				CategoryNm: r.Category.Name(),
				Severity:   r.Severity,
				Match:      strings.TrimSpace(groups[0]),
				Message:    r.Message,
			}
			if r.Suggest != nil {
				f.Suggestion = r.Suggest(groups)
			}
			rep.Findings = append(rep.Findings, f)
		}
	}
	sort.SliceStable(rep.Findings, func(i, j int) bool {
		return sevRank(rep.Findings[i].Severity) < sevRank(rep.Findings[j].Severity)
	})
	return rep
}
