package examengine

import "context"

func (s *PostgresStore) History(ctx context.Context, user string) ([]AttemptHistory, error) {
	rows, err := s.pool.Query(ctx, `SELECT a.id::text,a.exam_id::text,e.title_ar,e.title_en,e.title_id,a.status::text,a.started_at,a.ends_at,a.submitted_at,a.score::float8,a.passed,row_number() OVER(PARTITION BY a.exam_id ORDER BY a.started_at)::int,e.duration_minutes FROM exam_attempts a JOIN exams e ON e.id=a.exam_id WHERE a.participant_id=$1 ORDER BY a.started_at DESC`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []AttemptHistory{}
	for rows.Next() {
		var item AttemptHistory
		if err := rows.Scan(&item.ID, &item.ExamID, &item.TitleAR, &item.TitleEN, &item.TitleID, &item.Status, &item.StartedAt, &item.EndsAt, &item.SubmittedAt, &item.Score, &item.Passed, &item.AttemptNumber, &item.DurationMinutes); err != nil {
			return items, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
