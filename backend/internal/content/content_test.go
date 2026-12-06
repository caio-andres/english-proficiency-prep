package content

import (
	"math/rand"
	"testing"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/exam"
)

func mustLoad(t *testing.T) *Bank {
	t.Helper()
	b, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	return b
}

// Real IELTS papers have exactly 40 questions; anything else is a typo
// in the content file.
func TestFullTestsHaveFortyQuestions(t *testing.T) {
	b := mustLoad(t)
	for _, m := range []exam.ModuleID{exam.Listening, exam.Reading} {
		list := b.Tests(exam.IELTSAcademicID, m)
		if len(list) == 0 {
			t.Fatalf("no %s tests", m)
		}
		for _, s := range list {
			if s.Questions != 40 {
				t.Errorf("%s has %d questions, want 40", s.ID, s.Questions)
			}
		}
	}
}

func TestPublicStripsAnswers(t *testing.T) {
	b := mustLoad(t)
	for _, s := range b.Tests(exam.IELTSAcademicID, "") {
		full, _ := b.Test(s.ID)
		pub := full.Public()
		for _, sec := range pub.Sections {
			for _, g := range sec.Groups {
				for _, q := range g.Questions {
					if len(q.Answer) > 0 || q.Explanation != "" {
						t.Fatalf("%s q%d leaks its answer", s.ID, q.Number)
					}
				}
			}
		}
		// And the original is untouched.
		if len(full.Sections[0].Groups[0].Questions[0].Answer) == 0 {
			t.Fatalf("%s: Public mutated the bank", s.ID)
		}
	}
}

func TestMark(t *testing.T) {
	b := mustLoad(t)
	tst, ok := b.Test("ielts-ac-listening-01")
	if !ok {
		t.Fatal("listening test missing")
	}
	g := tst.Mark(map[string]string{
		"1":  "THORNBURY",   // case-insensitive
		"3":  "07700914352", // accepted alternative
		"4":  " off peak. ", // whitespace and punctuation
		"5":  "35",          // the distractor
		"11": "B",
		"12": "a",
	})
	if g.Max != 40 {
		t.Fatalf("max = %d", g.Max)
	}
	if g.Score != 4 {
		t.Errorf("score = %d, want 4", g.Score)
	}
	want := map[int]bool{1: true, 3: true, 4: true, 5: false, 11: true, 12: false, 2: false}
	for _, it := range g.Items {
		if w, ok := want[it.Number]; ok && it.Correct != w {
			t.Errorf("q%d correct=%v, want %v (given %q)", it.Number, it.Correct, w, it.Given)
		}
	}
}

func TestSpeakingMockShape(t *testing.T) {
	b := mustLoad(t)
	sb, ok := b.Speaking(exam.IELTSAcademicID)
	if !ok {
		t.Fatal("no speaking bank")
	}
	m := sb.Mock(rand.New(rand.NewSource(1)))
	if len(m.Part1) != 3 || !m.Part1[0].Opening || m.Part1[1].Opening || m.Part1[2].Opening {
		t.Errorf("part 1 should be one opening topic then two others: %+v", m.Part1)
	}
	if m.Part1[1].Topic == m.Part1[2].Topic {
		t.Error("part 1 repeated a topic")
	}
	if len(m.Part3) < 4 {
		t.Error("part 3 too short")
	}
}

func TestVisualsLoaded(t *testing.T) {
	b := mustLoad(t)
	kinds := map[string]bool{}
	for _, v := range b.Visuals(exam.IELTSAcademicID) {
		kinds[v.Kind] = true
	}
	for _, k := range []string{"line", "bar", "pie", "table", "process"} {
		if !kinds[k] {
			t.Errorf("no %s visual in the Task 1 bank", k)
		}
	}
}

func TestEnrichBreakdown(t *testing.T) {
	b := mustLoad(t)
	tst, _ := b.Test("ielts-ac-listening-01")
	g := tst.Mark(map[string]string{"1": "THORNBURY", "11": "B"})

	if len(g.Sections) != len(tst.Sections) {
		t.Fatalf("sections = %d, want %d", len(g.Sections), len(tst.Sections))
	}
	sum, max := 0, 0
	for _, s := range g.Sections {
		sum += s.Score
		max += s.Max
	}
	if sum != g.Score || max != g.Max {
		t.Errorf("section totals %d/%d, paper %d/%d", sum, max, g.Score, g.Max)
	}
	tsum := 0
	for _, ty := range g.Types {
		tsum += ty.Max
		if ty.Label == "" {
			t.Errorf("type %q has no label", ty.Key)
		}
	}
	if tsum != g.Max {
		t.Errorf("type maxima sum to %d, want %d", tsum, g.Max)
	}
	for _, it := range g.Items {
		if it.Section == 0 || it.Prompt == "" || it.Type == "" {
			t.Fatalf("q%d not enriched: %+v", it.Number, it)
		}
	}

	// A paper saved before the breakdown existed gets one on read.
	old := Grade{Score: g.Score, Max: g.Max, Items: make([]Item, len(g.Items))}
	for i, it := range g.Items {
		old.Items[i] = Item{Number: it.Number, Given: it.Given, Correct: it.Correct, Answer: it.Answer}
	}
	tst.Enrich(&old)
	if len(old.Sections) != len(g.Sections) || old.Sections[0] != g.Sections[0] {
		t.Errorf("re-enriched sections %+v, want %+v", old.Sections, g.Sections)
	}
}
