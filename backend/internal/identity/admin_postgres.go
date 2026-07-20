package identity

import "context"

func (s *PostgresStore) AdminStats(ctx context.Context) (AdminStats, error) {
	var x AdminStats
	err := s.pool.QueryRow(ctx, `SELECT
	(SELECT count(*) FROM users WHERE role='participant'),
	(SELECT count(*) FROM users WHERE role='participant' AND status='active'),
	(SELECT count(*) FROM users WHERE role='participant' AND status='pending_verification'),
	(SELECT count(*) FROM users WHERE role='participant' AND status='suspended'),
	(SELECT count(DISTINCT participant_id) FROM exam_enrollments WHERE status='active'),
	(SELECT count(*) FROM users u WHERE u.role='participant' AND NOT EXISTS(SELECT 1 FROM exam_enrollments e WHERE e.participant_id=u.id AND e.status='active')),
	(SELECT count(*) FROM exam_enrollments WHERE status='active'),
	(SELECT count(*) FROM exams WHERE status='published'),
	(SELECT count(*) FROM exam_attempts WHERE status='in_progress'),
	(SELECT count(*) FROM exam_attempts WHERE status='submitted'),
	(SELECT count(*) FROM exam_attempts WHERE passed IS TRUE)`).Scan(&x.TotalParticipants, &x.ActiveParticipants, &x.PendingParticipants, &x.SuspendedParticipants, &x.EnrolledParticipants, &x.NotEnrolledParticipants, &x.ActiveEnrollments, &x.PublishedExams, &x.ActiveAttempts, &x.SubmittedAttempts, &x.PassedAttempts)
	return x, err
}

func (s *PostgresStore) RunningAttempts(ctx context.Context, limit int) ([]RunningAttempt, error) {
	rows, err := s.pool.Query(ctx, `SELECT a.id::text,e.id::text,COALESCE(NULLIF(e.title_id,''),NULLIF(e.title_en,''),e.title_ar),u.id::text,u.full_name,u.email,a.started_at::text,a.ends_at::text FROM exam_attempts a JOIN exams e ON e.id=a.exam_id JOIN users u ON u.id=a.participant_id WHERE a.status='in_progress' ORDER BY a.started_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []RunningAttempt{}
	for rows.Next() {
		var item RunningAttempt
		if err := rows.Scan(&item.AttemptID, &item.ExamID, &item.ExamTitle, &item.ParticipantID, &item.ParticipantName, &item.ParticipantEmail, &item.StartedAt, &item.EndsAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
