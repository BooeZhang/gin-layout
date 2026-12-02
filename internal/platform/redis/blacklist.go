package redis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	redislib "github.com/redis/go-redis/v9"
)

const revokedPrefix = "auth:revoked:"

type Blacklist struct {
	client redislib.UniversalClient
}

func NewBlacklist(client redislib.UniversalClient) *Blacklist {
	return &Blacklist{client: client}
}

func (b *Blacklist) Exists(ctx context.Context, raw string) (bool, error) {
	n, err := b.client.Exists(ctx, revokedPrefix+hash(raw)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (b *Blacklist) Add(ctx context.Context, raw string, userID int64, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		return nil
	}
	return b.client.Set(ctx, revokedPrefix+hash(raw), strconv.FormatInt(userID, 10), ttl).Err()
}

func hash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
