// Package api exposes the HTTP surface.
package api

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/content"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/exam"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/grading"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/lint"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/prompts"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/store"
)

// Server wires the handlers to their dependencies.
type Server struct {
	Store  store.Store
	Bank   *content.Bank
	Grader grading.Grader
	Log    *slog.Logger
}

// Routes returns the router for the whole API.
func (s *Server) Routes(allowedOrigin string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(cors(allowedOrigin))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api", func(r chi.Router) {
		// Analyse without saving — what the live editor calls while typing.
		r.Post("/analyse", s.handleAnalyse)

		r.Route("/attempts", func(r chi.Router) {
			r.Post("/", s.handleCreateAttempt)
			r.Get("/", s.handleListAttempts)
			r.Get("/{id}", s.handleGetAttempt)
			r.Patch("/{id}/bands", s.handleSetBands)
			r.Post("/{id}/assess", s.handleAssessAttempt)
		})

		r.Get("/grader", s.handleGrader)

		r.Get("/stats", s.handleStats)

		r.Route("/prompts", func(r chi.Router) {
			r.Get("/essays", s.handleEssays)
			r.Get("/essays/random", s.handleRandomEssay)
			r.Get("/charts", s.handleCharts)
			r.Get("/charts/random", s.handleRandomChart)
		})

		r.Get("/rules", s.handleRules)

		s.examRoutes(r)
	})

	return r
}

func cors(origin string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if origin != "" {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
			}
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ── Analyse ────────────────────────────────────────────────────────────

type analyseRequest struct {
	Task   string `json:"task"`
	Answer string `json:"answer"`
}

func (s *Server) handleAnalyse(w http.ResponseWriter, r *http.Request) {
	var req analyseRequest
	if !decode(w, r, &req) {
		return
	}
	task, ok := parseTask(req.Task)
	if !ok {
		writeErr(w, http.StatusBadRequest, `task must be "task1" or "task2"`)
		return
	}
	if req.Answer == "" {
		writeErr(w, http.StatusBadRequest, "answer is empty")
		return
	}
	writeJSON(w, http.StatusOK, lint.Analyse(req.Answer, task))
}

// ── Attempts ───────────────────────────────────────────────────────────

type createAttemptRequest struct {
	Exam      string `json:"exam"`
	Task      string `json:"task"`
	Prompt    string `json:"prompt"`
	SourceURL string `json:"sourceUrl"`
	RefID     string `json:"refId"`
	Answer    string `json:"answer"`
	DurationS int    `json:"durationSeconds"`
	Notes     string `json:"notes"`
}

func (s *Server) handleCreateAttempt(w http.ResponseWriter, r *http.Request) {
	var req createAttemptRequest
	if !decode(w, r, &req) {
		return
	}
	task, ok := parseTask(req.Task)
	if !ok {
		writeErr(w, http.StatusBadRequest, `task must be "task1" or "task2"`)
		return
	}
	if req.Answer == "" {
		writeErr(w, http.StatusBadRequest, "answer is empty")
		return
	}

	if req.Exam == "" {
		req.Exam = exam.IELTSAcademicID
	}
	if _, ok := exam.Get(req.Exam); !ok {
		writeErr(w, http.StatusBadRequest, "unknown exam")
		return
	}

	report := lint.Analyse(req.Answer, task)
	raw, err := json.Marshal(report)
	if err != nil {
		s.fail(w, "marshal report", err)
		return
	}

	a := &store.Attempt{
		Exam: req.Exam, Task: string(task), Prompt: req.Prompt, SourceURL: req.SourceURL,
		Answer: req.Answer, WordCount: report.WordCount, DurationS: req.DurationS,
		Errors: report.Counts.Errors, Warnings: report.Counts.Warnings,
		Report: raw, Notes: req.Notes, RefID: req.RefID,
	}
	id, err := s.Store.Create(r.Context(), a)
	if err != nil {
		s.fail(w, "create attempt", err)
		return
	}
	s.queueAttempt(id)

	writeJSON(w, http.StatusCreated, map[string]any{
		"id": id, "report": report, "assessStatus": store.AssessPending,
	})
}

func (s *Server) handleListAttempts(w http.ResponseWriter, r *http.Request) {
	task := r.URL.Query().Get("task")
	if task != "" {
		if _, ok := parseTask(task); !ok {
			writeErr(w, http.StatusBadRequest, `task must be "task1" or "task2"`)
			return
		}
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	list, err := s.Store.List(r.Context(), task, limit)
	if err != nil {
		s.fail(w, "list attempts", err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleGetAttempt(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id must be an integer")
		return
	}
	a, err := s.Store.Get(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "attempt not found")
		return
	}
	if err != nil {
		s.fail(w, "get attempt", err)
		return
	}
	a.Assessment = s.attachAssessment(r.Context(), store.SubjectAttempt, a.ID)
	writeJSON(w, http.StatusOK, a)
}

type setBandsRequest struct {
	SelfBand    *float64 `json:"selfBand"`
	TeacherBand *float64 `json:"teacherBand"`
	Notes       string   `json:"notes"`
}

func (s *Server) handleSetBands(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id must be an integer")
		return
	}
	var req setBandsRequest
	if !decode(w, r, &req) {
		return
	}
	for _, b := range []*float64{req.SelfBand, req.TeacherBand} {
		if b != nil && (*b < 0 || *b > 9) {
			writeErr(w, http.StatusBadRequest, "band must be between 0 and 9")
			return
		}
	}
	err = s.Store.SetBands(r.Context(), id, req.SelfBand, req.TeacherBand, req.Notes)
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, "attempt not found")
		return
	}
	if err != nil {
		s.fail(w, "set bands", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	st, err := s.Store.Stats(r.Context())
	if err != nil {
		s.fail(w, "stats", err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// ── Prompts and rules ──────────────────────────────────────────────────

func (s *Server) handleEssays(w http.ResponseWriter, r *http.Request) {
	if t := prompts.Type(r.URL.Query().Get("type")); t != "" {
		var out []prompts.Essay
		for _, e := range prompts.Essays {
			if e.Type == t {
				out = append(out, e)
			}
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	writeJSON(w, http.StatusOK, prompts.Essays)
}

func (s *Server) handleRandomEssay(w http.ResponseWriter, r *http.Request) {
	e := prompts.RandomEssay(prompts.Type(r.URL.Query().Get("type")))
	writeJSON(w, http.StatusOK, map[string]any{
		"essay":     e,
		"structure": e.Type.Structure(),
	})
}

func (s *Server) handleCharts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, prompts.Charts)
}

func (s *Server) handleRandomChart(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, prompts.RandomChart())
}

// handleRules publishes the rule catalogue so the frontend can render a
// reference page without duplicating the list.
func (s *Server) handleRules(w http.ResponseWriter, _ *http.Request) {
	type ruleInfo struct {
		Name     string      `json:"name"`
		Category int         `json:"category"`
		CatName  string      `json:"categoryName"`
		Severity string      `json:"severity"`
		Tasks    []lint.Task `json:"tasks,omitempty"`
		Message  string      `json:"message"`
	}
	out := make([]ruleInfo, 0, len(lint.Rules()))
	for _, r := range lint.Rules() {
		out = append(out, ruleInfo{
			Name: r.Name, Category: int(r.Category), CatName: r.Category.Name(),
			Severity: string(r.Severity), Tasks: r.Tasks, Message: r.Message,
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// ── Helpers ────────────────────────────────────────────────────────────

func parseTask(s string) (lint.Task, bool) {
	switch lint.Task(s) {
	case lint.Task1:
		return lint.Task1, true
	case lint.Task2:
		return lint.Task2, true
	}
	return "", false
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "err", err)
	}
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (s *Server) fail(w http.ResponseWriter, what string, err error) {
	s.Log.Error(what, "err", err)
	writeErr(w, http.StatusInternalServerError, what+" failed")
}
