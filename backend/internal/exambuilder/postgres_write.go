package exambuilder

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct{ pool *pgxpool.Pool }

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore { return &PostgresStore{pool: pool} }

const examCols = `e.id::text,e.title_ar,e.title_en,e.title_id,e.description,e.cover_image_url,e.duration_minutes,e.passing_grade::float8,e.price_cents,e.participant_quota,e.mode::text,e.scheduled_start_at,e.scheduled_end_at,e.status::text,e.randomize_questions,e.randomize_options,e.violation_flag_threshold,(SELECT count(*) FROM exam_questions eq WHERE eq.exam_id=e.id)::int,e.created_by::text,e.updated_by::text,e.source_exam_id::text,e.created_at,e.updated_at,e.archived_at`
const examReturnCols = `id::text,title_ar,title_en,title_id,description,cover_image_url,duration_minutes,passing_grade::float8,price_cents,participant_quota,mode::text,scheduled_start_at,scheduled_end_at,status::text,randomize_questions,randomize_options,violation_flag_threshold,0::int,created_by::text,updated_by::text,source_exam_id::text,created_at,updated_at,archived_at`

func scanExam(row pgx.Row) (Exam, error) {
	var e Exam
	err := row.Scan(&e.ID, &e.TitleAR, &e.TitleEN, &e.TitleID, &e.Description, &e.CoverImageURL, &e.DurationMinutes, &e.PassingGrade, &e.PriceCents, &e.ParticipantQuota, &e.Mode, &e.ScheduledStartAt, &e.ScheduledEndAt, &e.Status, &e.RandomizeQuestions, &e.RandomizeOptions, &e.ViolationFlagThreshold, &e.QuestionCount, &e.CreatedBy, &e.UpdatedBy, &e.SourceExamID, &e.CreatedAt, &e.UpdatedAt, &e.ArchivedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Exam{}, ErrNotFound
	}
	return e, err
}
func (s *PostgresStore) Create(ctx context.Context, input Input, actor string) (Exam, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Exam{}, err
	}
	defer tx.Rollback(ctx)
	exam, err := scanExam(tx.QueryRow(ctx, `INSERT INTO exams(title_ar,title_en,title_id,description,cover_image_url,duration_minutes,passing_grade,price_cents,participant_quota,mode,scheduled_start_at,scheduled_end_at,status,randomize_questions,randomize_options,violation_flag_threshold,created_by,updated_by)VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$17) RETURNING `+examReturnCols, input.TitleAR, input.TitleEN, input.TitleID, input.Description, input.CoverImageURL, input.DurationMinutes, input.PassingGrade, input.PriceCents, input.ParticipantQuota, input.Mode, input.ScheduledStartAt, input.ScheduledEndAt, input.Status, input.RandomizeQuestions, input.RandomizeOptions, input.ViolationFlagThreshold, actor))
	if err != nil {
		return Exam{}, err
	}
	if err = replaceQuestions(ctx, tx, exam.ID, input.Questions); err != nil {
		return Exam{}, err
	}
	return exam, tx.Commit(ctx)
}
func (s *PostgresStore) Update(ctx context.Context, id string, input Input, actor string, all bool) (Exam, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Exam{}, err
	}
	defer tx.Rollback(ctx)
	exam, err := scanExam(tx.QueryRow(ctx, `UPDATE exams SET title_ar=$2,title_en=$3,title_id=$4,description=$5,cover_image_url=$6,duration_minutes=$7,passing_grade=$8,price_cents=$9,participant_quota=$10,mode=$11,scheduled_start_at=$12,scheduled_end_at=$13,status=$14,randomize_questions=$15,randomize_options=$16,violation_flag_threshold=$17,updated_by=$18,updated_at=now() WHERE id=$1 AND($19 OR created_by=$18) RETURNING `+examReturnCols, id, input.TitleAR, input.TitleEN, input.TitleID, input.Description, input.CoverImageURL, input.DurationMinutes, input.PassingGrade, input.PriceCents, input.ParticipantQuota, input.Mode, input.ScheduledStartAt, input.ScheduledEndAt, input.Status, input.RandomizeQuestions, input.RandomizeOptions, input.ViolationFlagThreshold, actor, all))
	if err != nil {
		return Exam{}, err
	}
	if _, err = tx.Exec(ctx, `DELETE FROM exam_questions WHERE exam_id=$1`, id); err != nil {
		return Exam{}, err
	}
	if err = replaceQuestions(ctx, tx, id, input.Questions); err != nil {
		return Exam{}, err
	}
	return exam, tx.Commit(ctx)
}
func replaceQuestions(ctx context.Context, tx pgx.Tx, examID string, items []ExamQuestion) error {
	for _, q := range items {
		_, err := tx.Exec(ctx, `INSERT INTO exam_questions(exam_id,question_id,position,points)VALUES($1,$2,$3,$4)`, examID, q.QuestionID, q.Position, q.Points)
		if err != nil {
			return err
		}
	}
	return nil
}
