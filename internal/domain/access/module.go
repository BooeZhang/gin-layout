package access

import (
	"github.com/gin-gonic/gin"

	mw "gin-layout/internal/http/middleware"
	"gin-layout/internal/http/server"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/token"
)

// Models 返回 access 模块拥有的持久化模型。
func Models() []any {
	return []any{
		&SysUser{},
		&SysUserRole{},
		&Role{},
		&RoleMenu{},
		&Menu{},
	}
}

type ModuleConfig struct {
	User   *UserHandler
	Role   *RoleHandler
	Menu   *MenuHandler
	Tokens token.Manager
	Policy policy.Manager
}

// Module 是 access 业务模块对外的装配入口。
type Module struct {
	userH  *UserHandler
	roleH  *RoleHandler
	menuH  *MenuHandler
	tokens token.Manager
	policy policy.Manager
}

func NewModule(cfg ModuleConfig) *Module {
	return &Module{
		userH:  cfg.User,
		roleH:  cfg.Role,
		menuH:  cfg.Menu,
		tokens: cfg.Tokens,
		policy: cfg.Policy,
	}
}

func (m *Module) Name() string { return "access" }

func (m *Module) Models() []any { return Models() }

func (m *Module) Mount(root *server.Group) {
	authMW := mw.Auth(m.tokens)
	require := func(code string) gin.HandlerFunc {
		return mw.Require(m.policy, code)
	}

	api := root.Group("/api")

	auth := api.Group("/auth")
	auth.POST("/login", server.JSON(m.userH.Login))
	auth.POST("/refresh-token", server.JSON(m.userH.RefreshToken))
	auth.POST("/logout", server.JSON(m.userH.Logout), authMW)

	v1 := api.Group("/v1", authMW)

	users := v1.Group("/users")
	users.POST("", server.JSON(m.userH.Create), require(PermUserCreate))
	users.GET("", server.Query(m.userH.List), require(PermUserList))
	users.GET("/details", server.Query(m.userH.GetDetails))
	users.PUT("/:id", server.JSON(m.userH.Update), require(PermUserUpdate))
	users.DELETE("/:id", server.Query(m.userH.Delete), require(PermUserDelete))
	users.GET("/menus", server.Query(m.userH.GetMenus))

	roles := v1.Group("/roles")
	roles.POST("", server.JSON(m.roleH.Create), require(PermRoleCreate))
	roles.GET("", server.Query(m.roleH.List), require(PermRoleList))
	roles.GET("/all", server.Query(m.roleH.GetAll), require(PermRoleList))
	roles.GET("/:id", server.Query(m.roleH.GetOne), require(PermRoleList))
	roles.PUT("/:id", server.JSON(m.roleH.Update), require(PermRoleUpdate))
	roles.DELETE("/:id", server.Query(m.roleH.Delete), require(PermRoleDelete))
	roles.PUT("/user-add/:id", server.JSON(m.roleH.UserAdd), require(PermRoleAddUser))
	roles.PUT("/user-remove/:id", server.JSON(m.roleH.UserRemove), require(PermRoleUpdate))

	menus := v1.Group("/menus")
	menus.POST("", server.JSON(m.menuH.Create), require(PermMenuCreate))
	menus.GET("", server.Query(m.menuH.List), require(PermMenuList))
	menus.GET("/:id", server.Query(m.menuH.GetOne), require(PermMenuList))
	menus.PUT("/:id", server.JSON(m.menuH.Update), require(PermMenuUpdate))
	menus.DELETE("/:id", server.Query(m.menuH.Delete), require(PermMenuDelete))
}
