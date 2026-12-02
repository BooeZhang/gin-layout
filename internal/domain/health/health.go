package health

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gin-layout/internal/contract/module"
	"gin-layout/internal/contract/transport"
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
	Database string `json:"database"`
	Redis    string `json:"redis"`
}

type Service struct {
	db    Pinger
	redis Pinger
}

func NewService(db, redis Pinger) *Service {
	return &Service{db: db, redis: redis}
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

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type CheckResult struct {
	Status  string `json:"status"`
	Details Status `json:"details"`
}

func (h *Handler) Check(c transport.Context, _ struct{}) (CheckResult, error) {
	ctx, cancel := context.WithTimeout(c.Context(), 2*time.Second)
	defer cancel()
	status, err := h.svc.Check(ctx)
	if err != nil {
		return CheckResult{}, err
	}
	return CheckResult{Status: "ok", Details: status}, nil
}

var Definition = module.Definition{New: New}

type Module struct{ handler *Handler }

func New(deps module.Deps) (module.Module, error) {
	var redis Pinger
	if deps.Redis != nil {
		redis = redisPinger{deps.Redis}
	}
	return &Module{handler: NewHandler(NewService(dbPinger{deps.DB}, redis))}, nil
}

func (m *Module) Name() string { return "health" }

func (m *Module) Mount(root transport.Router) {
	root.GET("/health", transport.Query(m.handler.Check))
}
