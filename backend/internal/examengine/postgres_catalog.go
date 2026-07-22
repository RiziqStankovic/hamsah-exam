package examengine

import "context"

const catalogSelect = `e.id::text,en.id::text,NULLIF(en.gateway_order_id,'')::text,NULLIF(en.gateway_token,'')::text,NULLIF(en.payment_redirect_url,'')::text,e.title_ar,e.title_en,e.title_id,e.description,e.cover_image_url,e.duration_minutes,e.passing_grade::float8,e.price_cents,COALESCE(en.amount_cents,e.price_cents),e.participant_quota,e.mode::text,e.scheduled_start_at,e.scheduled_end_at,e.violation_flag_threshold,(SELECT count(*) FROM exam_questions q WHERE q.exam_id=e.id)::int,(en.id IS NOT NULL),en.status::text,en.payment_status::text,CASE WHEN en.id IS NULL THEN false WHEN en.payment_status::text NOT IN('paid','free') THEN false WHEN e.mode='scheduled' AND now()<e.scheduled_start_at THEN false WHEN e.mode='scheduled' AND now()>e.scheduled_end_at THEN false WHEN COALESCE(last_a.status::text,'')='submitted' AND COALESCE(last_a.passed,false)=true THEN false WHEN COALESCE(last_a.status::text,'')='submitted' AND COALESCE(last_a.passed,false)=false AND en.activated_at<=last_a.submitted_at THEN false ELSE true END,CASE WHEN en.id IS NULL THEN 'not_enrolled' WHEN en.payment_status::text='pending' THEN 'payment_pending' WHEN en.payment_status::text='failed' THEN 'payment_failed' WHEN e.mode='scheduled' AND now()<e.scheduled_start_at THEN 'not_started' WHEN e.mode='scheduled' AND now()>e.scheduled_end_at THEN 'ended' WHEN COALESCE(last_a.status::text,'')='submitted' AND COALESCE(last_a.passed,false)=true THEN 'passed' WHEN COALESCE(last_a.status::text,'')='submitted' AND COALESCE(last_a.passed,false)=false AND en.activated_at<=last_a.submitted_at THEN 'retake_payment_required' ELSE '' END,COALESCE(active_a.id,last_a.id)::text,COALESCE(active_a.status,last_a.status)::text,last_a.score::float8,last_a.passed,(SELECT count(*) FROM exam_attempts aa WHERE aa.exam_id=e.id AND aa.participant_id=$1)::int,count(*)OVER()`
const publicCatalogSelect = `e.id::text,NULL::text,NULL::text,NULL::text,NULL::text,e.title_ar,e.title_en,e.title_id,e.description,e.cover_image_url,e.duration_minutes,e.passing_grade::float8,e.price_cents,e.price_cents,e.participant_quota,e.mode::text,e.scheduled_start_at,e.scheduled_end_at,e.violation_flag_threshold,(SELECT count(*) FROM exam_questions q WHERE q.exam_id=e.id)::int,false,NULL::text,NULL::text,false,'not_enrolled',NULL::text,NULL::text,NULL::float8,NULL::boolean,0,count(*)OVER()`

func (s *PostgresStore) PublicCatalog(ctx context.Context, search string, limit, offset int) (CatalogPage, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+publicCatalogSelect+` FROM exams e WHERE e.status='published' AND($1='' OR e.title_ar ILIKE '%'||$1||'%' OR e.title_en ILIKE '%'||$1||'%' OR e.title_id ILIKE '%'||$1||'%') ORDER BY e.created_at DESC LIMIT $2 OFFSET $3`, search, limit, offset)
	if err != nil {
		return CatalogPage{}, err
	}
	return scanCatalog(rows, limit, offset)
}
func (s *PostgresStore) Catalog(ctx context.Context, user string, limit, offset int) (CatalogPage, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+catalogSelect+` FROM exams e LEFT JOIN exam_enrollments en ON en.exam_id=e.id AND en.participant_id=$1 AND en.status='active' LEFT JOIN LATERAL(SELECT id,status,score,passed,submitted_at FROM exam_attempts WHERE exam_id=e.id AND participant_id=$1 ORDER BY started_at DESC LIMIT 1)last_a ON true LEFT JOIN LATERAL(SELECT id,status FROM exam_attempts WHERE exam_id=e.id AND participant_id=$1 AND status='in_progress' ORDER BY started_at DESC LIMIT 1)active_a ON true WHERE e.status='published' ORDER BY e.created_at DESC LIMIT $2 OFFSET $3`, user, limit, offset)
	if err != nil {
		return CatalogPage{}, err
	}
	return scanCatalog(rows, limit, offset)
}
