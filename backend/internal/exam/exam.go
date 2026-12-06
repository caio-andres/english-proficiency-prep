// Package exam describes the proficiency exams the trainer supports and
// how each one turns raw scores into its own scale.
//
// Only IELTS Academic exists today. Everything exam-specific — module
// list, timings, the raw-score-to-band tables, how the overall score is
// rounded — lives behind an Exam value, so adding IELTS General Training
// or TOEFL is a new entry here plus content, not a change to the API.
package exam

import "math"

// ModuleID names one skill. The four skills are shared across the major
// exams, which is what lets the UI stay generic.
type ModuleID string

const (
	Listening ModuleID = "listening"
	Reading   ModuleID = "reading"
	Writing   ModuleID = "writing"
	Speaking  ModuleID = "speaking"
)

// Part is one section of a module as the candidate meets it on the day.
type Part struct {
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

// Module is one skill paper.
type Module struct {
	ID        ModuleID `json:"id"`
	Name      string   `json:"name"`
	Minutes   int      `json:"minutes"`
	Questions int      `json:"questions,omitempty"`
	Summary   string   `json:"summary"`
	Parts     []Part   `json:"parts"`
}

// Exam is one test product.
type Exam struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Scale    string   `json:"scale"`
	MaxScore float64  `json:"maxScore"`
	Modules  []Module `json:"modules"`

	// bands maps a module to its raw-score conversion table. Not every
	// module has one: Writing and Speaking are marked against descriptors.
	bands map[ModuleID][]bandRow
}

// IELTSAcademicID is the identifier used in URLs and stored rows.
const IELTSAcademicID = "ielts-academic"

type bandRow struct {
	min  int // lowest raw score (out of 40) that earns band
	band float64
}

// IELTS Academic conversion tables, as published in the official
// guidance. They vary slightly by test version, so treat the output as
// an estimate — which is all a practice score is anyway.
var (
	ieltsListening = []bandRow{
		{39, 9}, {37, 8.5}, {35, 8}, {32, 7.5}, {30, 7}, {26, 6.5}, {23, 6},
		{18, 5.5}, {16, 5}, {13, 4.5}, {10, 4}, {8, 3.5}, {6, 3}, {4, 2.5}, {2, 2}, {1, 1},
	}
	ieltsAcademicReading = []bandRow{
		{39, 9}, {37, 8.5}, {35, 8}, {33, 7.5}, {30, 7}, {27, 6.5}, {23, 6},
		{19, 5.5}, {15, 5}, {13, 4.5}, {10, 4}, {8, 3.5}, {6, 3}, {4, 2.5}, {2, 2}, {1, 1},
	}
)

var ieltsAcademic = Exam{
	ID:       IELTSAcademicID,
	Name:     "IELTS Academic",
	Scale:    "Band 0–9",
	MaxScore: 9,
	Modules: []Module{
		{
			ID: Listening, Name: "Listening", Minutes: 30, Questions: 40,
			Summary: "Four recordings, each heard once. Answers are written while listening.",
			Parts: []Part{
				{"Part 1", "A conversation in an everyday social context — usually form or note completion."},
				{"Part 2", "A monologue in an everyday context, such as a talk about local facilities."},
				{"Part 3", "A conversation in an educational context, e.g. students discussing an assignment."},
				{"Part 4", "A monologue on an academic subject — a university lecture."},
			},
		},
		{
			ID: Reading, Name: "Reading", Minutes: 60, Questions: 40,
			Summary: "Three long passages from books, journals and newspapers, rising in difficulty.",
			Parts: []Part{
				{"Passage 1", "Descriptive or factual text — 13 questions."},
				{"Passage 2", "Discursive text, often with labelled paragraphs — 13 questions."},
				{"Passage 3", "The longest and most argumentative text — 14 questions."},
			},
		},
		{
			ID: Writing, Name: "Writing", Minutes: 60,
			Summary: "Two tasks. Task 2 carries twice the weight of Task 1.",
			Parts: []Part{
				{"Task 1", "Describe a graph, table, chart, process or map in at least 150 words (~20 min)."},
				{"Task 2", "An argumentative essay of at least 250 words (~40 min)."},
			},
		},
		{
			ID: Speaking, Name: "Speaking", Minutes: 14,
			Summary: "A face-to-face interview in three parts, recorded and marked on four criteria.",
			Parts: []Part{
				{"Part 1", "Introduction and interview on familiar topics (4–5 min)."},
				{"Part 2", "Long turn: 1 minute to prepare, then speak for up to 2 minutes from a cue card."},
				{"Part 3", "Two-way discussion of abstract ideas linked to Part 2 (4–5 min)."},
			},
		},
	},
	bands: map[ModuleID][]bandRow{
		Listening: ieltsListening,
		Reading:   ieltsAcademicReading,
	},
}

var registry = map[string]Exam{IELTSAcademicID: ieltsAcademic}

// All returns every supported exam.
func All() []Exam { return []Exam{ieltsAcademic} }

// Get looks an exam up by id.
func Get(id string) (Exam, bool) {
	e, ok := registry[id]
	return e, ok
}

// Module returns the module definition, if the exam has it.
func (e Exam) Module(id ModuleID) (Module, bool) {
	for _, m := range e.Modules {
		if m.ID == id {
			return m, true
		}
	}
	return Module{}, false
}

// RawToBand converts a raw score into the exam's scale. Practice tests
// with fewer than 40 questions are scaled to 40 first, so a short drill
// still yields a comparable (if rougher) estimate. ok is false when the
// module is not marked by raw score.
func (e Exam) RawToBand(m ModuleID, raw, max int) (band float64, ok bool) {
	table, ok := e.bands[m]
	if !ok || max <= 0 {
		return 0, false
	}
	scaled := int(math.Round(float64(raw) * 40 / float64(max)))
	for _, r := range table {
		if scaled >= r.min {
			return r.band, true
		}
	}
	return 0, true
}

// Overall combines the module bands the way IELTS does: the mean,
// rounded to the nearest half band, with .25 and .75 rounding up.
func Overall(bands ...float64) float64 {
	if len(bands) == 0 {
		return 0
	}
	var sum float64
	for _, b := range bands {
		sum += b
	}
	return RoundBand(sum / float64(len(bands)))
}

// RoundBand applies the IELTS half-band rounding to any mean.
func RoundBand(x float64) float64 {
	whole := math.Floor(x)
	switch f := x - whole; {
	case f < 0.25:
		return whole
	case f < 0.75:
		return whole + 0.5
	default:
		return whole + 1
	}
}

// CriteriaBand turns the four criterion bands of a Writing task or a
// Speaking test into one band: the mean, rounded down to the half band.
// Examiners give whole bands per criterion and the result is never
// rounded in the candidate's favour, so a 6/6/7/7 is a 6.5 and a
// 6/7/7/7 is still a 6.5.
func CriteriaBand(bands ...float64) float64 {
	if len(bands) == 0 {
		return 0
	}
	var sum float64
	for _, b := range bands {
		sum += b
	}
	return math.Floor(sum/float64(len(bands))*2) / 2
}

// WritingBand combines the two task bands: Task 2 counts twice as much
// as Task 1, and the result is rounded like any overall score.
func WritingBand(task1, task2 float64) float64 {
	return RoundBand((task1 + 2*task2) / 3)
}
