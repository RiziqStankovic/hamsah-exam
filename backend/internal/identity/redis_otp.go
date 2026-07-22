package identity

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisOTPStore struct{ client *redis.Client }

func NewRedisOTPStore(client *redis.Client) *RedisOTPStore { return &RedisOTPStore{client: client} }
func otpKey(purpose, userID string) string                 { return "auth:otp:" + purpose + ":" + userID }

func (s *RedisOTPStore) Put(ctx context.Context, purpose, userID, codeHash string, ttl time.Duration, maxAttempts int) error {
	key := otpKey(purpose, userID)
	locked, err := s.client.Exists(ctx, key+":locked").Result()
	if err != nil {
		return err
	}
	if locked > 0 {
		return ErrOTPRateLimited
	}
	allowed, err := s.client.SetNX(ctx, key+":cooldown", "1", time.Minute).Result()
	if err != nil {
		return err
	}
	if !allowed {
		return ErrOTPRateLimited
	}
	pipe := s.client.TxPipeline()
	pipe.HSet(ctx, key, "hash", codeHash, "attempts", 0, "max_attempts", maxAttempts)
	pipe.Expire(ctx, key, ttl)
	_, err = pipe.Exec(ctx)
	return err
}

var consumeOTPScript = redis.NewScript(`
	local hash = redis.call('HGET', KEYS[1], 'hash')
	if not hash then return -1 end
	if redis.call('EXISTS', KEYS[2]) == 1 then return -2 end
	local attempts = tonumber(redis.call('HINCRBY', KEYS[1], 'attempts', 1))
	local maximum = tonumber(redis.call('HGET', KEYS[1], 'max_attempts'))
	if hash ~= ARGV[1] then
		if attempts >= maximum then redis.call('SET', KEYS[2], '1', 'EX', 3600); return -2 end
		return 0
	end
	redis.call('DEL', KEYS[1]); redis.call('DEL', KEYS[2]); return 1
	`)

func (s *RedisOTPStore) Consume(ctx context.Context, purpose, userID, codeHash string) error {
	result, err := consumeOTPScript.Run(ctx, s.client, []string{otpKey(purpose, userID), otpKey(purpose, userID) + ":locked"}, codeHash).Int()
	if err != nil {
		return fmt.Errorf("consume otp: %w", err)
	}
	switch result {
	case 1:
		return nil
	case -2:
		return ErrOTPAttemptsExceeded
	default:
		return ErrInvalidOTP
	}
}

var _ OTPStore = (*RedisOTPStore)(nil)
