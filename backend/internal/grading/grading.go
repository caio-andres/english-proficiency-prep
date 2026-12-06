// Package grading marks Writing and Speaking against the four official
// criteria and turns them into a band, with feedback.
//
// Two engines sit behind one interface:
//
//   - Claude runs the Claude Code CLI in print mode as an IELTS examiner.
//     It uses the CLI's own login, so with a Claude subscription the
//     marking costs nothing beyond the plan's usage.
//   - Heuristic scores measurable features — length, structure, linking,
//     vocabulary range, the linter's error density. It is instant, free
//     and offline, but it cannot judge ideas, so it is the fallback.
//
// Fallback chains them: the examiner when it answers, the heuristic when
// it does not, with a note saying which one marked the work.
package grading

import (
	"context"
	"fmt"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/content"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/exam"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/lint"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/prompts"
)

// Criterion is the band for one marking criterion.
type Criterion struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Band    float64 `json:"band"`
	Comment string  `json:"comment"`
}

// Correction is one error worth fixing, quoted from the candidate.
type Correction struct {
	Original    string `json:"original"`
	Corrected   string `json:"corrected"`
	Explanation string `json:"explanation"`
}

// Assessment is a marked piece of Writing or Speaking.
type Assessment struct {
	Engine       string       `json:"engine"`
	Model        string       `json:"model,omitempty"`
	Band         float64      `json:"band"`
	Criteria     []Criterion  `json:"criteria"`
	Summary      string       `json:"summary"`
	Strengths    []string     `json:"strengths,omitempty"`
	Improvements []string     `json:"improvements,omitempty"`
	Corrections  []Correction `json:"corrections,omitempty"`
	// Notes are caveats about the marking itself: an estimate, a
	// criterion that could not be observed, a fallback.
	Notes []string `json:"notes,omitempty"`
}

// WritingInput is one Writing answer with what an examiner reads it against.
type WritingInput struct {
	Task   lint.Task
	Prompt string
	Visual *content.Visual // Task 1 from the bank: the data being described
	Essay  *prompts.Essay  // Task 2 from the bank: the question type
	Answer string
	Report lint.Report
}

// SpeakingAnswer is one answered question of an interview.
type SpeakingAnswer struct {
	Part       int    `json:"part"`
	Question   string `json:"question"`
	Transcript string `json:"transcript"`
	Seconds    int    `json:"seconds"`
}

// SpeakingInput is a whole interview. SelfPronunciation is the
// candidate's own rating, used because no transcript carries sound.
type SpeakingInput struct {
	Answers           []SpeakingAnswer
	SelfPronunciation float64
}

// Info names the engine in use, for the UI.
type Info struct {
	Engine string `json:"engine"`
	Model  string `json:"model,omitempty"`
}

// Grader marks Writing and Speaking.
type Grader interface {
	Info() Info
	Writing(ctx context.Context, in WritingInput) (*Assessment, error)
	Speaking(ctx context.Context, in SpeakingInput) (*Assessment, error)
}

// ErrNothingToMark is returned when there is no text to assess, such as
// an interview recorded in a browser without speech recognition.
var ErrNothingToMark = fmt.Errorf("nothing to mark: the answer or transcript is empty")

// Criterion ids and names, matching the frontend's bands.ts.
var (
	writingCriteria = map[lint.Task][]Criterion{
		lint.Task1: {
			{ID: "ta", Name: "Task Achievement"},
			{ID: "cc", Name: "Coherence & Cohesion"},
			{ID: "lr", Name: "Lexical Resource"},
			{ID: "gra", Name: "Grammatical Range & Accuracy"},
		},
		lint.Task2: {
			{ID: "tr", Name: "Task Response"},
			{ID: "cc", Name: "Coherence & Cohesion"},
			{ID: "lr", Name: "Lexical Resource"},
			{ID: "gra", Name: "Grammatical Range & Accuracy"},
		},
	}
	speakingCriteria = []Criterion{
		{ID: "fluency", Name: "Fluency & Coherence"},
		{ID: "lexical", Name: "Lexical Resource"},
		{ID: "grammar", Name: "Grammatical Range & Accuracy"},
		{ID: "pronunciation", Name: "Pronunciation"},
	}
)

// finish computes the overall band from the criteria. The band is never
// taken from a model's own arithmetic.
func finish(a *Assessment) *Assessment {
	bands := make([]float64, len(a.Criteria))
	for i, c := range a.Criteria {
		bands[i] = c.Band
	}
	a.Band = exam.CriteriaBand(bands...)
	return a
}

// pronunciation fills the one criterion no transcript can show: the
// candidate's own rating when given, otherwise the mean of the other
// three, which is what examiners' pronunciation bands track most closely.
func pronunciation(self float64, others ...float64) (Criterion, string) {
	c := Criterion{ID: "pronunciation", Name: "Pronunciation"}
	if self > 0 {
		c.Band = self
		c.Comment = "Your own rating — pronunciation cannot be judged from a transcript."
		return c, "Pronunciation uses your self-rating: it cannot be heard in a transcript."
	}
	var sum float64
	for _, o := range others {
		sum += o
	}
	c.Band = clampBand(sum/float64(len(others)), 1, 9)
	c.Comment = "Estimated from the other three criteria — rate yourself to replace it."
	return c, "Pronunciation is estimated from the other criteria: a transcript carries no sound. Rate it yourself for a truer band."
}

// Fallback tries Primary and, when it fails, Secondary.
type Fallback struct {
	Primary, Secondary Grader
}

func (f Fallback) Info() Info { return f.Primary.Info() }

func (f Fallback) Writing(ctx context.Context, in WritingInput) (*Assessment, error) {
	a, err := f.Primary.Writing(ctx, in)
	if err == nil || err == ErrNothingToMark {
		return a, err
	}
	return f.second(err, func() (*Assessment, error) { return f.Secondary.Writing(ctx, in) })
}

func (f Fallback) Speaking(ctx context.Context, in SpeakingInput) (*Assessment, error) {
	a, err := f.Primary.Speaking(ctx, in)
	if err == nil || err == ErrNothingToMark {
		return a, err
	}
	return f.second(err, func() (*Assessment, error) { return f.Secondary.Speaking(ctx, in) })
}

func (f Fallback) second(first error, run func() (*Assessment, error)) (*Assessment, error) {
	a, err := run()
	if err != nil {
		return nil, fmt.Errorf("%w (fallback also failed: %v)", first, err)
	}
	a.Notes = append([]string{fmt.Sprintf(
		"The %s examiner was unavailable (%v), so this is the offline estimate.",
		f.Primary.Info().Engine, first)}, a.Notes...)
	return a, nil
}
