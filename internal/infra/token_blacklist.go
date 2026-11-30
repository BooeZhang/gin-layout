package infra

import (
	"context"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

const revokedTokenKeyPrefix = "auth:revoked:"

// RedisTokenBlacklist 使用 Redis TTL 保存已吊销令牌，随令牌过期自动清理。
type RedisTokenBlacklist struct {
	client redis.UniversalClient
}

func NewRedisTokenBlacklist(client redis.UniversalClient) *RedisTokenBlacklist {
	return &RedisTokenBlacklist{client: client}
}

func (b *RedisTokenBlacklist) Exists(ctx context.Context, tokenHash string) (bool, error) {
	n, err := b.client.Exists(ctx, revokedTokenKeyPrefix+tokenHash).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (b *RedisTokenBlacklist) Add(ctx context.Context, tokenHash string, userID int64, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil
	}
	return b.client.Set(ctx, revokedTokenKeyPrefix+tokenHash, strconv.FormatInt(userID, 10), ttl).Err()
}
