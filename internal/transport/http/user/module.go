package user

import (
	"github.com/gin-gonic/gin"

	"gin-layout/internal/domain/system/role"
	domainuser "gin-layout/internal/domain/system/user"
	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/platform/httpserver"
)

var Definition = module.Definition{Migrations: domainuser.Migrations, New: New}

type Module struct {
	tokens auth.Manager
	policy policy.Manager
	authH  *AuthHandler
	userH  *UserHandler
}

func New(deps module.Deps) (module.Module, error) {
	users := domainuser.NewRepository(deps.DB)
	roles := role.NewRepository(deps.DB)
	authSvc := domainuser.NewAuthService(users, deps.Auth)
	userSvc := domainuser.NewUserService(deps.DB, users, roles, deps.Policy)

	return &Module{
		tokens: deps.Auth,
		policy: deps.Policy,
		authH:  NewAuthHandler(authSvc),
		userH:  NewUserHandler(userSvc),
	}, nil
}

func (m *Module) Name() string { return "system.user" }

func (m *Module) Mount(root *gin.RouterGroup) {
	authMiddleware := httpserver.Auth(m.tokens)
	permit := func(code string) gin.HandlerFunc { return httpserver.Permit(m.policy, code) }

	api := root.Group("/api")

	authGroup := api.Group("/auth")
	authGroup.POST("/login", httpserver.JSON(m.authH.Login))
	authGroup.POST("/refresh", httpserver.JSON(m.authH.Refresh))
	authGroup.POST("/logout", authMiddleware, httpserver.JSON(m.authH.Logout))

	v1 := api.Group("/v1")
	v1.Use(authMiddleware)
	v1.GET("/users", permit(domainuser.PermUserList), httpserver.Query(m.userH.List))
	v1.POST("/users", permit(domainuser.PermUserCreate), httpserver.JSON(m.userH.Create))
	v1.GET("/users/me", httpserver.Query(m.userH.Me))
}
