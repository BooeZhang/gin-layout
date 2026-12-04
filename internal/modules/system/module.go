package system

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/platform/httpserver"
	"gin-layout/internal/platform/httpserver/middleware"
	"gin-layout/internal/platform/httpserver/response"
)

var Definition = module.Definition{
	Models: Models(),
	New:    New,
}

var _ httpserver.RouteRegistrar = (*Module)(nil)

type Module struct {
	db     *gorm.DB
	seed   seedConfig
	tokens auth.Manager
	policy policy.Manager
	userH  *UserHandler
	roleH  *RoleHandler
	menuH  *MenuHandler
}

func New(deps module.Deps) (module.Module, error) {
	userRepo := NewUserRepository(deps.DB)
	roleRepo := NewRoleRepository(deps.DB)
	menuRepo := NewMenuRepository(deps.DB)

	seed := seedConfigFrom(deps.Config)

	roleSvc := NewRoleService(roleRepo, userRepo, menuRepo, deps.Policy, seed.roleCode)
	menuSvc := NewMenuService(menuRepo, roleRepo, deps.Policy, seed.roleCode)
	userSvc := NewUserService(deps.DB, userRepo, roleSvc, menuSvc, seed.roleCode, seed.account)
	authSvc := NewAuthService(userRepo, roleSvc, deps.Auth)

	return &Module{
		db:     deps.DB,
		seed:   seed,
		tokens: deps.Auth,
		policy: deps.Policy,
		userH:  NewUserHandler(userSvc, authSvc, deps.Policy),
		roleH:  NewRoleHandler(roleSvc),
		menuH:  NewMenuHandler(menuSvc),
	}, nil
}

func (m *Module) Name() string { return "system" }

func (m *Module) RegisterRoutes(root *gin.RouterGroup) {
	authMiddleware := middleware.Auth(m.tokens)
	rbacMiddleware := middleware.RBAC(m.policy)

	api := root.Group("/api")

	authGroup := api.Group("/auth")
	authGroup.POST("/login", response.JSON(m.userH.Login))
	authGroup.POST("/refresh-token", response.JSON(m.userH.Refresh))
	authGroup.POST("/logout", authMiddleware, response.JSON(m.userH.Logout))
	authGroup.POST("/password", authMiddleware, response.JSON(m.userH.ChangePassword))

	v1 := api.Group("/v1", authMiddleware)
	v1.GET("/users/details", response.Query(m.userH.Me))
	v1.GET("/users/menus", response.Query(m.userH.Menus))
	// 本人可修改个人资料, 管理他人时在 handler 内校验 RBAC 权限
	v1.PUT("/users/:id", response.JSON(m.userH.Update))

	secured := v1.Group("")
	secured.Use(rbacMiddleware)

	secured.GET("/users", response.Query(m.userH.List))
	secured.POST("/users", response.JSON(m.userH.Create))
	secured.DELETE("/users/:id", response.Query(m.userH.Delete))

	secured.GET("/roles", response.Query(m.roleH.List))
	secured.GET("/roles/all", response.Query(m.roleH.GetAll))
	secured.POST("/roles", response.JSON(m.roleH.Create))
	secured.GET("/roles/:id", response.Query(m.roleH.GetOne))
	secured.PUT("/roles/:id", response.JSON(m.roleH.Update))
	secured.DELETE("/roles/:id", response.Query(m.roleH.Delete))
	secured.PUT("/roles/user-add/:id", response.JSON(m.roleH.UserAdd))
	secured.PUT("/roles/user-remove/:id", response.JSON(m.roleH.UserRemove))

	secured.GET("/menus", response.Query(m.menuH.List))
	secured.POST("/menus", response.JSON(m.menuH.Create))
	secured.GET("/menus/:id", response.Query(m.menuH.GetOne))
	secured.PUT("/menus/:id", response.JSON(m.menuH.Update))
	secured.DELETE("/menus/:id", response.Query(m.menuH.Delete))
}
