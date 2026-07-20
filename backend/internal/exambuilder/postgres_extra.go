package exambuilder

import (
	"context"
	"errors"
	"strconv"
)

func (s *PostgresStore) AutoSelect(ctx context.Context, input AutoSelectInput, actor string, all bool) ([]ExamQuestion, error) {
	if input.Count < 1 || input.Count > 100 {
		return nil, errors.New("auto_select count must be between 1 and 100")
	}
	rows, err := s.pool.Query(ctx, `SELECT id::text FROM questions WHERE status='active' AND($1='' OR category_id=NULLIF($1,'')::uuid)AND($2='' OR difficulty::text=$2)AND($3='' OR type::text=$3)AND($4 OR created_by=NULLIF($5,'')::uuid) ORDER BY random() LIMIT $6`, input.CategoryID, input.Difficulty, input.Type, all, actor, input.Count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ExamQuestion{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		items = append(items, ExamQuestion{QuestionID: id, Position: len(items) + 1, Points: 1})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(items) < input.Count {
		return nil, errors.New("not enough questions for auto_select composition: available " + strconv.Itoa(len(items)))
	}
	return items, nil
}
func (s *PostgresStore) Preview(ctx context.Context, id, actor string, all bool) (Preview, error) {
	exam, _, err := s.Get(ctx, id, actor, all)
	if err != nil {
		return Preview{}, err
	}
	rows, err := s.pool.Query(ctx, `SELECT q.id::text,q.stem,q.type::text,q.difficulty::text,q.category_id::text,eq.position,eq.points::float8 FROM exam_questions eq JOIN questions q ON q.id=eq.question_id WHERE eq.exam_id=$1 ORDER BY eq.position`, id)
	if err != nil {
		return Preview{}, err
	}
	defer rows.Close()
	preview := Preview{Exam: exam, Questions: []PreviewQuestion{}}
	for rows.Next() {
		var q PreviewQuestion
		if err := rows.Scan(&q.ID, &q.Stem, &q.Type, &q.Difficulty, &q.CategoryID, &q.Position, &q.Points); err != nil {
			return Preview{}, err
		}
		preview.Questions = append(preview.Questions, q)
	}
	return preview, rows.Err()
}
