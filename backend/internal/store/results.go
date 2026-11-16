package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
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

const resultCols = `id, exam, module, ref_id, title, score, max_score, band, duration_s, detail, created_at`

func scanResult(sc interface{ Scan(...any) error }) (*Result, error) {
	var r Result
	var detail string
	if err := sc.Scan(&r.ID, &r.Exam, &r.Module, &r.RefID, &r.Title, &r.Score,
		&r.MaxScore, &r.Band, &r.DurationS, &detail, &r.CreatedAt); err != nil {
		return nil, err
	}
	if detail != "" {
		r.Detail = json.RawMessage(detail)
	}
	return &r, nil
}

func (s *sqliteStore) GetResult(ctx context.Context, id int64) (*Result, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+resultCols+` FROM results WHERE id = ?`, id)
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
	q := `SELECT ` + resultCols + ` FROM results WHERE exam = ?`
	args := []any{exam}
	if module != "" {
		q += ` AND module = ?`
		args = append(args, module)
	}
	q += ` ORDER BY created_at DESC, id DESC LIMIT ?`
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

// Overview summarises every module for one exam. Writing is read from
// the attempts table, using the teacher's band where one exists and the
// candidate's own estimate otherwise.
func (s *sqliteStore) Overview(ctx context.Context, exam string) ([]ModuleSummary, error) {
	out := []ModuleSummary{}

	for _, m := range []string{"listening", "reading", "speaking"} {
		ms := ModuleSummary{Module: m}
		err := s.db.QueryRowContext(ctx, `
			SELECT COUNT(*), MAX(band)
			  FROM results WHERE exam = ? AND module = ?`, exam, m).
			Scan(&ms.Sessions, &ms.BestBand)
		if err != nil {
			return nil, err
		}
		if ms.Sessions > 0 {
			ms.LatestBand, ms.LastAt, err = s.latest(ctx,
				`SELECT band, created_at FROM results
				  WHERE exam = ? AND module = ? AND band IS NOT NULL
				  ORDER BY created_at DESC, id DESC LIMIT 1`, exam, m)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, ms)
	}

	w := ModuleSummary{Module: "writing"}
	if err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*), MAX(COALESCE(teacher_band, self_band))
		  FROM attempts WHERE exam = ?`, exam).Scan(&w.Sessions, &w.BestBand); err != nil {
		return nil, err
	}
	if w.Sessions > 0 {
		var err error
		w.LatestBand, w.LastAt, err = s.latest(ctx,
			`SELECT COALESCE(teacher_band, self_band), created_at FROM attempts
			  WHERE exam = ? AND COALESCE(teacher_band, self_band) IS NOT NULL
			  ORDER BY created_at DESC, id DESC LIMIT 1`, exam)
		if err != nil {
			return nil, err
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
