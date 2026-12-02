// Package bootstrap 是应用组合根：只做基础设施初始化和模块装配。
package bootstrap

import (
	"context"

	redislib "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gin-layout/config"
	auth_contract "gin-layout/internal/contract/auth"
	"gin-layout/internal/contract/module"
	"gin-layout/internal/contract/transport"
	"gin-layout/internal/domain"
	"gin-layout/internal/platform/auth"
	"gin-layout/internal/platform/casbin"
	"gin-layout/internal/platform/db"
	"gin-layout/internal/platform/httpserver"
	"gin-layout/internal/platform/jwt"
	"gin-layout/internal/platform/log"
	redisx "gin-layout/internal/platform/redis"
)

type App struct {
	HTTPServer *httpserver.Server
	DB         *gorm.DB
	redis      redislib.UniversalClient
	policies   *casbin.Manager
}

func NewApp(cfg *config.Config) (*App, error) {
	if err := log.Init(cfg.Log); err != nil {
		return nil, err
	}
	log.Info().Str("mode", cfg.Server.Mode).Msg("application starting")

	database, err := db.Open(cfg.Database)
	if err != nil {
		return nil, err
	}
	appReady := false
	defer func() {
		if !appReady {
			_ = db.Close(database)
		}
	}()

	redisClient, err := redisx.Open(cfg.Redis)
	if err != nil {
		return nil, err
	}
	if redisClient == nil {
		log.Warn().Msg("redis is not configured; using in-memory token blacklist (single instance only)")
	}
	defer func() {
		if !appReady && redisClient != nil {
			_ = redisClient.Close()
		}
	}()

	var blacklist auth_contract.Blacklist = auth.NewMemoryBlacklist()
	if redisClient != nil {
		blacklist = redisx.NewBlacklist(redisClient)
	}
	tokens := auth.NewManager(jwt.NewIssuer(cfg.JWT), blacklist)
	policies, err := casbin.New(database, cfg.Casbin.ModelPath, redisClient)
	if err != nil {
		return nil, err
	}

	modules, err := module.Build(domain.Definitions, module.Deps{
		DB:     database,
		Redis:  redisClient,
		Auth:   tokens,
		Policy: policies,
		Config: cfg,
	})
	if err != nil {
		return nil, err
	}
	for _, m := range modules {
		if init, ok := m.(module.Initializer); ok {
			if err := init.Init(context.Background()); err != nil {
				return nil, err
			}
		}
	}

	policies.Start(context.Background())

	httpServer := httpserver.NewServer(
		httpserver.Config{Host: cfg.Server.Host, Port: cfg.Server.Port, Mode: cfg.Server.Mode},
		tokens,
		policies,
		func(root transport.Router) {
			for _, m := range modules {
				m.Mount(root)
			}
		},
	)

	appReady = true
	return &App{HTTPServer: httpServer, DB: database, redis: redisClient, policies: policies}, nil
}

func (a *App) Cleanup() {
	log.Info().Msg("application shutting down")
	if a.policies != nil {
		a.policies.Close()
	}
	if a.redis != nil {
		_ = a.redis.Close()
	}
	if a.DB != nil {
		_ = db.Close(a.DB)
	}
}
