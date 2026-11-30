package router

import (
	"gin-layout/internal/domain/health"
	"gin-layout/internal/domain/menu"
	"gin-layout/internal/domain/role"
	"gin-layout/internal/domain/sysuser"
	mw "gin-layout/internal/http/middleware"
	"gin-layout/internal/http/server"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/token"
)

// AdminRouter 注册所有 API 路由。
type AdminRouter struct {
	healthH *health.Handler
	userH   *sysuser.Handler
	roleH   *role.Handler
	menuH   *menu.Handler
	tokens  token.Manager
	policy  policy.Manager
	permMap policy.PermissionResolver
}

// AdminRouterConfig 保存 AdminRouter 的依赖项。
type AdminRouterConfig struct {
	Health  *health.Handler
	User    *sysuser.Handler
	Role    *role.Handler
	Menu    *menu.Handler
	Tokens  token.Manager
	Policy  policy.Manager
	PermMap policy.PermissionResolver
}

// NewAdminRouter 创建一个新的 AdminRouter 对象。
func NewAdminRouter(cfg AdminRouterConfig) *AdminRouter {
	return &AdminRouter{
		healthH: cfg.Health,
		userH:   cfg.User,
		roleH:   cfg.Role,
		menuH:   cfg.Menu,
		tokens:  cfg.Tokens,
		policy:  cfg.Policy,
		permMap: cfg.PermMap,
	}
}

// Name 实现 bootstrap.Module。
func (r *AdminRouter) Name() string { return "http" }

// Models 实现 bootstrap.Module；路由模块不拥有数据表。
func (r *AdminRouter) Models() []any { return nil }

// Mount 实现 server Mounter。
func (r *AdminRouter) Mount(root *server.Group) {
	authMW := mw.Auth(r.tokens)
	rbacMW := mw.RBAC(r.policy, r.permMap)

	root.GET("/health", server.Query(r.healthH.Check))

	api := root.Group("/api")

	auth := api.Group("/auth")
	auth.POST("/login", server.JSON(r.userH.Login))
	auth.POST("/refresh-token", server.JSON(r.userH.RefreshToken))
	auth.POST("/logout", server.JSON(r.userH.Logout), authMW)

	v1 := api.Group("/v1", authMW, rbacMW)

	users := v1.Group("/users")
	users.POST("", server.JSON(r.userH.Create))
	users.GET("", server.Query(r.userH.List))
	users.GET("/details", server.Query(r.userH.GetDetails))
	users.PUT("/:id", server.JSON(r.userH.Update))
	users.DELETE("/:id", server.Query(r.userH.Delete))
	users.GET("/menus", server.Query(r.userH.GetMenus))

	roles := v1.Group("/roles")
	roles.POST("", server.JSON(r.roleH.Create))
	roles.GET("", server.Query(r.roleH.List))
	roles.GET("/all", server.Query(r.roleH.GetAll))
	roles.GET("/:id", server.Query(r.roleH.GetOne))
	roles.PUT("/:id", server.JSON(r.roleH.Update))
	roles.DELETE("/:id", server.Query(r.roleH.Delete))
	roles.PUT("/user-add/:id", server.JSON(r.roleH.UserAdd))
	roles.PUT("/user-remove/:id", server.JSON(r.roleH.UserRemove))

	menus := v1.Group("/menus")
	menus.POST("", server.JSON(r.menuH.Create))
	menus.GET("", server.Query(r.menuH.List))
	menus.GET("/:id", server.Query(r.menuH.GetOne))
	menus.PUT("/:id", server.JSON(r.menuH.Update))
	menus.DELETE("/:id", server.Query(r.menuH.Delete))
}
