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

func (s *PostgresStore) ExamReports(ctx context.Context, viewerID string, viewerRole Role) ([]ExamReportRow, error) {
	rows, err := s.pool.Query(ctx, `SELECT a.id::text,e.id::text,COALESCE(NULLIF(e.title_id,''),NULLIF(e.title_en,''),e.title_ar),p.id::text,p.full_name,p.email,row_number() OVER(PARTITION BY a.exam_id,a.participant_id ORDER BY a.started_at)::int,a.status::text,a.started_at::text,a.ends_at::text,a.submitted_at::text,a.score::float8,a.passed,COALESCE(en.payment_status::text,'-'),COALESCE(en.amount_cents,0),creator.id::text,creator.full_name FROM exam_attempts a JOIN exams e ON e.id=a.exam_id JOIN users p ON p.id=a.participant_id JOIN users creator ON creator.id=e.created_by LEFT JOIN exam_enrollments en ON en.exam_id=e.id AND en.participant_id=a.participant_id WHERE ($2 <> 'teacher' OR e.created_by=$1) ORDER BY a.started_at DESC`, viewerID, string(viewerRole))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []ExamReportRow{}
	for rows.Next() {
		var item ExamReportRow
		if err := rows.Scan(&item.AttemptID, &item.ExamID, &item.ExamTitle, &item.ParticipantID, &item.ParticipantName, &item.ParticipantEmail, &item.AttemptNumber, &item.Status, &item.StartedAt, &item.EndsAt, &item.SubmittedAt, &item.Score, &item.Passed, &item.PaymentStatus, &item.AmountCents, &item.CreatedByID, &item.CreatedByName); err != nil {
			return items, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
