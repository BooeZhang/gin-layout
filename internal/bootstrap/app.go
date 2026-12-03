// Package bootstrap 是应用组合根,只做基础设施初始化和模块装配
package bootstrap

import (
	"context"
	"errors"
	"slices"

	"github.com/gin-gonic/gin"
	redislib "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gin-layout/config"
	auth_contract "gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/platform/auth"
	"gin-layout/internal/platform/casbin"
	"gin-layout/internal/platform/db"
	"gin-layout/internal/platform/httpserver"
	"gin-layout/internal/platform/jwt"
	"gin-layout/internal/platform/log"
	redisx "gin-layout/internal/platform/redis"
)

type mounter interface {
	Mount(*gin.RouterGroup)
}

type App struct {
	HTTPServer *httpserver.Server
	DB         *gorm.DB
	redis      redislib.UniversalClient
	policies   *casbin.Manager
	closers    []func() error
}

// 注册资源释放函数
func (a *App) onClose(fn func() error) {
	a.closers = append(a.closers, fn)
}

func (a *App) close() {
	var errs []error
	for _, v := range slices.Backward(a.closers) {
		if err := v(); err != nil {
			errs = append(errs, err)
		}
	}

	a.closers = nil
	if err := errors.Join(errs...); err != nil {
		log.Error().Err(err).Msg("resource cleanup failed")
	}
}

func NewApp(cfg *config.Config) (*App, error) {
	if err := log.Init(cfg.Log); err != nil {
		return nil, err
	}

	log.Info().Str("mode", cfg.Server.Mode).Msg("application starting")

	app := &App{}
	ready := false
	defer func() {
		if !ready {
			app.close()
		}
	}()

	database, err := db.Open(cfg.Database)
	if err != nil {
		return nil, err
	}
	app.DB = database
	app.onClose(func() error { return db.Close(database) })

	redisClient, err := redisx.Open(cfg.Redis)
	if err != nil {
		return nil, err
	}

	if redisClient == nil {
		log.Warn().Msg("redis is not configured; using in-memory token blacklist (single instance only)")
	} else {
		app.redis = redisClient
		app.onClose(redisClient.Close)
	}

	var blacklist auth_contract.Blacklist = auth.NewMemoryBlacklist()
	if redisClient != nil {
		blacklist = redisx.NewBlacklist(redisClient)
	}

	tokens := auth.NewManager(jwt.NewIssuer(cfg.JWT), blacklist)
	policies, err := casbin.New(database, cfg.Casbin.ModelPath)
	if err != nil {
		return nil, err
	}
	app.policies = policies

	deps := module.Deps{
		DB:     database,
		Redis:  redisClient,
		Auth:   tokens,
		Policy: policies,
		Config: cfg,
	}

	modules, err := module.Build(Definitions, deps)
	if err != nil {
		return nil, err
	}

	if err := module.Validate(modules); err != nil {
		return nil, err
	}

	// 初始化 DB 等相关数据
	if err := seedSystem(context.Background(), database, policies, cfg); err != nil {
		return nil, err
	}

	for _, m := range modules {
		if init, ok := m.(module.Initializer); ok {
			if err := init.Init(context.Background()); err != nil {
				return nil, err
			}
		}
	}

	httpServer := httpserver.NewServer(
		httpserver.Config{
			Host:       cfg.Server.Host,
			Port:       cfg.Server.Port,
			Mode:       cfg.Server.Mode,
			RequestLog: cfg.Log.RequestLog,
		},
		func(root *gin.RouterGroup) {
			for _, m := range modules {
				if mounter, ok := m.(mounter); ok {
					mounter.Mount(root)
				}
			}
		},
	)

	app.HTTPServer = httpServer
	ready = true

	return app, nil
}

func (a *App) Cleanup() {
	log.Info().Msg("application shutting down")
	a.close()
}
