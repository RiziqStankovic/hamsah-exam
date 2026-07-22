package identity

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOTPStore struct{ pool *pgxpool.Pool }

func NewPostgresOTPStore(pool *pgxpool.Pool) *PostgresOTPStore { return &PostgresOTPStore{pool: pool} }

func (s *PostgresOTPStore) Put(ctx context.Context, purpose, userID, codeHash string, ttl time.Duration, maxAttempts int) error {
	command, err := s.pool.Exec(ctx, `INSERT INTO auth_otps(purpose,user_id,code_hash,max_attempts,expires_at)VALUES($1,$2,$3,$4,$5) ON CONFLICT(purpose,user_id)DO UPDATE SET code_hash=EXCLUDED.code_hash,attempts=0,max_attempts=EXCLUDED.max_attempts,expires_at=EXCLUDED.expires_at,last_sent_at=now(),locked_until=NULL WHERE (auth_otps.locked_until IS NULL OR auth_otps.locked_until<=now()) AND auth_otps.last_sent_at<=now()-interval '1 minute'`, purpose, userID, codeHash, maxAttempts, time.Now().UTC().Add(ttl))
	if err != nil {
		return err
	}
	if command.RowsAffected() != 1 {
		return ErrOTPRateLimited
	}
	return nil
}
func (s *PostgresOTPStore) Consume(ctx context.Context, purpose, userID, codeHash string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var expected string
	var attempts, maxAttempts int
	var expiresAt time.Time
	var lockedUntil *time.Time
	err = tx.QueryRow(ctx, `SELECT code_hash,attempts,max_attempts,expires_at,locked_until FROM auth_otps WHERE purpose=$1 AND user_id=$2 FOR UPDATE`, purpose, userID).Scan(&expected, &attempts, &maxAttempts, &expiresAt, &lockedUntil)
	if errors.Is(err, pgx.ErrNoRows) || time.Now().After(expiresAt) {
		if err == nil {
			_, _ = tx.Exec(ctx, `DELETE FROM auth_otps WHERE purpose=$1 AND user_id=$2`, purpose, userID)
			_ = tx.Commit(ctx)
		}
		return ErrInvalidOTP
	}
	if err != nil {
		return err
	}
	if lockedUntil != nil && time.Now().Before(*lockedUntil) {
		return ErrOTPAttemptsExceeded
	}
	attempts++
	if expected != codeHash {
		if attempts >= maxAttempts {
			_, err = tx.Exec(ctx, `UPDATE auth_otps SET attempts=$3, locked_until=now()+interval '1 hour' WHERE purpose=$1 AND user_id=$2`, purpose, userID, attempts)
			if err != nil {
				return err
			}
			if err = tx.Commit(ctx); err != nil {
				return err
			}
			return ErrOTPAttemptsExceeded
		}
		_, err = tx.Exec(ctx, `UPDATE auth_otps SET attempts=$3 WHERE purpose=$1 AND user_id=$2`, purpose, userID, attempts)
		if err != nil {
			return err
		}
		if err = tx.Commit(ctx); err != nil {
			return err
		}
		return ErrInvalidOTP
	}
	_, err = tx.Exec(ctx, `DELETE FROM auth_otps WHERE purpose=$1 AND user_id=$2`, purpose, userID)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

var _ OTPStore = (*PostgresOTPStore)(nil)
