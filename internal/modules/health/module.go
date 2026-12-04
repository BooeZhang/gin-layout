package health

import (
	"github.com/gin-gonic/gin"

	"gin-layout/internal/kernel/module"
	"gin-layout/internal/platform/httpserver"
	"gin-layout/internal/platform/httpserver/response"
)

var Definition = module.Definition{
	New: New,
}

var _ httpserver.RouteRegistrar = (*Module)(nil)

type Module struct{ handler *Handler }

func New(deps module.Deps) (module.Module, error) {
	return &Module{handler: NewHandler(NewServiceFromDeps(deps))}, nil
}

func (m *Module) Name() string { return "health" }

func (m *Module) RegisterRoutes(root *gin.RouterGroup) {
	root.GET("/health", response.Query(m.handler.Check))
}
