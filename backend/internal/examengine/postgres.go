package examengine

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("exam attempt not found")

type PostgresStore struct{ pool *pgxpool.Pool }

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore { return &PostgresStore{pool: pool} }

const attemptCols = `id::text,exam_id::text,status::text,started_at,ends_at,submitted_at,score::float8,passed,now()`

func scanAttempt(row pgx.Row) (Attempt, error) {
	var a Attempt
	err := row.Scan(&a.ID, &a.ExamID, &a.Status, &a.StartedAt, &a.EndsAt, &a.SubmittedAt, &a.Score, &a.Passed, &a.ServerTime)
	if errors.Is(err, pgx.ErrNoRows) {
		return Attempt{}, ErrNotFound
	}
	return a, err
}
