package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// Subject says what an assessment marks: a Writing attempt or a row of
// the results table (Speaking).
type Subject string

const (
	SubjectAttempt Subject = "attempt"
	SubjectResult  Subject = "result"
)

// Assessment status values.
const (
	AssessPending = "pending"
	AssessDone    = "done"
	AssessFailed  = "failed"
)

// Assessment is the automatic marking of one attempt or result. There is
// at most one per subject: marking again replaces it, so the band the
// dashboard reads is always the latest examiner's.
type Assessment struct {
	Subject   Subject         `json:"subject"`
	SubjectID int64           `json:"subjectId"`
	Status    string          `json:"status"`
	Engine    string          `json:"engine,omitempty"`
	Band      *float64        `json:"band,omitempty"`
	Report    json.RawMessage `json:"report,omitempty"`
	Error     string          `json:"error,omitempty"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

const assessmentSchema = `
CREATE TABLE IF NOT EXISTS assessments (
	subject     TEXT    NOT NULL CHECK (subject IN ('attempt','result')),
	subject_id  INTEGER NOT NULL,
	status      TEXT    NOT NULL CHECK (status IN ('pending','done','failed')),
	engine      TEXT    NOT NULL DEFAULT '',
	band        REAL,
	report      TEXT    NOT NULL DEFAULT '',
	error       TEXT    NOT NULL DEFAULT '',
	updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	PRIMARY KEY (subject, subject_id)
);
`

// SaveAssessment inserts or replaces the assessment for its subject.
func (s *sqliteStore) SaveAssessment(ctx context.Context, a *Assessment) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO assessments (subject, subject_id, status, engine, band, report, error, updated_at)
		VALUES (?,?,?,?,?,?,?,CURRENT_TIMESTAMP)
		ON CONFLICT (subject, subject_id) DO UPDATE SET
			status = excluded.status, engine = excluded.engine, band = excluded.band,
			report = excluded.report, error = excluded.error, updated_at = CURRENT_TIMESTAMP`,
		a.Subject, a.SubjectID, a.Status, a.Engine, a.Band, string(a.Report), a.Error)
	if err != nil {
		return fmt.Errorf("save assessment: %w", err)
	}
	return nil
}

// GetAssessment returns ErrNotFound when the subject was never assessed.
func (s *sqliteStore) GetAssessment(ctx context.Context, subject Subject, id int64) (*Assessment, error) {
	var a Assessment
	var report string
	err := s.db.QueryRowContext(ctx, `
		SELECT subject, subject_id, status, engine, band, report, error, updated_at
		  FROM assessments WHERE subject = ? AND subject_id = ?`, subject, id).
		Scan(&a.Subject, &a.SubjectID, &a.Status, &a.Engine, &a.Band, &report, &a.Error, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if report != "" {
		a.Report = json.RawMessage(report)
	}
	return &a, nil
}

// PendingAssessments lists subjects whose marking never finished — the
// server stopped mid-way — so they can be queued again at start-up.
func (s *sqliteStore) PendingAssessments(ctx context.Context) ([]Assessment, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT subject, subject_id FROM assessments WHERE status = 'pending'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Assessment
	for rows.Next() {
		var a Assessment
		if err := rows.Scan(&a.Subject, &a.SubjectID); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
