package health

import (
	"github.com/gin-gonic/gin"

	domainhealth "gin-layout/internal/domain/health"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/platform/httpserver"
)

var Definition = module.Definition{New: New}

type Module struct{ handler *Handler }

func New(deps module.Deps) (module.Module, error) {
	return &Module{handler: NewHandler(domainhealth.NewServiceFromDeps(deps))}, nil
}

func (m *Module) Name() string { return "health" }

func (m *Module) Mount(root *gin.RouterGroup) {
	root.GET("/health", httpserver.Query(m.handler.Check))
}
