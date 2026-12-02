package auth

import (
	"context"
	"sync"
	"time"
)

// MemoryBlacklist 是单实例开发的兜底实现；生产多副本请配置 Redis。
type MemoryBlacklist struct {
	mu      sync.Mutex
	entries map[string]time.Time
}

func NewMemoryBlacklist() *MemoryBlacklist {
	return &MemoryBlacklist{entries: make(map[string]time.Time)}
}

func (b *MemoryBlacklist) Exists(_ context.Context, raw string) (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	expiresAt, ok := b.entries[raw]
	if !ok {
		return false, nil
	}
	if time.Now().After(expiresAt) {
		delete(b.entries, raw)
		return false, nil
	}
	return true, nil
}

func (b *MemoryBlacklist) Add(_ context.Context, raw string, _ int64, expiresAt time.Time) error {
	if !expiresAt.After(time.Now()) {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries[raw] = expiresAt
	return nil
}
