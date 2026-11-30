package router

import (
	"gin-layout/internal/domain/access"
	"gin-layout/internal/domain/health"
	mw "gin-layout/internal/http/middleware"
	"gin-layout/internal/http/server"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/token"
)

// AdminRouter 注册所有 API 路由。
type AdminRouter struct {
	healthH *health.Handler
	userH   *access.UserHandler
	roleH   *access.RoleHandler
	menuH   *access.MenuHandler
	tokens  token.Manager
	policy  policy.Manager
}

// AdminRouterConfig 保存 AdminRouter 的依赖项。
type AdminRouterConfig struct {
	Health *health.Handler
	User   *access.UserHandler
	Role   *access.RoleHandler
	Menu   *access.MenuHandler
	Tokens token.Manager
	Policy policy.Manager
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
	}
}

// Name 实现 bootstrap.Module。
func (r *AdminRouter) Name() string { return "http" }

// Models 实现 bootstrap.Module；路由模块不拥有数据表。
func (r *AdminRouter) Models() []any { return nil }

// Mount 实现 server Mounter。
func (r *AdminRouter) Mount(root *server.Group) {
	authMW := mw.Auth(r.tokens)
	root.GET("/health", server.Query(r.healthH.Check))

	api := root.Group("/api")

	auth := api.Group("/auth")
	auth.POST("/login", server.JSON(r.userH.Login))
	auth.POST("/refresh-token", server.JSON(r.userH.RefreshToken))
	auth.POST("/logout", server.JSON(r.userH.Logout), authMW)

	v1 := api.Group("/v1", authMW)

	users := v1.Group("/users")
	users.POST("", server.JSON(r.userH.Create), mw.Require(r.policy, access.PermUserCreate))
	users.GET("", server.Query(r.userH.List), mw.Require(r.policy, access.PermUserList))
	users.GET("/details", server.Query(r.userH.GetDetails))
	users.PUT("/:id", server.JSON(r.userH.Update), mw.Require(r.policy, access.PermUserUpdate))
	users.DELETE("/:id", server.Query(r.userH.Delete), mw.Require(r.policy, access.PermUserDelete))
	users.GET("/menus", server.Query(r.userH.GetMenus))

	roles := v1.Group("/roles")
	roles.POST("", server.JSON(r.roleH.Create), mw.Require(r.policy, access.PermRoleCreate))
	roles.GET("", server.Query(r.roleH.List), mw.Require(r.policy, access.PermRoleList))
	roles.GET("/all", server.Query(r.roleH.GetAll), mw.Require(r.policy, access.PermRoleList))
	roles.GET("/:id", server.Query(r.roleH.GetOne), mw.Require(r.policy, access.PermRoleList))
	roles.PUT("/:id", server.JSON(r.roleH.Update), mw.Require(r.policy, access.PermRoleUpdate))
	roles.DELETE("/:id", server.Query(r.roleH.Delete), mw.Require(r.policy, access.PermRoleDelete))
	roles.PUT("/user-add/:id", server.JSON(r.roleH.UserAdd), mw.Require(r.policy, access.PermRoleAddUser))
	roles.PUT("/user-remove/:id", server.JSON(r.roleH.UserRemove), mw.Require(r.policy, access.PermRoleUpdate))

	menus := v1.Group("/menus")
	menus.POST("", server.JSON(r.menuH.Create), mw.Require(r.policy, access.PermMenuCreate))
	menus.GET("", server.Query(r.menuH.List), mw.Require(r.policy, access.PermMenuList))
	menus.GET("/:id", server.Query(r.menuH.GetOne), mw.Require(r.policy, access.PermMenuList))
	menus.PUT("/:id", server.JSON(r.menuH.Update), mw.Require(r.policy, access.PermMenuUpdate))
	menus.DELETE("/:id", server.Query(r.menuH.Delete), mw.Require(r.policy, access.PermMenuDelete))
}
