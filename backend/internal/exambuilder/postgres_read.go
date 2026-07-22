package exambuilder

import (
	"context"
)

func (s *PostgresStore) Delete(ctx context.Context, id, actor string, all bool) error {
	cmd, err := s.pool.Exec(ctx, `DELETE FROM exams WHERE id=$1 AND status='draft' AND($3 OR created_by=$2)`, id, actor, all)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) Get(ctx context.Context, id, actor string, all bool) (Exam, []ExamQuestion, error) {
	exam, err := scanExam(s.pool.QueryRow(ctx, `SELECT `+examCols+` FROM exams e WHERE e.id=$1 AND($3 OR e.created_by=$2)`, id, actor, all))
	if err != nil {
		return Exam{}, nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT question_id::text,position,points::float8 FROM exam_questions WHERE exam_id=$1 ORDER BY position`, id)
	if err != nil {
		return Exam{}, nil, err
	}
	defer rows.Close()
	items := []ExamQuestion{}
	for rows.Next() {
		var q ExamQuestion
		if err := rows.Scan(&q.QuestionID, &q.Position, &q.Points); err != nil {
			return Exam{}, nil, err
		}
		items = append(items, q)
	}
	return exam, items, rows.Err()
}
func (s *PostgresStore) List(ctx context.Context, f Filter) (Page, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+examCols+`,count(*)OVER() FROM exams e WHERE ($1='' OR e.title_ar ILIKE '%'||$1||'%' OR e.title_en ILIKE '%'||$1||'%' OR e.title_id ILIKE '%'||$1||'%')AND($2='' OR e.status::text=$2)AND($3='' OR e.created_by=NULLIF($3,'')::uuid) ORDER BY e.created_at DESC LIMIT $4 OFFSET $5`, f.Search, f.Status, f.CreatedBy, f.Limit, f.Offset)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()
	page := Page{Items: []Exam{}, Limit: f.Limit, Offset: f.Offset}
	for rows.Next() {
		var e Exam
		if err := rows.Scan(&e.ID, &e.TitleAR, &e.TitleEN, &e.TitleID, &e.Description, &e.CoverImageURL, &e.DurationMinutes, &e.PassingGrade, &e.PriceCents, &e.ParticipantQuota, &e.Mode, &e.ScheduledStartAt, &e.ScheduledEndAt, &e.Status, &e.RandomizeQuestions, &e.RandomizeOptions, &e.ViolationFlagThreshold, &e.QuestionCount, &e.CreatedBy, &e.UpdatedBy, &e.SourceExamID, &e.CreatedAt, &e.UpdatedAt, &e.ArchivedAt, &page.Total); err != nil {
			return Page{}, err
		}
		page.Items = append(page.Items, e)
	}
	return page, rows.Err()
}
func (s *PostgresStore) Duplicate(ctx context.Context, id, actor string, all bool) (Exam, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Exam{}, err
	}
	defer tx.Rollback(ctx)
	exam, err := scanExam(tx.QueryRow(ctx, `INSERT INTO exams(title_ar,title_en,title_id,description,cover_image_url,duration_minutes,passing_grade,price_cents,participant_quota,mode,scheduled_start_at,scheduled_end_at,status,randomize_questions,randomize_options,violation_flag_threshold,created_by,updated_by,source_exam_id) SELECT title_ar||' (Copy)',title_en,title_id,description,cover_image_url,duration_minutes,passing_grade,price_cents,participant_quota,mode,scheduled_start_at,scheduled_end_at,'draft',randomize_questions,randomize_options,violation_flag_threshold,$2,$2,id FROM exams WHERE id=$1 AND($3 OR created_by=$2) RETURNING `+examReturnCols, id, actor, all))
	if err != nil {
		return Exam{}, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO exam_questions(exam_id,question_id,position,points) SELECT $2,question_id,position,points FROM exam_questions WHERE exam_id=$1`, id, exam.ID)
	if err != nil {
		return Exam{}, err
	}
	return exam, tx.Commit(ctx)
}
func (s *PostgresStore) SetStatus(ctx context.Context, id string, status Status, actor string, all bool) (Exam, error) {
	query := `UPDATE exams SET status=$2::exam_status,updated_by=$3,updated_at=now(),archived_at=CASE WHEN $2::exam_status='archived'::exam_status THEN now() ELSE archived_at END WHERE id=$1 AND($4 OR created_by=$3) RETURNING ` + examReturnCols
	return scanExam(s.pool.QueryRow(ctx, query, id, string(status), actor, all))
}
