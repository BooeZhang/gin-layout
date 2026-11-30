package example

import (
	mw "gin-layout/internal/http/middleware"
	"gin-layout/internal/http/server"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/token"

	"gorm.io/gorm"

	infradb "gin-layout/internal/infra/db"
)

const (
	PermList   = "example:list"
	PermCreate = "example:create"
)

type Deps struct {
	DB     *gorm.DB
	Tx     *infradb.Runner
	Tokens token.Manager
	Policy policy.Manager
}

type Module struct {
	handler *Handler
	tokens  token.Manager
	policy  policy.Manager
}

func New(deps Deps) *Module {
	repo := NewRepository(deps.DB)
	svc := NewService(repo, deps.Tx)
	return &Module{
		handler: NewHandler(svc),
		tokens:  deps.Tokens,
		policy:  deps.Policy,
	}
}

func (m *Module) Name() string { return "example" }

func (m *Module) Models() []any { return []any{&Item{}} }

func (m *Module) Mount(root *server.Group) {
	api := root.Group("/api/v1", mw.Auth(m.tokens))
	api.GET("/examples", server.Query(m.handler.List), mw.Require(m.policy, PermList))
	api.POST("/examples", server.JSON(m.handler.Create), mw.Require(m.policy, PermCreate))
}
