// Package store persists practice attempts.
//
// Store is an interface so the SQLite implementation can be swapped for
// Postgres when this stops being a single-user tool. Nothing above this
// package knows which backend is in use.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when an attempt id does not exist.
var ErrNotFound = errors.New("not found")

// Attempt is one completed practice answer and its analysis.
type Attempt struct {
	ID         int64           `json:"id"`
	Exam       string          `json:"exam"`
	Task       string          `json:"task"`
	Prompt     string          `json:"prompt"`
	SourceURL  string          `json:"sourceUrl,omitempty"`
	Answer     string          `json:"answer"`
	WordCount  int             `json:"wordCount"`
	DurationS  int             `json:"durationSeconds"`
	Errors     int             `json:"errors"`
	Warnings   int             `json:"warnings"`
	Report     json.RawMessage `json:"report,omitempty"`
	SelfBand   *float64        `json:"selfBand,omitempty"`
	TeacherBnd *float64        `json:"teacherBand,omitempty"`
	Notes      string          `json:"notes,omitempty"`
	CreatedAt  time.Time       `json:"createdAt"`

	// RefID is the bank prompt answered (a Task 1 visual or a Task 2
	// question id), empty for a pasted prompt. The examiner needs it to
	// see the chart data a Task 1 report describes.
	RefID string `json:"refId,omitempty"`
	// AutoBand and AssessStatus come from the automatic assessment;
	// Assessment carries it in full on single-attempt reads.
	AutoBand     *float64    `json:"autoBand,omitempty"`
	AssessStatus string      `json:"assessStatus,omitempty"`
	Assessment   *Assessment `json:"assessment,omitempty"`
}

// CategoryCount is how many findings of one category appeared, used for
// the trend view that answers "which rule do I keep breaking?".
type CategoryCount struct {
	Category int    `json:"category"`
	Name     string `json:"name"`
	Count    int    `json:"count"`
}

// Store is the persistence contract.
type Store interface {
	Create(ctx context.Context, a *Attempt) (int64, error)
	Get(ctx context.Context, id int64) (*Attempt, error)
	List(ctx context.Context, task string, limit int) ([]Attempt, error)
	SetBands(ctx context.Context, id int64, self, teacher *float64, notes string) error
	Stats(ctx context.Context) (Stats, error)

	CreateResult(ctx context.Context, r *Result) (int64, error)
	GetResult(ctx context.Context, id int64) (*Result, error)
	ListResults(ctx context.Context, exam, module string, limit int) ([]Result, error)
	Overview(ctx context.Context, exam string) ([]ModuleSummary, error)

	SaveAssessment(ctx context.Context, a *Assessment) error
	GetAssessment(ctx context.Context, subject Subject, id int64) (*Assessment, error)
	PendingAssessments(ctx context.Context) ([]Assessment, error)

	Close() error
}

// Stats is the dashboard summary.
type Stats struct {
	TotalAttempts  int             `json:"totalAttempts"`
	Task1Attempts  int             `json:"task1Attempts"`
	Task2Attempts  int             `json:"task2Attempts"`
	AvgErrors      float64         `json:"avgErrorsPerAttempt"`
	AvgWords       float64         `json:"avgWordCount"`
	LastSevenDays  int             `json:"attemptsLastSevenDays"`
	WorstCategorys []CategoryCount `json:"worstCategories"`
}

const schema = `
CREATE TABLE IF NOT EXISTS attempts (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	task          TEXT    NOT NULL CHECK (task IN ('task1','task2')),
	prompt        TEXT    NOT NULL DEFAULT '',
	source_url    TEXT    NOT NULL DEFAULT '',
	answer        TEXT    NOT NULL,
	word_count    INTEGER NOT NULL DEFAULT 0,
	duration_s    INTEGER NOT NULL DEFAULT 0,
	errors        INTEGER NOT NULL DEFAULT 0,
	warnings      INTEGER NOT NULL DEFAULT 0,
	report        TEXT    NOT NULL DEFAULT '',
	self_band     REAL,
	teacher_band  REAL,
	notes         TEXT    NOT NULL DEFAULT '',
	created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_attempts_task    ON attempts(task);
CREATE INDEX IF NOT EXISTS idx_attempts_created ON attempts(created_at DESC);

CREATE TABLE IF NOT EXISTS findings (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	attempt_id INTEGER NOT NULL REFERENCES attempts(id) ON DELETE CASCADE,
	rule       TEXT    NOT NULL,
	category   INTEGER NOT NULL,
	cat_name   TEXT    NOT NULL DEFAULT '',
	severity   TEXT    NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_findings_attempt  ON findings(attempt_id);
CREATE INDEX IF NOT EXISTS idx_findings_category ON findings(category);

CREATE TABLE IF NOT EXISTS results (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	exam        TEXT    NOT NULL,
	module      TEXT    NOT NULL,
	ref_id      TEXT    NOT NULL DEFAULT '',
	title       TEXT    NOT NULL DEFAULT '',
	score       INTEGER,
	max_score   INTEGER,
	band        REAL,
	duration_s  INTEGER NOT NULL DEFAULT 0,
	detail      TEXT    NOT NULL DEFAULT '',
	created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_results_module ON results(exam, module, created_at DESC);
`

// migrations are additive changes for databases created before the
// column existed. Each is applied only when the column is missing.
var migrations = []struct{ table, column, ddl string }{
	{"attempts", "exam", `ALTER TABLE attempts ADD COLUMN exam TEXT NOT NULL DEFAULT 'ielts-academic'`},
	{"attempts", "ref_id", `ALTER TABLE attempts ADD COLUMN ref_id TEXT NOT NULL DEFAULT ''`},
}

type sqliteStore struct{ db *sql.DB }

// OpenSQLite opens (and migrates) the database at path.
func OpenSQLite(path string) (Store, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1) // SQLite writes serialise anyway
	if _, err := db.Exec(schema + assessmentSchema); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	for _, m := range migrations {
		if err := addColumn(db, m.table, m.column, m.ddl); err != nil {
			db.Close()
			return nil, fmt.Errorf("migrate %s.%s: %w", m.table, m.column, err)
		}
	}
	return &sqliteStore{db: db}, nil
}

func addColumn(db *sql.DB, table, column, ddl string) error {
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, table)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	_, err = db.Exec(ddl)
	return err
}

func (s *sqliteStore) Close() error { return s.db.Close() }

// Finding is the minimal shape Create needs to populate the trend table.
type Finding struct {
	Rule     string `json:"rule"`
	Category int    `json:"category"`
	CatName  string `json:"categoryName"`
	Severity string `json:"severity"`
}

func (s *sqliteStore) Create(ctx context.Context, a *Attempt) (int64, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		INSERT INTO attempts (exam, task, prompt, source_url, answer, word_count,
		                      duration_s, errors, warnings, report, notes, ref_id)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		a.Exam, a.Task, a.Prompt, a.SourceURL, a.Answer, a.WordCount,
		a.DurationS, a.Errors, a.Warnings, string(a.Report), a.Notes, a.RefID)
	if err != nil {
		return 0, fmt.Errorf("insert attempt: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	// Explode the report's findings into rows so trends are a plain query
	// rather than JSON parsing at read time.
	if len(a.Report) > 0 {
		var parsed struct{ Findings []Finding }
		if err := json.Unmarshal(a.Report, &parsed); err == nil {
			stmt, err := tx.PrepareContext(ctx, `
				INSERT INTO findings (attempt_id, rule, category, cat_name, severity)
				VALUES (?,?,?,?,?)`)
			if err != nil {
				return 0, err
			}
			defer stmt.Close()
			for _, f := range parsed.Findings {
				if _, err := stmt.ExecContext(ctx, id, f.Rule, f.Category, f.CatName, f.Severity); err != nil {
					return 0, fmt.Errorf("insert finding: %w", err)
				}
			}
		}
	}
	return id, tx.Commit()
}

// selectCols reads an attempt joined to its assessment (alias s).
const selectCols = `t.id, t.exam, t.task, t.prompt, t.source_url, t.answer, t.word_count,
	t.duration_s, t.errors, t.warnings, t.report, t.self_band, t.teacher_band, t.notes,
	t.created_at, t.ref_id, s.band, COALESCE(s.status, '')`

const attemptsFrom = ` FROM attempts t
	LEFT JOIN assessments s ON s.subject = 'attempt' AND s.subject_id = t.id`

func scanAttempt(sc interface{ Scan(...any) error }) (*Attempt, error) {
	var a Attempt
	var report string
	if err := sc.Scan(&a.ID, &a.Exam, &a.Task, &a.Prompt, &a.SourceURL, &a.Answer,
		&a.WordCount, &a.DurationS, &a.Errors, &a.Warnings, &report,
		&a.SelfBand, &a.TeacherBnd, &a.Notes, &a.CreatedAt,
		&a.RefID, &a.AutoBand, &a.AssessStatus); err != nil {
		return nil, err
	}
	if report != "" {
		a.Report = json.RawMessage(report)
	}
	return &a, nil
}

func (s *sqliteStore) Get(ctx context.Context, id int64) (*Attempt, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+selectCols+attemptsFrom+` WHERE t.id = ?`, id)
	a, err := scanAttempt(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return a, err
}

func (s *sqliteStore) List(ctx context.Context, task string, limit int) ([]Attempt, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `SELECT ` + selectCols + attemptsFrom
	args := []any{}
	if task != "" {
		q += ` WHERE t.task = ?`
		args = append(args, task)
	}
	q += ` ORDER BY t.created_at DESC, t.id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Attempt{}
	for rows.Next() {
		a, err := scanAttempt(rows)
		if err != nil {
			return nil, err
		}
		a.Report = nil // keep the list response small
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (s *sqliteStore) SetBands(ctx context.Context, id int64, self, teacher *float64, notes string) error {
	res, err := s.db.ExecContext(ctx, `
		UPDATE attempts
		   SET self_band    = COALESCE(?, self_band),
		       teacher_band = COALESCE(?, teacher_band),
		       notes        = CASE WHEN ? = '' THEN notes ELSE ? END
		 WHERE id = ?`, self, teacher, notes, notes, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *sqliteStore) Stats(ctx context.Context) (Stats, error) {
	var st Stats
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*),
		       COALESCE(SUM(task = 'task1'), 0),
		       COALESCE(SUM(task = 'task2'), 0),
		       COALESCE(AVG(errors), 0),
		       COALESCE(AVG(word_count), 0),
		       COALESCE(SUM(created_at >= datetime('now','-7 days')), 0)
		  FROM attempts`).
		Scan(&st.TotalAttempts, &st.Task1Attempts, &st.Task2Attempts,
			&st.AvgErrors, &st.AvgWords, &st.LastSevenDays)
	if err != nil {
		return st, err
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT category, MAX(cat_name), COUNT(*) AS n
		  FROM findings
		 WHERE severity = 'error'
		 GROUP BY category
		 ORDER BY n DESC
		 LIMIT 5`)
	if err != nil {
		return st, err
	}
	defer rows.Close()

	st.WorstCategorys = []CategoryCount{}
	for rows.Next() {
		var c CategoryCount
		if err := rows.Scan(&c.Category, &c.Name, &c.Count); err != nil {
			return st, err
		}
		st.WorstCategorys = append(st.WorstCategorys, c)
	}
	return st, rows.Err()
}
