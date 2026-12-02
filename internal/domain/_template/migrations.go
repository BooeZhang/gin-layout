package example

import (
	"gorm.io/gorm"

	"gin-layout/internal/kernel/migration"
)

var Migrations = []migration.Step{
	{ID: "example:0001", Up: func(db *gorm.DB) error { return db.AutoMigrate(&Item{}) }},
}
