package examengine

import "context"

func (s *PostgresStore) Enroll(ctx context.Context, examID, user string) (CatalogExam, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO exam_enrollments(exam_id,participant_id,payment_status,amount_cents) SELECT id,$2,CASE WHEN price_cents=0 THEN 'free'::payment_status ELSE 'paid'::payment_status END,price_cents FROM exams WHERE id=$1 AND status='published' ON CONFLICT(exam_id,participant_id) DO UPDATE SET status='active',payment_status=EXCLUDED.payment_status,amount_cents=EXCLUDED.amount_cents,activated_at=now()`, examID, user)
	if err != nil {
		return CatalogExam{}, err
	}
	rows, err := s.pool.Query(ctx, `SELECT `+catalogSelect+` FROM exams e LEFT JOIN exam_enrollments en ON en.exam_id=e.id AND en.participant_id=$2 AND en.status='active' LEFT JOIN LATERAL(SELECT id,status,score,passed,submitted_at FROM exam_attempts WHERE exam_id=e.id AND participant_id=$2 ORDER BY started_at DESC LIMIT 1)last_a ON true LEFT JOIN LATERAL(SELECT id,status FROM exam_attempts WHERE exam_id=e.id AND participant_id=$2 AND status='in_progress' ORDER BY started_at DESC LIMIT 1)active_a ON true WHERE e.id=$1`, examID, user)
	if err != nil {
		return CatalogExam{}, err
	}
	page, err := scanCatalog(rows, 1, 0)
	if err != nil || len(page.Items) == 0 {
		return CatalogExam{}, err
	}
	return page.Items[0], nil
}
