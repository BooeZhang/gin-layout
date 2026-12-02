package example

import (
	"github.com/gin-gonic/gin"

	domainexample "gin-layout/internal/domain/example"
	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/platform/httpserver"
)

var Definition = module.Definition{Migrations: domainexample.Migrations, New: New}

type Module struct {
	tokens  auth.Manager
	policy  policy.Manager
	handler *Handler
}

func New(deps module.Deps) (module.Module, error) {
	svc := domainexample.NewService(domainexample.NewRepository(deps.DB))
	return &Module{
		tokens:  deps.Auth,
		policy:  deps.Policy,
		handler: NewHandler(svc),
	}, nil
}

func (m *Module) Name() string { return "example" }

func (m *Module) Mount(root *gin.RouterGroup) {
	api := root.Group("/api/v1/examples")
	api.Use(httpserver.Auth(m.tokens))
	api.GET("", httpserver.Permit(m.policy, domainexample.PermList), httpserver.Query(m.handler.List))
	api.POST("", httpserver.Permit(m.policy, domainexample.PermCreate), httpserver.JSON(m.handler.Create))
}
