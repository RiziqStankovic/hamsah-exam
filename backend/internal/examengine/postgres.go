package examengine

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("exam attempt not found")

type PostgresStore struct{ pool *pgxpool.Pool }

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore { return &PostgresStore{pool: pool} }

const attemptCols = `a.id::text,a.exam_id::text,a.status::text,a.started_at,a.ends_at,a.submitted_at,a.score::float8,a.passed,e.violation_flag_threshold,now()`

func scanAttempt(row pgx.Row) (Attempt, error) {
	var a Attempt
	err := row.Scan(&a.ID, &a.ExamID, &a.Status, &a.StartedAt, &a.EndsAt, &a.SubmittedAt, &a.Score, &a.Passed, &a.ViolationFlagThreshold, &a.ServerTime)
	if errors.Is(err, pgx.ErrNoRows) {
		return Attempt{}, ErrNotFound
	}
	return a, err
}
