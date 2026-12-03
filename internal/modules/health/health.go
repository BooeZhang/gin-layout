package health

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gin-layout/internal/kernel/module"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

type dbPinger struct{ db *gorm.DB }

func (p dbPinger) Ping(ctx context.Context) error {
	sqlDB, err := p.db.WithContext(ctx).DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

type redisPinger struct{ client redis.UniversalClient }

func (p redisPinger) Ping(ctx context.Context) error {
	return p.client.Ping(ctx).Err()
}

type Status struct {
	Database string
	Redis    string
}

type Service struct {
	db    Pinger
	redis Pinger
}

func NewService(db, redis Pinger) *Service {
	return &Service{db: db, redis: redis}
}

// NewServiceFromDeps 从共享基础设施构造健康检查服务。
func NewServiceFromDeps(deps module.Deps) *Service {
	var redis Pinger
	if deps.Redis != nil {
		redis = redisPinger{deps.Redis}
	}
	return NewService(dbPinger{deps.DB}, redis)
}

func (s *Service) Check(ctx context.Context) (Status, error) {
	if s.db == nil {
		return Status{}, fmt.Errorf("database is not configured")
	}
	if err := s.db.Ping(ctx); err != nil {
		return Status{}, fmt.Errorf("database ping: %w", err)
	}
	if s.redis == nil {
		return Status{Database: "ok", Redis: "disabled"}, nil
	}
	if err := s.redis.Ping(ctx); err != nil {
		return Status{}, fmt.Errorf("redis ping: %w", err)
	}
	return Status{Database: "ok", Redis: "ok"}, nil
}
