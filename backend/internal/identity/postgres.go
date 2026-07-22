package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct{ pool *pgxpool.Pool }

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore { return &PostgresStore{pool: pool} }

const userColumns = `id::text, email, password_hash, full_name, role::text, status::text, preferred_locale, COALESCE(phone_number,''), COALESCE(gender,''), birth_date, COALESCE(address,''), email_verified_at, created_at`

func scanUser(row pgx.Row) (User, error) {
	var user User
	var birthDate sql.NullTime
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FullName, &user.Role, &user.Status, &user.PreferredLocale, &user.PhoneNumber, &user.Gender, &birthDate, &user.Address, &user.EmailVerifiedAt, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if birthDate.Valid {
		user.BirthDate = &birthDate.Time
	}
	return user, err
}

func (s *PostgresStore) CreateUser(ctx context.Context, email, passwordHash, fullName, locale string, profile RegistrationProfile) (User, error) {
	user, err := scanUser(s.pool.QueryRow(ctx, `INSERT INTO users (email,password_hash,full_name,preferred_locale,phone_number,gender,birth_date,address) VALUES ($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''),NULLIF($7,'')::date,NULLIF($8,'')) RETURNING `+userColumns, email, passwordHash, fullName, locale, profile.PhoneNumber, profile.Gender, profile.BirthDate, profile.Address))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, ErrEmailExists
	}
	return user, err
}
func (s *PostgresStore) UserByEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE email=$1`, email))
}
func (s *PostgresStore) UserByID(ctx context.Context, id string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `SELECT `+userColumns+` FROM users WHERE id=$1`, id))
}

func (s *PostgresStore) UpdateProfile(ctx context.Context, id string, input ProfileInput) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `UPDATE users SET full_name=$2, phone_number=NULLIF($3,''), gender=NULLIF($4,''), birth_date=NULLIF($5,'')::date, address=NULLIF($6,''), updated_at=now() WHERE id=$1 RETURNING `+userColumns, id, input.FullName, input.PhoneNumber, input.Gender, input.BirthDate, input.Address))
}

func (s *PostgresStore) ListParticipants(ctx context.Context, filter ParticipantFilter) (ParticipantPage, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+userColumns+`,(SELECT count(*) FROM exam_enrollments ee WHERE ee.participant_id=u.id)::int,(SELECT count(*) FROM exam_attempts ea WHERE ea.participant_id=u.id)::int,(SELECT max(ea.started_at) FROM exam_attempts ea WHERE ea.participant_id=u.id),count(*)OVER() FROM users u WHERE u.role='participant' AND($1='' OR u.full_name ILIKE '%'||$1||'%' OR u.email ILIKE '%'||$1||'%') AND($2='' OR u.status::text=$2) ORDER BY u.created_at DESC LIMIT $3 OFFSET $4`, filter.Search, filter.Status, filter.Limit, filter.Offset)
	if err != nil {
		return ParticipantPage{}, err
	}
	defer rows.Close()
	page := ParticipantPage{Items: []ParticipantSummary{}, Limit: filter.Limit, Offset: filter.Offset}
	for rows.Next() {
		var item ParticipantSummary
		var birthDate sql.NullTime
		if err := rows.Scan(&item.ID, &item.Email, &item.PasswordHash, &item.FullName, &item.Role, &item.Status, &item.PreferredLocale, &item.PhoneNumber, &item.Gender, &birthDate, &item.Address, &item.EmailVerifiedAt, &item.CreatedAt, &item.EnrollmentCount, &item.AttemptCount, &item.LastAttemptAt, &page.Total); err != nil {
			return page, err
		}
		if birthDate.Valid {
			item.BirthDate = &birthDate.Time
		}
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}

func (s *PostgresStore) ParticipantByID(ctx context.Context, id string) (ParticipantDetail, error) {
	var item ParticipantDetail
	var birthDate sql.NullTime
	err := s.pool.QueryRow(ctx, `SELECT `+userColumns+`,(SELECT count(*) FROM exam_enrollments ee WHERE ee.participant_id=u.id)::int,(SELECT count(*) FROM exam_attempts ea WHERE ea.participant_id=u.id)::int,(SELECT max(ea.started_at) FROM exam_attempts ea WHERE ea.participant_id=u.id),(SELECT count(*) FROM exam_enrollments ee WHERE ee.participant_id=u.id AND ee.status='active')::int,(SELECT count(*) FROM exam_attempts ea WHERE ea.participant_id=u.id AND ea.passed IS TRUE)::int FROM users u WHERE u.id=$1 AND u.role='participant'`, id).Scan(&item.ID, &item.Email, &item.PasswordHash, &item.FullName, &item.Role, &item.Status, &item.PreferredLocale, &item.PhoneNumber, &item.Gender, &birthDate, &item.Address, &item.EmailVerifiedAt, &item.CreatedAt, &item.EnrollmentCount, &item.AttemptCount, &item.LastAttemptAt, &item.ActiveEnrollmentCount, &item.PassedAttemptCount)
	if birthDate.Valid {
		item.BirthDate = &birthDate.Time
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ParticipantDetail{}, ErrNotFound
	}
	return item, err
}

func (s *PostgresStore) UpdateUserStatus(ctx context.Context, id, status string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `UPDATE users SET status=$2::user_status, email_verified_at=CASE WHEN $2::user_status='active' THEN COALESCE(email_verified_at,now()) ELSE email_verified_at END, updated_at=now() WHERE id=$1 AND role='participant' RETURNING `+userColumns, id, status))
}

func (s *PostgresStore) ListTeachers(ctx context.Context, filter ParticipantFilter) (ParticipantPage, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+userColumns+`,(SELECT count(*) FROM exams e WHERE e.created_by=u.id)::int,(SELECT count(*) FROM questions q WHERE q.created_by=u.id)::int,NULL::timestamptz,count(*)OVER() FROM users u WHERE u.role='teacher' AND($1='' OR u.full_name ILIKE '%'||$1||'%' OR u.email ILIKE '%'||$1||'%') AND($2='' OR u.status::text=$2) ORDER BY u.created_at DESC LIMIT $3 OFFSET $4`, filter.Search, filter.Status, filter.Limit, filter.Offset)
	if err != nil {
		return ParticipantPage{}, err
	}
	defer rows.Close()
	page := ParticipantPage{Items: []ParticipantSummary{}, Limit: filter.Limit, Offset: filter.Offset}
	for rows.Next() {
		var item ParticipantSummary
		var birthDate sql.NullTime
		if err := rows.Scan(&item.ID, &item.Email, &item.PasswordHash, &item.FullName, &item.Role, &item.Status, &item.PreferredLocale, &item.PhoneNumber, &item.Gender, &birthDate, &item.Address, &item.EmailVerifiedAt, &item.CreatedAt, &item.EnrollmentCount, &item.AttemptCount, &item.LastAttemptAt, &page.Total); err != nil {
			return page, err
		}
		if birthDate.Valid {
			item.BirthDate = &birthDate.Time
		}
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}
func (s *PostgresStore) CreateTeacher(ctx context.Context, email, passwordHash, fullName, locale string) (User, error) {
	user, err := scanUser(s.pool.QueryRow(ctx, `INSERT INTO users (email,password_hash,full_name,preferred_locale,role,status,email_verified_at) VALUES ($1,$2,$3,$4,'teacher','active',now()) RETURNING `+userColumns, email, passwordHash, fullName, locale))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, ErrEmailExists
	}
	return user, err
}
func (s *PostgresStore) UpdateTeacherStatus(ctx context.Context, id, status string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `UPDATE users SET status=$2::user_status, email_verified_at=CASE WHEN $2::user_status='active' THEN COALESCE(email_verified_at,now()) ELSE email_verified_at END, updated_at=now() WHERE id=$1 AND role='teacher' RETURNING `+userColumns, id, status))
}
func (s *PostgresStore) VerifyEmail(ctx context.Context, id string) (User, error) {
	return scanUser(s.pool.QueryRow(ctx, `UPDATE users SET status='active', email_verified_at=COALESCE(email_verified_at,now()), updated_at=now() WHERE id=$1 RETURNING `+userColumns, id))
}
func (s *PostgresStore) UpdatePassword(ctx context.Context, id, passwordHash string) error {
	command, err := s.pool.Exec(ctx, `UPDATE users SET password_hash=$2,updated_at=now() WHERE id=$1`, id, passwordHash)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}
func (s *PostgresStore) CreateRefreshToken(ctx context.Context, id, userID, tokenHash string, expiresAt time.Time, userAgent, ip string) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO refresh_tokens(id,user_id,token_hash,expires_at,user_agent,ip_address) VALUES($1,$2,$3,$4,$5,NULLIF($6,'')::inet)`, id, userID, tokenHash, expiresAt, userAgent, ip)
	return err
}
func (s *PostgresStore) RotateRefreshToken(ctx context.Context, oldID, newID, userID, tokenHash string, expiresAt time.Time, userAgent, ip string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `INSERT INTO refresh_tokens(id,user_id,token_hash,expires_at,user_agent,ip_address) VALUES($1,$2,$3,$4,$5,NULLIF($6,'')::inet)`, newID, userID, tokenHash, expiresAt, userAgent, ip)
	if err != nil {
		return err
	}
	command, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=now(),replaced_by=$2 WHERE id=$1 AND user_id=$3 AND revoked_at IS NULL AND expires_at>now()`, oldID, newID, userID)
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return ErrInvalidToken
	}
	return tx.Commit(ctx)
}
func (s *PostgresStore) RefreshToken(ctx context.Context, tokenHash string) (id, userID string, expiresAt time.Time, revokedAt *time.Time, err error) {
	err = s.pool.QueryRow(ctx, `SELECT id::text,user_id::text,expires_at,revoked_at FROM refresh_tokens WHERE token_hash=$1`, tokenHash).Scan(&id, &userID, &expiresAt, &revokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrInvalidToken
	}
	return
}
func (s *PostgresStore) RevokeRefreshToken(ctx context.Context, id, replacedBy string) error {
	_, err := s.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=COALESCE(revoked_at,now()), replaced_by=NULLIF($2,'')::uuid WHERE id=$1`, id, replacedBy)
	return err
}
func (s *PostgresStore) RevokeAllUserTokens(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=COALESCE(revoked_at,now()) WHERE user_id=$1`, userID)
	return err
}
