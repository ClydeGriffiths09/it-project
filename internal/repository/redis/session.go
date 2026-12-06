package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	redisclient "github.com/redis/go-redis/v9"

	"project/internal/domain/errs"
)

func sessionKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "admin:session:" + hex.EncodeToString(sum[:])
}

func (r *RedisRepository) Create(ctx context.Context, token string, adminID int64, ttl time.Duration) error {
	if err := r.client.Set(ctx, sessionKey(token), adminID, ttl).Err(); err != nil {
		return fmt.Errorf("redis.Create.set: %w", err)
	}
	return nil
}

func (r *RedisRepository) GetAdminID(ctx context.Context, token string) (int64, error) {
	id, err := r.client.Get(ctx, sessionKey(token)).Int64()
	if errors.Is(err, redisclient.Nil) {
		return 0, fmt.Errorf("redis.GetAdminID.get: %w", errs.ErrNotFound)
	}
	if err != nil {
		return 0, fmt.Errorf("redis.GetAdminID.get: %w", err)
	}
	return id, nil
}

func (r *RedisRepository) Delete(ctx context.Context, token string) error {
	if err := r.client.Del(ctx, sessionKey(token)).Err(); err != nil {
		return fmt.Errorf("redis.Delete.del: %w", err)
	}
	return nil
}
