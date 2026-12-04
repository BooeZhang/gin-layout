package example

import (
	"github.com/gin-gonic/gin"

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
	tokens  auth.Manager
	policy  policy.Manager
	handler *Handler
}

func New(deps module.Deps) (module.Module, error) {
	svc := NewService(NewRepository(deps.DB))
	return &Module{
		tokens:  deps.Auth,
		policy:  deps.Policy,
		handler: NewHandler(svc),
	}, nil
}

func (m *Module) Name() string { return "example" }

func (m *Module) RegisterRoutes(root *gin.RouterGroup) {
	api := root.Group("/api/v1/examples")
	api.Use(middleware.Auth(m.tokens), middleware.RBAC(m.policy))
	api.GET("", response.Query(m.handler.List))
	api.POST("", response.JSON(m.handler.Create))
}
