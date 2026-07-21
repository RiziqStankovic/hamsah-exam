package examengine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *PostgresStore) Start(ctx context.Context, examID, user string) (AttemptDetail, error) {
	if attempt, ok, err := s.activeAttempt(ctx, examID, user); err != nil || ok {
		if err != nil {
			return AttemptDetail{}, err
		}
		return s.GetAttempt(ctx, attempt, user)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AttemptDetail{}, err
	}
	defer tx.Rollback(ctx)
	var minutes int
	var paymentStatus string
	err = tx.QueryRow(ctx, `SELECT e.duration_minutes,en.payment_status::text FROM exams e JOIN exam_enrollments en ON en.exam_id=e.id AND en.participant_id=$2 AND en.status='active' WHERE e.id=$1 AND e.status='published' AND(e.mode='anytime' OR now() BETWEEN e.scheduled_start_at AND e.scheduled_end_at)`, examID, user).Scan(&minutes, &paymentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AttemptDetail{}, fmt.Errorf("exam is not enrolled or outside schedule")
		}
		return AttemptDetail{}, err
	}
	if paymentStatus != "paid" && paymentStatus != "free" {
		return AttemptDetail{}, fmt.Errorf("retake payment required")
	}
	var activatedAt time.Time
	if err = tx.QueryRow(ctx, `SELECT activated_at FROM exam_enrollments WHERE exam_id=$1 AND participant_id=$2 AND status='active'`, examID, user).Scan(&activatedAt); err != nil {
		return AttemptDetail{}, err
	}
	if lastPassed, submittedAt, ok, err := s.lastSubmittedAttempt(ctx, examID, user); err != nil {
		return AttemptDetail{}, err
	} else if ok && !lastPassed && !activatedAt.After(submittedAt) {
		return AttemptDetail{}, fmt.Errorf("retake payment required")
	}
	a, err := scanAttempt(tx.QueryRow(ctx, `INSERT INTO exam_attempts(exam_id,participant_id,ends_at)VALUES($1,$2,now()+($3 * interval '1 minute')) RETURNING `+attemptCols, examID, user, minutes))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			if attempt, ok, activeErr := s.activeAttempt(ctx, examID, user); activeErr != nil || ok {
				if activeErr != nil {
					return AttemptDetail{}, activeErr
				}
				_ = tx.Rollback(ctx)
				return s.GetAttempt(ctx, attempt, user)
			}
		}
		return AttemptDetail{}, err
	}
	command, err := tx.Exec(ctx, `INSERT INTO attempt_questions(attempt_id,question_id,position,points,snapshot) SELECT $1,q.id,eq.position,eq.points,jsonb_build_object('stem',q.stem,'stem_image_url',q.stem_image_url,'type',q.type::text,'options',q.options,'difficulty',q.difficulty::text) FROM exam_questions eq JOIN questions q ON q.id=eq.question_id WHERE eq.exam_id=$2 ORDER BY eq.position`, a.ID, examID)
	if err != nil {
		return AttemptDetail{}, err
	}
	if command.RowsAffected() == 0 {
		return AttemptDetail{}, fmt.Errorf("exam has no questions")
	}
	if err = tx.Commit(ctx); err != nil {
		return AttemptDetail{}, err
	}
	return s.GetAttempt(ctx, a.ID, user)
}

func (s *PostgresStore) activeAttempt(ctx context.Context, examID, user string) (string, bool, error) {
	var id string
	err := s.pool.QueryRow(ctx, `SELECT id::text FROM exam_attempts WHERE exam_id=$1 AND participant_id=$2 AND status='in_progress' ORDER BY started_at DESC LIMIT 1`, examID, user).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	return id, err == nil, err
}

func (s *PostgresStore) lastSubmittedAttempt(ctx context.Context, examID, user string) (bool, time.Time, bool, error) {
	var passed bool
	var submittedAt time.Time
	err := s.pool.QueryRow(ctx, `SELECT passed,submitted_at FROM exam_attempts WHERE exam_id=$1 AND participant_id=$2 AND status='submitted' ORDER BY submitted_at DESC NULLS LAST,started_at DESC LIMIT 1`, examID, user).Scan(&passed, &submittedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, time.Time{}, false, nil
	}
	return passed, submittedAt, err == nil, err
}

func (s *PostgresStore) GetAttempt(ctx context.Context, id, user string) (AttemptDetail, error) {
	a, err := scanAttempt(s.pool.QueryRow(ctx, `SELECT `+attemptCols+` FROM exam_attempts WHERE id=$1 AND participant_id=$2`, id, user))
	if err != nil {
		return AttemptDetail{}, err
	}
	rows, err := s.pool.Query(ctx, `SELECT question_id::text,position,points::float8,snapshot FROM attempt_questions WHERE attempt_id=$1 ORDER BY position`, id)
	if err != nil {
		return AttemptDetail{}, err
	}
	defer rows.Close()
	detail := AttemptDetail{Attempt: a, Questions: []AttemptQuestion{}, Answers: json.RawMessage(`{}`)}
	for rows.Next() {
		var q AttemptQuestion
		if err := rows.Scan(&q.ID, &q.Position, &q.Points, &q.Snapshot); err != nil {
			return detail, err
		}
		detail.Questions = append(detail.Questions, q)
	}
	if err := rows.Err(); err != nil {
		return detail, err
	}
	_ = s.pool.QueryRow(ctx, `SELECT answers FROM exam_attempts WHERE id=$1`, id).Scan(&detail.Answers)
	return detail, nil
}
