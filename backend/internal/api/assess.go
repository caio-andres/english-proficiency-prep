package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/exam"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/grading"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/lint"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/prompts"
	"github.com/caio-andres/english-proficiency-prep/backend/internal/store"
)

// Marking runs in the background: the examiner can take a minute, far
// longer than a request should stay open. A save returns at once with
// the assessment pending; the page polls until it is done or failed.

// assessTimeout bounds one marking, queue wait included.
const assessTimeout = 10 * time.Minute

// queueAttempt marks a Writing attempt in the background.
func (s *Server) queueAttempt(id int64) {
	s.queue(store.SubjectAttempt, id, func(ctx context.Context) (*grading.Assessment, error) {
		a, err := s.Store.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		task, ok := parseTask(a.Task)
		if !ok {
			return nil, fmt.Errorf("unknown task %q", a.Task)
		}
		in := grading.WritingInput{
			Task: task, Prompt: a.Prompt, Answer: a.Answer,
			Report: lint.Analyse(a.Answer, task),
		}
		if a.RefID != "" {
			if task == lint.Task1 {
				if v, ok := s.Bank.Visual(a.Exam, a.RefID); ok {
					in.Visual = &v
				}
			} else if e, ok := prompts.EssayByID(a.RefID); ok {
				in.Essay = &e
			}
		}
		return s.Grader.Writing(ctx, in)
	})
}

// queueResult marks a Speaking result in the background.
func (s *Server) queueResult(id int64) {
	s.queue(store.SubjectResult, id, func(ctx context.Context) (*grading.Assessment, error) {
		r, err := s.Store.GetResult(ctx, id)
		if err != nil {
			return nil, err
		}
		if r.Module != string(exam.Speaking) {
			return nil, fmt.Errorf("only speaking results are assessed, not %s", r.Module)
		}
		var d speakingResultRequest
		if err := json.Unmarshal(r.Detail, &d); err != nil {
			return nil, fmt.Errorf("read speaking detail: %w", err)
		}
		in := grading.SpeakingInput{SelfPronunciation: d.Criteria.Pronunciation}
		for _, a := range d.Answers {
			in.Answers = append(in.Answers, grading.SpeakingAnswer(a))
		}
		return s.Grader.Speaking(ctx, in)
	})
}

func (s *Server) queue(subject store.Subject, id int64, mark func(context.Context) (*grading.Assessment, error)) {
	pending := &store.Assessment{Subject: subject, SubjectID: id, Status: store.AssessPending, Engine: s.Grader.Info().Engine}
	if err := s.Store.SaveAssessment(context.Background(), pending); err != nil {
		s.Log.Error("queue assessment", "subject", subject, "id", id, "err", err)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), assessTimeout)
		defer cancel()
		started := time.Now()

		rec := &store.Assessment{Subject: subject, SubjectID: id}
		a, err := mark(ctx)
		if err == nil {
			var raw []byte
			raw, err = json.Marshal(a)
			rec.Report, rec.Band, rec.Engine = raw, &a.Band, a.Engine
		}
		if err != nil {
			rec.Status, rec.Error, rec.Engine = store.AssessFailed, err.Error(), s.Grader.Info().Engine
			s.Log.Warn("assessment failed", "subject", subject, "id", id, "err", err)
		} else {
			rec.Status = store.AssessDone
			s.Log.Info("assessed", "subject", subject, "id", id, "engine", rec.Engine,
				"band", a.Band, "took", time.Since(started).Round(time.Millisecond))
		}
		if err := s.Store.SaveAssessment(context.Background(), rec); err != nil {
			s.Log.Error("save assessment", "subject", subject, "id", id, "err", err)
		}
	}()
}

// ResumeAssessments re-queues markings the last run did not finish.
func (s *Server) ResumeAssessments(ctx context.Context) {
	pending, err := s.Store.PendingAssessments(ctx)
	if err != nil {
		s.Log.Error("resume assessments", "err", err)
		return
	}
	for _, p := range pending {
		switch p.Subject {
		case store.SubjectAttempt:
			s.queueAttempt(p.SubjectID)
		case store.SubjectResult:
			s.queueResult(p.SubjectID)
		}
	}
	if len(pending) > 0 {
		s.Log.Info("resumed assessments", "count", len(pending))
	}
}

// ── Handlers ───────────────────────────────────────────────────────────

func (s *Server) handleGrader(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.Grader.Info())
}

func (s *Server) handleAssessAttempt(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r)
	if !ok {
		return
	}
	if _, err := s.Store.Get(r.Context(), id); err != nil {
		s.notFoundOr(w, err, "attempt")
		return
	}
	s.queueAttempt(id)
	writeJSON(w, http.StatusAccepted, map[string]any{"id": id, "assessStatus": store.AssessPending})
}

func (s *Server) handleAssessResult(w http.ResponseWriter, r *http.Request) {
	id, ok := urlID(w, r)
	if !ok {
		return
	}
	res, err := s.Store.GetResult(r.Context(), id)
	if err != nil {
		s.notFoundOr(w, err, "result")
		return
	}
	if res.Module != string(exam.Speaking) {
		writeErr(w, http.StatusBadRequest, "only speaking results are assessed; listening and reading are marked against the key")
		return
	}
	s.queueResult(id)
	writeJSON(w, http.StatusAccepted, map[string]any{"id": id, "assessStatus": store.AssessPending})
}

// attachAssessment loads the full assessment onto a single-record read.
func (s *Server) attachAssessment(ctx context.Context, subject store.Subject, id int64) *store.Assessment {
	a, err := s.Store.GetAssessment(ctx, subject, id)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.Log.Error("get assessment", "subject", subject, "id", id, "err", err)
		}
		return nil
	}
	return a
}

func urlID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "id must be an integer")
		return 0, false
	}
	return id, true
}

func (s *Server) notFoundOr(w http.ResponseWriter, err error, what string) {
	if errors.Is(err, store.ErrNotFound) {
		writeErr(w, http.StatusNotFound, what+" not found")
		return
	}
	s.fail(w, "get "+what, err)
}
