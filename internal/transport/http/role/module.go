package role

import (
	"github.com/gin-gonic/gin"

	domainrole "gin-layout/internal/domain/system/role"
	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/platform/httpserver"
)

var Definition = module.Definition{Migrations: domainrole.Migrations, New: New}

type Module struct {
	tokens  auth.Manager
	policy  policy.Manager
	handler *Handler
}

func New(deps module.Deps) (module.Module, error) {
	svc := domainrole.NewService(domainrole.NewRepository(deps.DB))
	return &Module{
		tokens:  deps.Auth,
		policy:  deps.Policy,
		handler: NewHandler(svc),
	}, nil
}

func (m *Module) Name() string { return "system.role" }

func (m *Module) Mount(root *gin.RouterGroup) {
	v1 := root.Group("/api/v1")
	v1.Use(httpserver.Auth(m.tokens))
	v1.GET("/roles", httpserver.Permit(m.policy, domainrole.PermRoleList), httpserver.Query(m.handler.List))
}
