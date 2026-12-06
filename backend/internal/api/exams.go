package api

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/content"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/exam"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/lint"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/store"
)

// examRoutes mounts everything keyed by exam. URLs carry the exam id so
// that adding TOEFL later means new content, not new endpoints.
func (s *Server) examRoutes(r chi.Router) {
	r.Get("/exams", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, exam.All())
	})

	r.Route("/exams/{exam}", func(r chi.Router) {
		r.Use(s.withExam)
		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, examFrom(r))
		})
		r.Get("/overview", s.handleOverview)
		r.Get("/tests", s.handleListTests)
		r.Get("/speaking/mock", s.handleSpeakingMock)
		r.Post("/speaking/results", s.handleSpeakingResult)
		r.Get("/visuals", s.handleVisuals)
		r.Get("/visuals/random", s.handleRandomVisual)
		r.Get("/results", s.handleListResults)
	})

	r.Get("/tests/{id}", s.handleGetTest)
	r.Post("/tests/{id}/submit", s.handleSubmitTest)
	r.Get("/results/{id}", s.handleGetResult)
	r.Post("/results/{id}/assess", s.handleAssessResult)
	r.Post("/analyse-speech", s.handleAnalyseSpeech)
}

type ctxKey struct{}

func (s *Server) withExam(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		e, ok := exam.Get(chi.URLParam(r, "exam"))
		if !ok {
			writeErr(w, http.StatusNotFound, "unknown exam")
			return
		}
		next.ServeHTTP(w, r.WithContext(contextWith(r, e)))
	})
}

// ── Overview ───────────────────────────────────────────────────────────

type overviewResponse struct {
	Exam    exam.Exam             `json:"exam"`
	Modules []store.ModuleSummary `json:"modules"`
	// Overall is only set once every module has a band: an "overall"
	// from three skills would flatter whichever one is missing.
	Overall *float64 `json:"overall,omitempty"`
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	e := examFrom(r)
	mods, err := s.Store.Overview(r.Context(), e.ID)
	if err != nil {
		s.fail(w, "overview", err)
		return
	}
	resp := overviewResponse{Exam: e, Modules: mods}
	var bands []float64
	for _, m := range mods {
		if m.LatestBand != nil {
			bands = append(bands, *m.LatestBand)
		}
	}
	if len(bands) == len(e.Modules) {
		o := exam.Overall(bands...)
		resp.Overall = &o
	}
	writeJSON(w, http.StatusOK, resp)
}

// ── Listening and Reading tests ────────────────────────────────────────

func (s *Server) handleListTests(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK,
		s.Bank.Tests(examFrom(r).ID, exam.ModuleID(r.URL.Query().Get("module"))))
}

func (s *Server) handleGetTest(w http.ResponseWriter, r *http.Request) {
	t, ok := s.Bank.Test(chi.URLParam(r, "id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "test not found")
		return
	}
	writeJSON(w, http.StatusOK, t.Public())
}

type submitTestRequest struct {
	Answers   map[string]string `json:"answers"`
	DurationS int               `json:"durationSeconds"`
}

func (s *Server) handleSubmitTest(w http.ResponseWriter, r *http.Request) {
	t, ok := s.Bank.Test(chi.URLParam(r, "id"))
	if !ok {
		writeErr(w, http.StatusNotFound, "test not found")
		return
	}
	var req submitTestRequest
	if !decode(w, r, &req) {
		return
	}

	grade := t.Mark(req.Answers)
	e, _ := exam.Get(t.Exam)
	band, _ := e.RawToBand(t.Module, grade.Score, grade.Max)

	detail, err := json.Marshal(grade)
	if err != nil {
		s.fail(w, "marshal grade", err)
		return
	}
	res := &store.Result{
		Exam: t.Exam, Module: string(t.Module), RefID: t.ID, Title: t.Title,
		Score: &grade.Score, MaxScore: &grade.Max, Band: &band,
		DurationS: req.DurationS, Detail: detail,
	}
	id, err := s.Store.CreateResult(r.Context(), res)
	if err != nil {
		s.fail(w, "save result", err)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id": id, "band": band, "grade": grade,
	})
}

// ── Speaking ───────────────────────────────────────────────────────────

func (s *Server) handleSpeakingMock(w http.ResponseWriter, r *http.Request) {
	sb, ok := s.Bank.Speaking(examFrom(r).ID)
	if !ok {
		writeErr(w, http.StatusNotFound, "no speaking material for this exam")
		return
	}
	writeJSON(w, http.StatusOK, sb.Mock(rand.New(rand.NewSource(time.Now().UnixNano()))))
}

type speakingAnswer struct {
	Part       int    `json:"part"`
	Question   string `json:"question"`
	Transcript string `json:"transcript"`
	Seconds    int    `json:"seconds"`
}

type speakingCriteria struct {
	Fluency       float64 `json:"fluency"`
	Lexical       float64 `json:"lexical"`
	Grammar       float64 `json:"grammar"`
	Pronunciation float64 `json:"pronunciation"`
}

type speakingResultRequest struct {
	CardID    string           `json:"cardId"`
	Title     string           `json:"title"`
	DurationS int              `json:"durationSeconds"`
	Criteria  speakingCriteria `json:"criteria"`
	Answers   []speakingAnswer `json:"answers"`
	Notes     string           `json:"notes"`
}

func (s *Server) handleSpeakingResult(w http.ResponseWriter, r *http.Request) {
	var req speakingResultRequest
	if !decode(w, r, &req) {
		return
	}
	c := req.Criteria
	rated := 0
	for _, b := range []float64{c.Fluency, c.Lexical, c.Grammar, c.Pronunciation} {
		if b < 0 || b > 9 {
			writeErr(w, http.StatusBadRequest, "each criterion must be between 0 and 9")
			return
		}
		if b > 0 {
			rated++
		}
	}
	// Self-assessment is optional now the examiner marks the interview:
	// the stored band is the candidate's own only when all four are rated.
	// The four criteria carry equal weight; the mean is rounded like the
	// overall score.
	var band *float64
	if rated == 4 {
		b := exam.Overall(c.Fluency, c.Lexical, c.Grammar, c.Pronunciation)
		band = &b
	}

	detail, err := json.Marshal(req)
	if err != nil {
		s.fail(w, "marshal speaking", err)
		return
	}
	e := examFrom(r)
	id, err := s.Store.CreateResult(r.Context(), &store.Result{
		Exam: e.ID, Module: string(exam.Speaking), RefID: req.CardID,
		Title: req.Title, Band: band, DurationS: req.DurationS, Detail: detail,
	})
	if err != nil {
		s.fail(w, "save speaking", err)
		return
	}
	s.queueResult(id)
	writeJSON(w, http.StatusCreated, map[string]any{
		"id": id, "band": band, "assessStatus": store.AssessPending,
	})
}

type analyseSpeechRequest struct {
	Text string `json:"text"`
}

func (s *Server) handleAnalyseSpeech(w http.ResponseWriter, r *http.Request) {
	var req analyseSpeechRequest
	if !decode(w, r, &req) {
		return
	}
	writeJSON(w, http.StatusOK, lint.AnalyseSpeech(req.Text))
}

// ── Writing Task 1 visuals ─────────────────────────────────────────────

func (s *Server) handleVisuals(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Bank.Visuals(examFrom(r).ID))
}

func (s *Server) handleRandomVisual(w http.ResponseWriter, r *http.Request) {
	vs := s.Bank.Visuals(examFrom(r).ID)
	if len(vs) == 0 {
		writeErr(w, http.StatusNotFound, "no task 1 visuals for this exam")
		return
	}
	// Let the client ask for "anything but the one I just did".
	skip := r.URL.Query().Get("not")
	pool := vs
	if skip != "" && len(vs) > 1 {
		pool = nil
		for _, v := range vs {
			if v.ID != skip {
				pool = append(pool, v)
			}
		}
	}
	writeJSON(w, http.StatusOK, pool[rand.Intn(len(pool))])
}

// ── Results ────────────────────────────────────────────────────────────

func (s *Server) handleListResults(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	list, err := s.Store.ListResults(r.Context(), examFrom(r).ID, r.URL.Query().Get("module"), limit)
	if err != nil {
		s.fail(w, "list results", err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetResult(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id must be an integer")
		return
	}
	res, err := s.Store.GetResult(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "result not found")
		return
	}
	if err != nil {
		s.fail(w, "get result", err)
		return
	}
	switch exam.ModuleID(res.Module) {
	case exam.Speaking:
		res.Assessment = s.attachAssessment(r.Context(), store.SubjectResult, res.ID)
	case exam.Listening, exam.Reading:
		res.Detail = s.enrichGrade(res)
	}
	writeJSON(w, http.StatusOK, res)
}

// enrichGrade adds the question text and the section and question-type
// breakdown to a saved paper, so results saved before the breakdown
// existed can be reviewed the same way.
func (s *Server) enrichGrade(res *store.Result) json.RawMessage {
	t, ok := s.Bank.Test(res.RefID)
	if !ok || len(res.Detail) == 0 {
		return res.Detail
	}
	var g content.Grade
	if err := json.Unmarshal(res.Detail, &g); err != nil {
		return res.Detail
	}
	t.Enrich(&g)
	raw, err := json.Marshal(g)
	if err != nil {
		return res.Detail
	}
	return raw
}

func contextWith(r *http.Request, e exam.Exam) context.Context {
	return context.WithValue(r.Context(), ctxKey{}, e)
}

func examFrom(r *http.Request) exam.Exam {
	e, _ := r.Context().Value(ctxKey{}).(exam.Exam)
	return e
}
