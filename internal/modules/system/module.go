package system

import (
	"cmp"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/platform/httpserver/middleware"
	"gin-layout/internal/platform/httpserver/response"
)

var Definition = module.Definition{
	Models: Models(),
	New:    New,
}

type Module struct {
	tokens auth.Manager
	policy policy.Manager
	userH  *UserHandler
	roleH  *RoleHandler
}

func New(deps module.Deps) (module.Module, error) {
	userRepo := NewUserRepository(deps.DB)
	roleRepo := NewRoleRepository(deps.DB)
	roleSvc := NewRoleService(roleRepo)

	adminRole := "ADMIN"
	if deps.Config != nil {
		adminRole = cmp.Or(deps.Config.Initializer.AdminRoleCode, adminRole)
	}

	userSvc := NewUserService(deps.DB, userRepo, roleSvc)
	authSvc := NewAuthService(userRepo, roleSvc, deps.Auth)

	return &Module{
		tokens: deps.Auth,
		policy: deps.Policy,
		userH:  NewUserHandler(userSvc, authSvc),
		roleH:  NewRoleHandler(roleSvc, NewPermissionService(roleRepo, deps.Policy, adminRole)),
	}, nil
}

func (m *Module) Name() string { return "system" }

func (m *Module) Mount(root *gin.RouterGroup) {
	authMiddleware := middleware.Auth(m.tokens)
	rbacMiddleware := middleware.RBAC(m.policy)

	api := root.Group("/api")

	authGroup := api.Group("/auth")
	authGroup.POST("/login", response.JSON(m.userH.Login))
	authGroup.POST("/refresh", response.JSON(m.userH.Refresh))
	authGroup.POST("/logout", authMiddleware, response.JSON(m.userH.Logout))

	v1 := api.Group("/v1", authMiddleware)
	v1.GET("/users/me", response.Query(m.userH.Me))

	secured := v1.Group("")
	secured.Use(rbacMiddleware)
	secured.GET("/users", response.Query(m.userH.List))
	secured.POST("/users", response.JSON(m.userH.Create))
	secured.GET("/roles", response.Query(m.roleH.List))
	secured.GET("/roles/:id/permissions", response.Query(m.roleH.GetPermissions))
	secured.PUT("/roles/:id/permissions", response.JSON(m.roleH.UpdatePermissions))
}
