package redis

import (
	"context"
	"fmt"
	"strings"
	"time"

	redislib "github.com/redis/go-redis/v9"

	"gin-layout/config"
)

func Open(cfg config.RedisConfig) (redislib.UniversalClient, error) {
	addrs := make([]string, 0, len(cfg.Addrs))
	for _, addr := range cfg.Addrs {
		if strings.TrimSpace(addr) != "" {
			addrs = append(addrs, addr)
		}
	}

	if len(addrs) == 0 {
		return nil, nil
	}

	var client redislib.UniversalClient
	switch strings.ToLower(strings.TrimSpace(cfg.Mode)) {
	case "", "single", "standalone":
		client = redislib.NewClient(&redislib.Options{Addr: addrs[0], Password: cfg.Password, DB: cfg.DB, PoolSize: cfg.PoolSize})
	case "cluster":
		client = redislib.NewClusterClient(&redislib.ClusterOptions{Addrs: addrs, Password: cfg.Password, PoolSize: cfg.PoolSize})
	default:
		return nil, fmt.Errorf("unsupported redis mode %q", cfg.Mode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if client == nil {
		return nil, nil
	}
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}

	return client, nil
}
