package examengine

import "context"

const catalogSelect = `e.id::text,e.title_ar,e.title_en,e.title_id,e.description,e.cover_image_url,e.duration_minutes,e.passing_grade::float8,e.price_cents,e.participant_quota,e.mode::text,e.scheduled_start_at,e.scheduled_end_at,(SELECT count(*) FROM exam_questions q WHERE q.exam_id=e.id)::int,(en.id IS NOT NULL),en.status::text,en.payment_status::text,CASE WHEN en.id IS NULL THEN false WHEN e.mode='scheduled' AND now()<e.scheduled_start_at THEN false WHEN e.mode='scheduled' AND now()>e.scheduled_end_at THEN false ELSE true END,CASE WHEN en.id IS NULL THEN 'not_enrolled' WHEN e.mode='scheduled' AND now()<e.scheduled_start_at THEN 'not_started' WHEN e.mode='scheduled' AND now()>e.scheduled_end_at THEN 'ended' ELSE '' END,a.id::text,count(*)OVER()`
const publicCatalogSelect = `e.id::text,e.title_ar,e.title_en,e.title_id,e.description,e.cover_image_url,e.duration_minutes,e.passing_grade::float8,e.price_cents,e.participant_quota,e.mode::text,e.scheduled_start_at,e.scheduled_end_at,(SELECT count(*) FROM exam_questions q WHERE q.exam_id=e.id)::int,false,NULL::text,NULL::text,false,'not_enrolled',NULL::text,count(*)OVER()`

func (s *PostgresStore) PublicCatalog(ctx context.Context, search string, limit, offset int) (CatalogPage, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+publicCatalogSelect+` FROM exams e WHERE e.status='published' AND($1='' OR e.title_ar ILIKE '%'||$1||'%' OR e.title_en ILIKE '%'||$1||'%' OR e.title_id ILIKE '%'||$1||'%') ORDER BY e.created_at DESC LIMIT $2 OFFSET $3`, search, limit, offset)
	if err != nil {
		return CatalogPage{}, err
	}
	return scanCatalog(rows, limit, offset)
}
func (s *PostgresStore) Catalog(ctx context.Context, user string, limit, offset int) (CatalogPage, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+catalogSelect+` FROM exams e LEFT JOIN exam_enrollments en ON en.exam_id=e.id AND en.participant_id=$1 AND en.status='active' LEFT JOIN LATERAL(SELECT id FROM exam_attempts WHERE exam_id=e.id AND participant_id=$1 ORDER BY started_at DESC LIMIT 1)a ON true WHERE e.status='published' ORDER BY e.created_at DESC LIMIT $2 OFFSET $3`, user, limit, offset)
	if err != nil {
		return CatalogPage{}, err
	}
	return scanCatalog(rows, limit, offset)
}
