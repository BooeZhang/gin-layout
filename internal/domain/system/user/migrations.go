package user

import (
	"gorm.io/gorm"

	"gin-layout/internal/kernel/migration"
)

var Migrations = []migration.Step{
	{ID: "system:user:0001", Up: func(db *gorm.DB) error { return db.AutoMigrate(Models()...) }},
}
