package questionbank

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct{ pool *pgxpool.Pool }

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore { return &PostgresStore{pool: pool} }

const categoryColumns = `id::text,parent_id::text,slug,name_ar,name_en,name_id,is_active,created_by::text,created_at,updated_at`

func scanCategory(row pgx.Row) (Category, error) {
	var value Category
	err := row.Scan(&value.ID, &value.ParentID, &value.Slug, &value.NameAR, &value.NameEN, &value.NameID, &value.IsActive, &value.CreatedBy, &value.CreatedAt, &value.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrNotFound
	}
	return value, err
}
func (s *PostgresStore) ListCategories(ctx context.Context, includeInactive bool) ([]Category, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+categoryColumns+` FROM question_categories WHERE is_active OR $1 ORDER BY name_ar`, includeInactive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Category{}
	for rows.Next() {
		item, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (s *PostgresStore) CreateCategory(ctx context.Context, input CategoryInput, actor string) (Category, error) {
	active := true
	if input.IsActive != nil {
		active = *input.IsActive
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Category{}, err
	}
	defer tx.Rollback(ctx)
	value, err := scanCategory(tx.QueryRow(ctx, `INSERT INTO question_categories(parent_id,slug,name_ar,name_en,name_id,is_active,created_by)VALUES($1,$2,$3,$4,$5,$6,$7)RETURNING `+categoryColumns, input.ParentID, input.Slug, input.NameAR, input.NameEN, input.NameID, active, actor))
	if err != nil {
		return value, translatePG(err)
	}
	if err := insertAudit(ctx, tx, "category", value.ID, "create", actor, nil, value); err != nil {
		return Category{}, err
	}
	return value, tx.Commit(ctx)
}
func (s *PostgresStore) UpdateCategory(ctx context.Context, id string, input CategoryInput, actor string) (Category, error) {
	active := true
	if input.IsActive != nil {
		active = *input.IsActive
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Category{}, err
	}
	defer tx.Rollback(ctx)
	before, err := scanCategory(tx.QueryRow(ctx, `SELECT `+categoryColumns+` FROM question_categories WHERE id=$1`, id))
	if err != nil {
		return Category{}, translatePG(err)
	}
	value, err := scanCategory(tx.QueryRow(ctx, `UPDATE question_categories SET parent_id=$2,slug=$3,name_ar=$4,name_en=$5,name_id=$6,is_active=$7,updated_at=now()WHERE id=$1 RETURNING `+categoryColumns, id, input.ParentID, input.Slug, input.NameAR, input.NameEN, input.NameID, active))
	if err != nil {
		return value, translatePG(err)
	}
	if err := insertAudit(ctx, tx, "category", value.ID, "update", actor, before, value); err != nil {
		return Category{}, err
	}
	return value, tx.Commit(ctx)
}

const questionColumns = `id::text,category_id::text,type::text,difficulty::text,status::text,language,stem,COALESCE(stem_image_url,''),explanation,weight::float8,options,created_by::text,updated_by::text,source_question_id::text,created_at,updated_at,archived_at`

func scanQuestion(row pgx.Row) (Question, error) {
	var value Question
	var raw []byte
	err := row.Scan(&value.ID, &value.CategoryID, &value.Type, &value.Difficulty, &value.Status, &value.Language, &value.Stem, &value.StemImageURL, &value.Explanation, &value.Weight, &raw, &value.CreatedBy, &value.UpdatedBy, &value.SourceQuestionID, &value.CreatedAt, &value.UpdatedAt, &value.ArchivedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Question{}, ErrNotFound
	}
	if err == nil {
		err = json.Unmarshal(raw, &value.Options)
	}
	return value, err
}
func (s *PostgresStore) CreateQuestion(ctx context.Context, input QuestionInput, actor string) (Question, error) {
	raw, _ := json.Marshal(input.Options)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Question{}, err
	}
	defer tx.Rollback(ctx)
	value, err := scanQuestion(tx.QueryRow(ctx, `INSERT INTO questions(category_id,type,difficulty,language,stem,stem_image_url,explanation,weight,options,created_by,updated_by)VALUES($1,$2,$3,$4,$5,NULLIF($6,''),$7,$8,$9,$10,$10)RETURNING `+questionColumns, input.CategoryID, input.Type, input.Difficulty, input.Language, input.Stem, input.StemImageURL, input.Explanation, input.Weight, raw, actor))
	if err != nil {
		return value, translatePG(err)
	}
	if err := insertAudit(ctx, tx, "question", value.ID, "create", actor, nil, value); err != nil {
		return Question{}, err
	}
	return value, tx.Commit(ctx)
}
func (s *PostgresStore) Question(ctx context.Context, id, actor string, all bool) (Question, error) {
	return scanQuestion(s.pool.QueryRow(ctx, `SELECT `+questionColumns+` FROM questions WHERE id=$1 AND ($3 OR created_by=$2)`, id, actor, all))
}
func (s *PostgresStore) ListQuestions(ctx context.Context, f Filter) (Page, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+questionColumns+`,count(*)OVER() FROM questions WHERE ($1='' OR stem ILIKE '%'||$1||'%')AND($2='' OR category_id=NULLIF($2,'')::uuid)AND($3='' OR type::text=$3)AND($4='' OR difficulty::text=$4)AND($5='' OR status::text=$5)AND($6='' OR language=$6)AND($7='' OR created_by=NULLIF($7,'')::uuid)ORDER BY created_at DESC LIMIT $8 OFFSET $9`, f.Search, f.CategoryID, f.Type, f.Difficulty, f.Status, f.Language, f.CreatedBy, f.Limit, f.Offset)
	if err != nil {
		return Page{}, err
	}
	defer rows.Close()
	page := Page{Items: []Question{}, Limit: f.Limit, Offset: f.Offset}
	for rows.Next() {
		var item Question
		var raw []byte
		if err := rows.Scan(&item.ID, &item.CategoryID, &item.Type, &item.Difficulty, &item.Status, &item.Language, &item.Stem, &item.StemImageURL, &item.Explanation, &item.Weight, &raw, &item.CreatedBy, &item.UpdatedBy, &item.SourceQuestionID, &item.CreatedAt, &item.UpdatedAt, &item.ArchivedAt, &page.Total); err != nil {
			return Page{}, err
		}
		if err = json.Unmarshal(raw, &item.Options); err != nil {
			return Page{}, err
		}
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}
func (s *PostgresStore) UpdateQuestion(ctx context.Context, id string, input QuestionInput, actor string, all bool) (Question, error) {
	raw, _ := json.Marshal(input.Options)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Question{}, err
	}
	defer tx.Rollback(ctx)
	before, err := scanQuestion(tx.QueryRow(ctx, `SELECT `+questionColumns+` FROM questions WHERE id=$1 AND($3 OR created_by=$2)`, id, actor, all))
	if err != nil {
		return Question{}, translatePG(err)
	}
	value, err := scanQuestion(tx.QueryRow(ctx, `UPDATE questions SET category_id=$2,type=$3,difficulty=$4,language=$5,stem=$6,stem_image_url=NULLIF($7,''),explanation=$8,weight=$9,options=$10,updated_by=$11,updated_at=now()WHERE id=$1 AND($12 OR created_by=$11)RETURNING `+questionColumns, id, input.CategoryID, input.Type, input.Difficulty, input.Language, input.Stem, input.StemImageURL, input.Explanation, input.Weight, raw, actor, all))
	if err != nil {
		return value, translatePG(err)
	}
	if err := insertAudit(ctx, tx, "question", value.ID, "update", actor, before, value); err != nil {
		return Question{}, err
	}
	return value, tx.Commit(ctx)
}
func (s *PostgresStore) ArchiveQuestion(ctx context.Context, id, actor string, all bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	before, err := scanQuestion(tx.QueryRow(ctx, `SELECT `+questionColumns+` FROM questions WHERE id=$1 AND($3 OR created_by=$2)`, id, actor, all))
	if err != nil {
		return translatePG(err)
	}
	after, err := scanQuestion(tx.QueryRow(ctx, `UPDATE questions SET status='archived',archived_at=now(),updated_by=$2,updated_at=now()WHERE id=$1 AND($3 OR created_by=$2) RETURNING `+questionColumns, id, actor, all))
	if err != nil {
		return translatePG(err)
	}
	if err := insertAudit(ctx, tx, "question", id, "archive", actor, before, after); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *PostgresStore) UnarchiveQuestion(ctx context.Context, id, actor string, all bool) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	before, err := scanQuestion(tx.QueryRow(ctx, `SELECT `+questionColumns+` FROM questions WHERE id=$1 AND($3 OR created_by=$2)`, id, actor, all))
	if err != nil {
		return translatePG(err)
	}
	after, err := scanQuestion(tx.QueryRow(ctx, `UPDATE questions SET status='active',archived_at=NULL,updated_by=$2,updated_at=now()WHERE id=$1 AND($3 OR created_by=$2) RETURNING `+questionColumns, id, actor, all))
	if err != nil {
		return translatePG(err)
	}
	if err := insertAudit(ctx, tx, "question", id, "unarchive", actor, before, after); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
func (s *PostgresStore) DuplicateQuestion(ctx context.Context, id, actor string, all bool) (Question, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Question{}, err
	}
	defer tx.Rollback(ctx)
	before, err := scanQuestion(tx.QueryRow(ctx, `SELECT `+questionColumns+` FROM questions WHERE id=$1 AND($3 OR created_by=$2)`, id, actor, all))
	if err != nil {
		return Question{}, translatePG(err)
	}
	value, err := scanQuestion(tx.QueryRow(ctx, `INSERT INTO questions(category_id,type,difficulty,status,language,stem,stem_image_url,explanation,weight,options,created_by,updated_by,source_question_id)SELECT category_id,type,difficulty,'active',language,stem,stem_image_url,explanation,weight,options,$2,$2,id FROM questions WHERE id=$1 AND($3 OR created_by=$2)RETURNING `+questionColumns, id, actor, all))
	if err != nil {
		return value, translatePG(err)
	}
	if err := insertAudit(ctx, tx, "question", value.ID, "duplicate", actor, before, value); err != nil {
		return Question{}, err
	}
	return value, tx.Commit(ctx)
}
func (s *PostgresStore) AuditLogs(ctx context.Context, f AuditFilter) ([]AuditLog, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text,entity_type,entity_id::text,action,COALESCE(actor_id::text,''),COALESCE(before_data,'null'::jsonb),COALESCE(after_data,'null'::jsonb),created_at FROM question_audit_logs WHERE ($1='' OR entity_type=$1)AND($2='' OR entity_id=NULLIF($2,'')::uuid) ORDER BY created_at DESC LIMIT $3`, f.EntityType, f.EntityID, f.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []AuditLog{}
	for rows.Next() {
		var item AuditLog
		if err := rows.Scan(&item.ID, &item.EntityType, &item.EntityID, &item.Action, &item.ActorID, &item.BeforeData, &item.AfterData, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func insertAudit(ctx context.Context, tx pgx.Tx, entityType, entityID, action, actor string, before, after any) error {
	beforeRaw, err := json.Marshal(before)
	if err != nil {
		return err
	}
	afterRaw, err := json.Marshal(after)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO question_audit_logs(entity_type,entity_id,action,actor_id,before_data,after_data)VALUES($1,$2,$3,$4,NULLIF($5,'null')::jsonb,NULLIF($6,'null')::jsonb)`, entityType, entityID, action, actor, string(beforeRaw), string(afterRaw))
	return err
}
func translatePG(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == "23505" {
			return ErrConflict
		}
		if pgErr.Code == "23503" {
			return ErrNotFound
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
