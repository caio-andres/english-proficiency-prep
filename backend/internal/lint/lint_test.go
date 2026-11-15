package lint

import "testing"

// hasRule reports whether the report contains a finding from the named rule.
func hasRule(r Report, name string) bool {
	for _, f := range r.Findings {
		if f.Rule == name {
			return true
		}
	}
	return false
}

func suggestionFor(r Report, name string) string {
	for _, f := range r.Findings {
		if f.Rule == name {
			return f.Suggestion
		}
	}
	return ""
}

// Each case below is a real sentence from Caio's own writing or speech,
// so a regression here is a regression against the errors that matter.
func TestRealErrors(t *testing.T) {
	cases := []struct {
		name string
		text string
		task Task
		rule string
	}{
		{"uncountable homework", "The teacher gave me two homeworks.", Task2, "uncountable-plural"},
		{"uncountable media", "I create videos for social medias.", Task2, "uncountable-plural"},
		{"uncountable data", "The chart gives me datas about the subject.", Task1, "uncountable-plural"},
		{"bare verb after without", "I rewrote it without lose the context.", Task2, "bare-verb-after-preposition"},
		{"gerund coordination", "I am passionate about coding and create videos.", Task2, "gerund-coordination"},
		{"pass in exam", "I am studying to pass in an exam.", Task2, "pass-in-exam"},
		{"missing the Netherlands", "My next step is to go to Netherlands.", Task2, "missing-the-country"},
		{"relative clause", "I still need to find the university that I will study.", Task2, "relative-missing-preposition"},
		{"noun for verb", "I will choice the best option.", Task2, "noun-for-verb"},
		{"missing subject when", "I am nervous when start my writing exam.", Task2, "missing-subject-subordinate"},
		{"missing it subject", "It is a long road. Is important to practise daily.", Task2, "missing-it-subject"},
		{"leave the country", "I want to go out to Brazil next year.", Task2, "leave-country"},
		{"live outside", "I would like to live out Brazil.", Task2, "live-out-country"},
		{"depends of", "It depends of the university.", Task2, "depends-of"},
		{"am agree", "I am agree with this statement.", Task2, "am-agree"},
		{"percent", "Access reached 78 percentage in 2020.", Task1, "percent-vs-percentage"},
		{"task1 causality", "Access grew because smartphones became cheaper.", Task1, "task1-causal-claim"},
		{"task1 opinion", "I believe this is a positive development.", Task1, "task1-opinion"},
		{"contraction", "The figure didn't change much.", Task2, "contraction"},
		{"vague", "A lot of people use the internet every day.", Task2, "vague-quantifier"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rep := Analyse(c.text, c.task)
			if !hasRule(rep, c.rule) {
				t.Errorf("rule %q did not fire on %q\ngot findings: %+v", c.rule, c.text, rep.Findings)
			}
		})
	}
}

func TestSuggestions(t *testing.T) {
	cases := []struct {
		text string
		rule string
		want string
	}{
		{"without lose the context", "bare-verb-after-preposition", "without losing"},
		{"to go to Netherlands", "missing-the-country", "to the Netherlands"},
		{"about coding and create videos", "gerund-coordination", "about coding and creating"},
		{"I will choice it", "noun-for-verb", "will choose"},
		{"two homeworks", "uncountable-plural", "homework (or: pieces of homework / assignments)"},
	}
	for _, c := range cases {
		t.Run(c.rule, func(t *testing.T) {
			got := suggestionFor(Analyse(c.text, Task2), c.rule)
			if got != c.want {
				t.Errorf("suggestion = %q, want %q", got, c.want)
			}
		})
	}
}

// Clean prose must stay clean: a linter that cries wolf gets ignored.
func TestNoFalsePositives(t *testing.T) {
	clean := `The bar chart illustrates the proportion of households with internet
access in four countries over a twenty-year period.

Overall, access rose substantially everywhere. South Korea led the group
throughout, whereas Brazil started from the lowest base.

In 2000, roughly 12 percent of Brazilian homes were connected, compared with
45 percent in South Korea. Both figures climbed steadily thereafter.

By 2020 the gap had narrowed considerably, with Brazil reaching 78 percent
while South Korea approached 96 percent.`

	rep := Analyse(clean, Task1)
	for _, f := range rep.Findings {
		// Length is a property of this excerpt, not a language error.
		if f.Category == CatStructure && (f.Rule == "under-minimum" || f.Rule == "below-target") {
			continue
		}
		if f.Severity == SevError {
			t.Errorf("false positive error on clean text: %s — %s (%q)", f.Rule, f.Message, f.Match)
		}
	}
}

func TestWordCountAndLength(t *testing.T) {
	short := "The chart shows a rise."
	rep := Analyse(short, Task1)
	if rep.WordCount != 5 {
		t.Errorf("WordCount = %d, want 5", rep.WordCount)
	}
	if !hasRule(rep, "under-minimum") {
		t.Error("expected under-minimum to fire on a 5-word Task 1 answer")
	}
}

func TestChecklistTask2(t *testing.T) {
	essay := `Many governments are weighing a shorter working week. While this carries
real costs, I would argue that the advantages clearly outweigh them.

The clearest benefit is productivity. Exhausted workers make more errors, so
the hours a company buys are not the hours it receives. For instance, Microsoft
Japan reported a substantial jump in output during its four-day trial.

Admittedly, continuous-staffing industries would struggle. However, this
tends to apply to a minority of sectors.

In conclusion, the gains justify the shift.`

	rep := Analyse(essay, Task2)
	want := map[string]bool{
		"position":   true,
		"linkers":    true,
		"example":    true,
		"concession": true,
		"hedging":    true,
	}
	for _, c := range rep.Checklist {
		if w, ok := want[c.ID]; ok && c.Passed != w {
			t.Errorf("check %q passed = %v, want %v (%s)", c.ID, c.Passed, w, c.Detail)
		}
	}
}

func TestTaskScoping(t *testing.T) {
	// A causal claim is an error in Task 1 and perfectly fine in Task 2.
	text := "Participation grew because the policy changed."
	if !hasRule(Analyse(text, Task1), "task1-causal-claim") {
		t.Error("task1-causal-claim should fire for Task 1")
	}
	if hasRule(Analyse(text, Task2), "task1-causal-claim") {
		t.Error("task1-causal-claim must not fire for Task 2")
	}
}

func TestGerund(t *testing.T) {
	cases := map[string]string{
		"lose": "losing", "create": "creating", "study": "studying",
		"write": "writing", "practice": "practising", "go": "going",
		"be": "being", "panic": "panicking",
	}
	for in, want := range cases {
		if got := gerund(in); got != want {
			t.Errorf("gerund(%q) = %q, want %q", in, got, want)
		}
	}
}

// Regression: the checklist must see the final error tally, not an
// empty one. This passed silently before the counts were moved ahead of
// the checklist build.
func TestChecklistSeesErrorCount(t *testing.T) {
	rep := Analyse("I have two homeworks and I am agree.", Task2)
	if rep.Counts.Errors == 0 {
		t.Fatal("expected errors on this text")
	}
	for _, c := range rep.Checklist {
		if c.ID == "no-errors" && c.Passed {
			t.Errorf("no-errors check passed despite %d errors", rep.Counts.Errors)
		}
	}
}

// Errors taken from a widely circulated IELTS sample essay. Coaching
// samples are a common source of bad habits, so the linter should flag
// them even though the essay reads fluently.
func TestSampleEssayErrors(t *testing.T) {
	cases := []struct{ name, text, rule string }{
		{"plural subject", "The advantages of this trend is far more than the disadvantages.", "plural-subject-singular-verb"},
		{"outweigh idiom", "The advantages are far more than the disadvantages.", "far-more-than-outweigh"},
		{"double connector", "Although credit cards raise concerns, however they support youngsters.", "double-connector"},
		{"elaborate it", "To elaborate it, most companies persuade young people.", "elaborate-transitive"},
		{"make it clear", "To make it more clear, this method is cashless.", "make-it-clear-phrase"},
		{"memorised filler", "It is quite evident that the usage of plastic money is common.", "memorised-phrase"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if !hasRule(Analyse(c.text, Task2), c.rule) {
				t.Errorf("rule %q did not fire on %q", c.rule, c.text)
			}
		})
	}
}

// "Although X, Y" with no "however" is correct and must not be flagged.
func TestDoubleConnectorNoFalsePositive(t *testing.T) {
	ok := "Although the policy carries costs, the gains justify it. However, timing matters."
	if hasRule(Analyse(ok, Task2), "double-connector") {
		t.Error("double-connector fired on a correct sentence pair")
	}
}

// Singular subjects must not be flagged by the agreement rule.
func TestAgreementNoFalsePositive(t *testing.T) {
	for _, ok := range []string{
		"The reason for this is clear.",
		"A company in this sector has strong incentives.",
		"The benefit of remote work is flexibility.",
	} {
		if hasRule(Analyse(ok, Task2), "plural-subject-singular-verb") {
			t.Errorf("agreement rule fired on correct sentence: %q", ok)
		}
	}
}
