package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/caio-andres/english-proficiency-prep/backend/internal/exam"
)

// Result is one completed Listening, Reading or Speaking session.
// Writing keeps its own table because its findings feed the trend view;
// everything else fits this one shape, whatever the exam.
type Result struct {
	ID        int64           `json:"id"`
	Exam      string          `json:"exam"`
	Module    string          `json:"module"`
	RefID     string          `json:"refId,omitempty"`
	Title     string          `json:"title"`
	Score     *int            `json:"score,omitempty"`
	MaxScore  *int            `json:"maxScore,omitempty"`
	Band      *float64        `json:"band,omitempty"`
	DurationS int             `json:"durationSeconds"`
	Detail    json.RawMessage `json:"detail,omitempty"`
	CreatedAt time.Time       `json:"createdAt"`

	// Speaking only: the automatic assessment, as on Attempt.
	AutoBand     *float64    `json:"autoBand,omitempty"`
	AssessStatus string      `json:"assessStatus,omitempty"`
	Assessment   *Assessment `json:"assessment,omitempty"`
}

// ModuleSummary is the dashboard line for one module.
type ModuleSummary struct {
	Module     string     `json:"module"`
	Sessions   int        `json:"sessions"`
	LatestBand *float64   `json:"latestBand,omitempty"`
	BestBand   *float64   `json:"bestBand,omitempty"`
	LastAt     *time.Time `json:"lastAt,omitempty"`
}

func (s *sqliteStore) CreateResult(ctx context.Context, r *Result) (int64, error) {
	res, err := s.db.ExecContext(ctx, `
		INSERT INTO results (exam, module, ref_id, title, score, max_score, band, duration_s, detail)
		VALUES (?,?,?,?,?,?,?,?,?)`,
		r.Exam, r.Module, r.RefID, r.Title, r.Score, r.MaxScore, r.Band, r.DurationS, string(r.Detail))
	if err != nil {
		return 0, fmt.Errorf("insert result: %w", err)
	}
	return res.LastInsertId()
}

const resultCols = `r.id, r.exam, r.module, r.ref_id, r.title, r.score, r.max_score, r.band,
	r.duration_s, r.detail, r.created_at, s.band, COALESCE(s.status, '')`

const resultsFrom = ` FROM results r
	LEFT JOIN assessments s ON s.subject = 'result' AND s.subject_id = r.id`

// effectiveResultBand is the band a result counts as: the examiner's
// where one marked it, the stored (marked or self-assessed) one otherwise.
const effectiveResultBand = `COALESCE(s.band, r.band)`

// effectiveAttemptBand prefers a teacher's band, then the examiner's,
// then the candidate's own estimate.
const effectiveAttemptBand = `COALESCE(t.teacher_band, s.band, t.self_band)`

func scanResult(sc interface{ Scan(...any) error }) (*Result, error) {
	var r Result
	var detail string
	if err := sc.Scan(&r.ID, &r.Exam, &r.Module, &r.RefID, &r.Title, &r.Score,
		&r.MaxScore, &r.Band, &r.DurationS, &detail, &r.CreatedAt,
		&r.AutoBand, &r.AssessStatus); err != nil {
		return nil, err
	}
	if detail != "" {
		r.Detail = json.RawMessage(detail)
	}
	return &r, nil
}

func (s *sqliteStore) GetResult(ctx context.Context, id int64) (*Result, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+resultCols+resultsFrom+` WHERE r.id = ?`, id)
	r, err := scanResult(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return r, err
}

func (s *sqliteStore) ListResults(ctx context.Context, exam, module string, limit int) ([]Result, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `SELECT ` + resultCols + resultsFrom + ` WHERE r.exam = ?`
	args := []any{exam}
	if module != "" {
		q += ` AND r.module = ?`
		args = append(args, module)
	}
	q += ` ORDER BY r.created_at DESC, r.id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Result{}
	for rows.Next() {
		r, err := scanResult(rows)
		if err != nil {
			return nil, err
		}
		r.Detail = nil // keep the list small; GetResult has the full record
		out = append(out, *r)
	}
	return out, rows.Err()
}

// Overview summarises every module for one exam. A result counts with
// the examiner's band where there is one. Writing combines the latest
// Task 1 and Task 2 bands the way the exam does (Task 2 weighs double);
// with only one task done, that task's band stands in.
func (s *sqliteStore) Overview(ctx context.Context, examID string) ([]ModuleSummary, error) {
	out := []ModuleSummary{}

	for _, m := range []string{"listening", "reading", "speaking"} {
		ms := ModuleSummary{Module: m}
		err := s.db.QueryRowContext(ctx, `
			SELECT COUNT(*), MAX(`+effectiveResultBand+`)`+resultsFrom+`
			 WHERE r.exam = ? AND r.module = ?`, examID, m).
			Scan(&ms.Sessions, &ms.BestBand)
		if err != nil {
			return nil, err
		}
		if ms.Sessions > 0 {
			ms.LatestBand, ms.LastAt, err = s.latest(ctx,
				`SELECT `+effectiveResultBand+`, r.created_at`+resultsFrom+`
				  WHERE r.exam = ? AND r.module = ? AND `+effectiveResultBand+` IS NOT NULL
				  ORDER BY r.created_at DESC, r.id DESC LIMIT 1`, examID, m)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, ms)
	}

	w := ModuleSummary{Module: "writing"}
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), MAX(`+effectiveAttemptBand+`)`+attemptsFrom+`
		 WHERE t.exam = ?`, examID).Scan(&w.Sessions, &w.BestBand); err != nil {
		return nil, err
	}
	if w.Sessions > 0 {
		var tasks [2]*float64
		for i, task := range []string{"task1", "task2"} {
			band, at, err := s.latest(ctx,
				`SELECT `+effectiveAttemptBand+`, t.created_at`+attemptsFrom+`
				  WHERE t.exam = ? AND t.task = ? AND `+effectiveAttemptBand+` IS NOT NULL
				  ORDER BY t.created_at DESC, t.id DESC LIMIT 1`, examID, task)
			if err != nil {
				return nil, err
			}
			tasks[i] = band
			if at != nil && (w.LastAt == nil || at.After(*w.LastAt)) {
				w.LastAt = at
			}
		}
		switch {
		case tasks[0] != nil && tasks[1] != nil:
			b := exam.WritingBand(*tasks[0], *tasks[1])
			w.LatestBand = &b
		case tasks[1] != nil:
			w.LatestBand = tasks[1]
		default:
			w.LatestBand = tasks[0]
		}
	}
	// Keep the paper order the candidate sits on the day.
	return []ModuleSummary{out[0], out[1], w, out[2]}, nil
}

func (s *sqliteStore) latest(ctx context.Context, q string, args ...any) (*float64, *time.Time, error) {
	var band float64
	var at time.Time
	err := s.db.QueryRowContext(ctx, q, args...).Scan(&band, &at)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return &band, &at, nil
}
