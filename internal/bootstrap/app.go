package bootstrap

import (
	"context"
	"gin-layout/internal/infra/log"
	"time"

	"gin-layout/config"
	"gin-layout/internal/bootstrap/initializer"
	"gin-layout/internal/domain/access"
	"gin-layout/internal/domain/health"
	"gin-layout/internal/http/router"
	"gin-layout/internal/http/server"
	"gin-layout/internal/infra"
	infradb "gin-layout/internal/infra/db"
	"gin-layout/internal/infra/telemetry"
	infratoken "gin-layout/internal/infra/token"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/token"
)

type App struct {
	HTTPServer        *server.Server
	DB                *infra.Database
	Redis             *infra.RedisClient
	policies          *infra.CasbinManager
	shutdownTelemetry func(context.Context) error
}

type appInfra struct {
	db    *infra.Database
	redis *infra.RedisClient
}

func (i appInfra) Close() {
	if i.redis != nil {
		_ = i.redis.Close()
	}
	if i.db != nil {
		_ = i.db.Close()
	}
}

type appRepositories struct {
	users *access.UserRepository
	roles *access.RoleRepository
	menus *access.MenuRepository
}

type serviceDeps struct {
	Cfg      *config.Config
	Tokens   token.Manager
	Policies policy.Manager
}

type appServices struct {
	health       *health.Service
	users        *access.UserService
	roles        *access.RoleService
	menus        *access.MenuService
	tokenManager token.Manager
}

func NewApp(cfg *config.Config) (*App, error) {
	err := log.Init(cfg.Log)
	if err != nil {
		return nil, err
	}
	log.Info().Str("mode", cfg.Server.Mode).Msg("application starting")

	shutdownTelemetry, err := telemetry.Setup(context.Background(), "gin-layout")
	if err != nil {
		return nil, err
	}

	appReady := false
	var infra_ appInfra
	defer func() {
		if !appReady {
			infra_.Close()
		}
	}()

	infra_, err = newInfra(cfg)
	if err != nil {
		return nil, err
	}

	repos := newRepositories(infra_.db)
	policies, err := infra.NewCasbinManager(infra_.db.DB, repos.roles, cfg.Casbin.ModelPath, infra_.redis.Client)
	if err != nil {
		log.Error().Err(err).Msg("init casbin policy manager failed")
		return nil, err
	}

	tokenManager := infratoken.NewManager(infra.NewJWTIssuer(&cfg.JWT), infra.NewRedisTokenBlacklist(infra_.redis.Client))
	txRunner := infradb.NewRunner(infra_.db.DB)

	services := newServices(serviceDeps{
		Cfg:      cfg,
		Tokens:   tokenManager,
		Policies: policies,
	}, infra_, repos, txRunner)

	init := initializer.NewInitializer(initializer.Deps{
		Cfg:      cfg,
		Users:    repos.users,
		Roles:    repos.roles,
		Menus:    repos.menus,
		Policies: policies,
		Tx:       txRunner,
	})
	if err := init.Run(context.Background()); err != nil {
		log.Error().Err(err).Msg("bootstrap initialization failed")
		return nil, err
	}

	adminRouter := newAdminRouter(services, policies)
	modules := registry(adminRouter)

	httpServer := server.NewServer(server.Config{
		Host: cfg.Server.Host,
		Port: cfg.Server.Port,
		Mode: cfg.Server.Mode,
	}, router.Adapter(mounterList(modules)...))

	log.Info().Str("host", cfg.Server.Host).Int("port", cfg.Server.Port).Msg("server configured")

	appReady = true
	app := &App{
		HTTPServer:        httpServer,
		DB:                infra_.db,
		Redis:             infra_.redis,
		policies:          policies,
		shutdownTelemetry: shutdownTelemetry,
	}
	policies.Start(context.Background())

	return app, nil
}

func newInfra(cfg *config.Config) (appInfra, error) {
	db, err := infra.NewDatabase(&cfg.Database)
	if err != nil {
		log.Error().Err(err).Msg("connect database failed")
		return appInfra{}, err
	}

	log.Info().Str("driver", cfg.Database.Driver).Msg("database connected")

	redisClient, err := infra.NewRedis(&cfg.Redis)
	if err != nil {
		log.Error().Err(err).Msg("connect redis failed")
		_ = db.Close()
		return appInfra{}, err
	}
	log.Info().Str("mode", cfg.Redis.Mode).Strs("addrs", cfg.Redis.Addrs).Msg("redis connected")

	return appInfra{db: db, redis: redisClient}, nil
}

// 数据仓库初始化
func newRepositories(db *infra.Database) appRepositories {
	return appRepositories{
		users: access.NewUserRepository(db.DB),
		roles: access.NewRoleRepository(db.DB),
		menus: access.NewMenuRepository(db.DB),
	}
}

func newServices(deps serviceDeps, infra_ appInfra, repos appRepositories, txRunner *infradb.Runner) appServices {
	admin := access.AdminPolicy{
		Account:  deps.Cfg.Initializer.AdminAccount,
		RoleCode: deps.Cfg.Initializer.AdminRoleCode,
	}
	menuSvc := access.NewMenuService(access.MenuDeps{Admin: admin, Tx: txRunner, Repo: repos.menus})
	roleSvc := access.NewRoleService(access.RoleDeps{
		Admin:  admin,
		Tx:     txRunner,
		Repo:   repos.roles,
		Users:  repos.users,
		Menus:  menuSvc,
		Policy: deps.Policies,
	})

	return appServices{
		health: health.NewService(infra_.db, infra_.redis),
		users: access.NewUserService(access.UserDeps{
			Admin:  admin,
			Tx:     txRunner,
			Tokens: deps.Tokens,
			Users:  repos.users,
			Policy: deps.Policies,
			Roles:  roleSvc,
			Menus:  menuSvc,
		}),
		roles:        roleSvc,
		menus:        menuSvc,
		tokenManager: deps.Tokens,
	}
}

func newAdminRouter(services appServices, policies policy.Manager) *router.AdminRouter {
	return router.NewAdminRouter(router.AdminRouterConfig{
		Health: health.NewHandler(services.health),
		User:   access.NewUserHandler(services.users),
		Role:   access.NewRoleHandler(services.roles),
		Menu:   access.NewMenuHandler(services.menus),
		Tokens: services.tokenManager,
		Policy: policies,
	})
}

func (app *App) Cleanup() {
	log.Info().Msg("application shutting down")

	if app.policies != nil {
		app.policies.Close()
	}
	if app.shutdownTelemetry != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = app.shutdownTelemetry(ctx)
		cancel()
	}
	if app.DB != nil {
		_ = app.DB.Close()
	}
	if app.Redis != nil {
		_ = app.Redis.Close()
	}
}
