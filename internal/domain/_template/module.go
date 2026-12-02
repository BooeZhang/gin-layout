package example

import (
	"gorm.io/gorm"

	"gin-layout/internal/contract/migration"
	"gin-layout/internal/contract/module"
	"gin-layout/internal/contract/transport"
)

const (
	PermList   = "example:list"
	PermCreate = "example:create"
)

var Definition = module.Definition{
	Migrations: []migration.Step{
		{ID: "example:0001", Up: func(db *gorm.DB) error { return db.AutoMigrate(&Item{}) }},
	},
	New: New,
}

type Module struct{ handler *Handler }

func New(deps module.Deps) (module.Module, error) {
	repo := NewRepository(deps.DB)
	svc := NewService(repo)
	return &Module{handler: NewHandler(svc)}, nil
}

func (m *Module) Name() string { return "example" }

func (m *Module) Mount(root transport.Router) {
	api := root.Group("/api/v1/examples", transport.Auth())
	api.GET("", transport.Query(m.handler.List), transport.Permit(PermList))
	api.POST("", transport.JSON(m.handler.Create), transport.Permit(PermCreate))
}
