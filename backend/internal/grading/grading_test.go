package grading

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/lint"
)

const weakEssay = `Nowadays many people think univercity must be free. I agree with this.

Is important because the students needs study. Many student dont have money for pay. The goverment can pay. Is good for the country.

Also the students can study more. The education is very important for all people in the world.

In conclusion univercity must be free for the students.`

const strongEssay = `Whether university tuition should be funded entirely by the state is a question that divides policymakers. While I accept that free tuition carries a substantial fiscal cost, I firmly believe that its long-term benefits to both individuals and society outweigh this burden.

The most compelling argument for abolishing fees is that it widens access to higher education. Talented students from low-income households, who are often deterred by the prospect of considerable debt, would be able to pursue degrees on the basis of merit rather than wealth. Germany, which abolished tuition fees in 2014, has seen enrolment among disadvantaged groups rise steadily, suggesting that cost is a significant barrier.

Furthermore, a highly educated workforce generates returns that ultimately repay the initial investment. Graduates typically earn higher salaries, and therefore contribute more in taxation over their careers. In addition, research conducted at universities drives innovation, which in turn sustains economic growth. Countries that invest heavily in tertiary education, such as South Korea and Finland, consistently rank among the most innovative economies in the world. Although critics argue that taxpayers who never attend university should not subsidise those who do, this overlooks the fact that everyone benefits from the doctors, engineers and teachers that universities produce.

In conclusion, although free university education requires substantial public spending, it is a sound investment. By removing financial obstacles, governments can ensure that ability, not income, determines who receives a degree.`

func writing(t *testing.T, text string) *Assessment {
	t.Helper()
	a, err := Heuristic{}.Writing(context.Background(), WritingInput{
		Task: lint.Task2, Prompt: "University education should be free for all students. To what extent do you agree or disagree?",
		Answer: text, Report: lint.Analyse(text, lint.Task2),
	})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestHeuristicSeparatesWeakFromStrong(t *testing.T) {
	weak, strong := writing(t, weakEssay), writing(t, strongEssay)
	if weak.Band >= strong.Band {
		t.Fatalf("weak %v should score below strong %v", weak.Band, strong.Band)
	}
	if weak.Band > 5 {
		t.Errorf("weak essay band %v, want ≤ 5", weak.Band)
	}
	if strong.Band < 6.5 {
		t.Errorf("strong essay band %v, want ≥ 6.5", strong.Band)
	}
	for _, a := range []*Assessment{weak, strong} {
		if len(a.Criteria) != 4 || a.Criteria[0].ID != "tr" {
			t.Fatalf("criteria %+v", a.Criteria)
		}
		for _, c := range a.Criteria {
			if c.Band != float64(int(c.Band)) || c.Band < 1 || c.Band > 8 {
				t.Errorf("%s band %v: want a whole band in 1–8", c.ID, c.Band)
			}
		}
		if a.Summary == "" || len(a.Notes) == 0 {
			t.Error("summary and the estimate caveat are required")
		}
	}
	if len(weak.Improvements) == 0 || len(weak.Corrections) == 0 {
		t.Errorf("weak essay should get improvements and corrections: %+v", weak)
	}
}

func TestHeuristicSpeaking(t *testing.T) {
	a, err := Heuristic{}.Speaking(context.Background(), SpeakingInput{
		Answers: []SpeakingAnswer{
			{Part: 1, Question: "Do you work or study?", Seconds: 20, Transcript: "I study engineering at a university in my city, which I chose because it has a strong reputation for research."},
			{Part: 2, Question: "Describe a place you visited.", Seconds: 110, Transcript: strings.Repeat("I visited a small town in the mountains, and although it was cold, the views were absolutely spectacular. ", 8)},
		},
		SelfPronunciation: 6,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Criteria) != 4 || a.Criteria[3].ID != "pronunciation" || a.Criteria[3].Band != 6 {
		t.Fatalf("pronunciation should use the self-rating: %+v", a.Criteria)
	}

	if _, err := (Heuristic{}).Speaking(context.Background(), SpeakingInput{
		Answers: []SpeakingAnswer{{Part: 1, Question: "q", Seconds: 10}},
	}); !errors.Is(err, ErrNothingToMark) {
		t.Errorf("empty transcript: err = %v, want ErrNothingToMark", err)
	}
}

type failing struct{}

func (failing) Info() Info { return Info{Engine: "claude"} }
func (failing) Writing(context.Context, WritingInput) (*Assessment, error) {
	return nil, errors.New("not logged in")
}
func (failing) Speaking(context.Context, SpeakingInput) (*Assessment, error) {
	return nil, errors.New("not logged in")
}

func TestFallbackUsesHeuristicAndSaysSo(t *testing.T) {
	g := Fallback{Primary: failing{}, Secondary: Heuristic{}}
	a, err := g.Writing(context.Background(), WritingInput{
		Task: lint.Task2, Answer: strongEssay, Report: lint.Analyse(strongEssay, lint.Task2),
	})
	if err != nil {
		t.Fatal(err)
	}
	if a.Engine != "heuristic" || !strings.Contains(a.Notes[0], "not logged in") {
		t.Errorf("fallback should mark with the heuristic and explain why: %+v", a)
	}
}

func TestVerdictSchemaIsValidJSON(t *testing.T) {
	var v map[string]any
	if err := json.Unmarshal([]byte(verdictSchema([]string{"tr", "cc", "lr", "gra"})), &v); err != nil {
		t.Fatal(err)
	}
}

func TestCheckVerdictRejectsMissingCriterion(t *testing.T) {
	var v modelVerdict
	_ = json.Unmarshal([]byte(`{"criteria":[{"id":"tr","band":6,"comment":""}]}`), &v)
	if err := checkVerdict(&v, []string{"tr", "cc"}); err == nil {
		t.Error("a verdict without cc should be rejected")
	}
}
