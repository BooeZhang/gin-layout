package system

import (
	"gorm.io/gorm"

	"gin-layout/internal/contract/migration"
	"gin-layout/internal/contract/module"
	"gin-layout/internal/contract/policy"
	"gin-layout/internal/contract/transport"
)

var Definition = module.Definition{
	Migrations: []migration.Step{
		{ID: "system:0001", Up: func(db *gorm.DB) error { return db.AutoMigrate(Models()...) }},
	},
	New: New,
}

type Module struct {
	authH *AuthHandler
	userH *UserHandler
	roleH *RoleHandler

	db     *gorm.DB
	users  *UserRepository
	roles  *RoleRepository
	policy policy.Manager
	seed   seedConfig
}

func New(deps module.Deps) (module.Module, error) {
	users := NewUserRepository(deps.DB)
	roles := NewRoleRepository(deps.DB)
	authSvc := NewAuthService(users, deps.Auth)
	userSvc := NewUserService(deps.DB, users, roles, deps.Policy)

	return &Module{
		authH:  NewAuthHandler(authSvc),
		userH:  NewUserHandler(userSvc),
		roleH:  NewRoleHandler(NewRoleService(roles)),
		db:     deps.DB,
		users:  users,
		roles:  roles,
		policy: deps.Policy,
		seed:   seedConfigFrom(deps.Config),
	}, nil
}

func (m *Module) Name() string { return "system" }

func (m *Module) Mount(root transport.Router) {
	api := root.Group("/api")

	authGroup := api.Group("/auth")
	authGroup.POST("/login", transport.JSON(m.authH.Login))
	authGroup.POST("/refresh", transport.JSON(m.authH.Refresh))
	authGroup.POST("/logout", transport.Query(m.authH.Logout), transport.Auth())

	v1 := api.Group("/v1", transport.Auth())
	v1.GET("/users", transport.Query(m.userH.List), transport.Permit(PermUserList))
	v1.POST("/users", transport.JSON(m.userH.Create), transport.Permit(PermUserCreate))
	v1.GET("/users/me", transport.Query(m.userH.Me))
	v1.GET("/roles", transport.Query(m.roleH.List), transport.Permit(PermRoleList))
}
