package bootstrap

import (
	"gorm.io/gorm"

	"gin-layout/internal/infra/migration"
)

// Migrations 返回应用级版本化迁移步骤。
// 新模块拥有表结构时，在这里追加一个 Step，ID 使用 <module>:<version>。
func Migrations() []migration.Step {
	return []migration.Step{
		{
			ID: "access:0001",
			Up: func(db *gorm.DB) error {
				return db.AutoMigrate(Models()...)
			},
		},
	}
}
