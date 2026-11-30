package health

import "gin-layout/internal/http/server"

type Module struct {
	handler *Handler
}

func NewModule(handler *Handler) *Module {
	return &Module{handler: handler}
}

func (m *Module) Name() string { return "health" }

func (m *Module) Models() []any { return nil }

func (m *Module) Mount(root *server.Group) {
	root.GET("/health", server.Query(m.handler.Check))
}
