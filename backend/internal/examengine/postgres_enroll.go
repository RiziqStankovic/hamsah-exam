package examengine

import "context"

func (s *PostgresStore) Enroll(ctx context.Context, examID, user string) (CatalogExam, error) {
	_, err := s.pool.Exec(ctx, `WITH exam AS(
		SELECT id,price_cents FROM exams WHERE id=$1 AND status='published'
	), last_failed AS(
		SELECT submitted_at FROM exam_attempts WHERE exam_id=$1 AND participant_id=$2 AND status='submitted' AND passed IS FALSE ORDER BY submitted_at DESC NULLS LAST,started_at DESC LIMIT 1
	), desired AS(
		SELECT exam.id,
		CASE WHEN EXISTS(SELECT 1 FROM last_failed) THEN ((exam.price_cents + 1) / 2) ELSE exam.price_cents END AS amount_cents,
		CASE WHEN exam.price_cents=0 OR (EXISTS(SELECT 1 FROM last_failed) AND ((exam.price_cents + 1) / 2)=0) THEN 'free'::payment_status ELSE 'pending'::payment_status END AS payment_status
		FROM exam
	)
	INSERT INTO exam_enrollments(exam_id,participant_id,status,payment_status,amount_cents,payment_gateway,gateway_order_id,gateway_token,payment_redirect_url,paid_at,activated_at)
	SELECT id,$2,'active',payment_status,amount_cents,'','','','',CASE WHEN payment_status='free' THEN now() ELSE NULL END,CASE WHEN payment_status='free' THEN now() ELSE now() END FROM desired
	ON CONFLICT(exam_id,participant_id) DO UPDATE SET
		status='active',
		payment_status=CASE WHEN exam_enrollments.payment_status='paid' AND NOT EXISTS(SELECT 1 FROM last_failed WHERE exam_enrollments.activated_at<=last_failed.submitted_at) THEN exam_enrollments.payment_status ELSE EXCLUDED.payment_status END,
		amount_cents=CASE WHEN exam_enrollments.payment_status='paid' AND NOT EXISTS(SELECT 1 FROM last_failed WHERE exam_enrollments.activated_at<=last_failed.submitted_at) THEN exam_enrollments.amount_cents ELSE EXCLUDED.amount_cents END,
		payment_gateway=CASE WHEN exam_enrollments.payment_status='paid' AND NOT EXISTS(SELECT 1 FROM last_failed WHERE exam_enrollments.activated_at<=last_failed.submitted_at) THEN exam_enrollments.payment_gateway ELSE EXCLUDED.payment_gateway END,
		gateway_order_id=CASE WHEN exam_enrollments.payment_status='paid' AND NOT EXISTS(SELECT 1 FROM last_failed WHERE exam_enrollments.activated_at<=last_failed.submitted_at) THEN exam_enrollments.gateway_order_id ELSE EXCLUDED.gateway_order_id END,
		gateway_token=CASE WHEN exam_enrollments.payment_status='paid' AND NOT EXISTS(SELECT 1 FROM last_failed WHERE exam_enrollments.activated_at<=last_failed.submitted_at) THEN exam_enrollments.gateway_token ELSE EXCLUDED.gateway_token END,
		payment_redirect_url=CASE WHEN exam_enrollments.payment_status='paid' AND NOT EXISTS(SELECT 1 FROM last_failed WHERE exam_enrollments.activated_at<=last_failed.submitted_at) THEN exam_enrollments.payment_redirect_url ELSE EXCLUDED.payment_redirect_url END,
		paid_at=CASE WHEN EXCLUDED.payment_status='free' THEN now() ELSE exam_enrollments.paid_at END,
		activated_at=CASE WHEN EXCLUDED.payment_status='free' THEN now() ELSE exam_enrollments.activated_at END`, examID, user)
	if err != nil {
		return CatalogExam{}, err
	}
	return s.catalogByExam(ctx, examID, user)
}

func (s *PostgresStore) SetPendingGatewayPayment(ctx context.Context, examID, user, orderID, token, redirectURL string, amountCents int64) (CatalogExam, error) {
	_, err := s.pool.Exec(ctx, `INSERT INTO exam_enrollments(exam_id,participant_id,payment_status,amount_cents,payment_gateway,gateway_order_id,gateway_token,payment_redirect_url)
	SELECT id,$2,CASE WHEN $6::bigint=0 THEN 'free'::payment_status ELSE 'pending'::payment_status END,$6::bigint,CASE WHEN $6::bigint=0 THEN '' ELSE 'midtrans' END,CASE WHEN $6::bigint=0 THEN '' ELSE $3 END,CASE WHEN $6::bigint=0 THEN '' ELSE $4 END,CASE WHEN $6::bigint=0 THEN '' ELSE $5 END FROM exams WHERE id=$1 AND status='published'
	ON CONFLICT(exam_id,participant_id) DO UPDATE SET status='active',payment_status=EXCLUDED.payment_status,amount_cents=EXCLUDED.amount_cents,payment_gateway=EXCLUDED.payment_gateway,gateway_order_id=EXCLUDED.gateway_order_id,gateway_token=EXCLUDED.gateway_token,payment_redirect_url=EXCLUDED.payment_redirect_url`, examID, user, orderID, token, redirectURL, amountCents)
	if err != nil {
		return CatalogExam{}, err
	}
	return s.catalogByExam(ctx, examID, user)
}

func (s *PostgresStore) MarkPaidByGatewayOrderID(ctx context.Context, orderID string) (CatalogExam, error) {
	var examID, user string
	err := s.pool.QueryRow(ctx, `UPDATE exam_enrollments SET payment_status='paid',paid_at=COALESCE(paid_at,now()),activated_at=now(),status='active' WHERE gateway_order_id=$1 RETURNING exam_id::text,participant_id::text`, orderID).Scan(&examID, &user)
	if err != nil {
		return CatalogExam{}, err
	}
	return s.catalogByExam(ctx, examID, user)
}

func (s *PostgresStore) RejectPaymentByGatewayOrderID(ctx context.Context, orderID string) (CatalogExam, error) {
	var examID, user string
	err := s.pool.QueryRow(ctx, `UPDATE exam_enrollments SET payment_status='failed' WHERE gateway_order_id=$1 AND payment_status='pending' RETURNING exam_id::text,participant_id::text`, orderID).Scan(&examID, &user)
	if err != nil {
		return CatalogExam{}, err
	}
	return s.catalogByExam(ctx, examID, user)
}

func (s *PostgresStore) PaymentByGatewayOrderID(ctx context.Context, orderID string) (CatalogExam, error) {
	var examID, user string
	err := s.pool.QueryRow(ctx, `SELECT exam_id::text,participant_id::text FROM exam_enrollments WHERE gateway_order_id=$1`, orderID).Scan(&examID, &user)
	if err != nil {
		return CatalogExam{}, err
	}
	return s.catalogByExam(ctx, examID, user)
}

func (s *PostgresStore) catalogByExam(ctx context.Context, examID, user string) (CatalogExam, error) {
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
