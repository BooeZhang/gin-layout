package migration

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	infradb "gin-layout/internal/infra/db"
)

// Applied 记录已执行的迁移版本。
type Applied struct {
	ID        string    `gorm:"primaryKey;size:120"`
	AppliedAt time.Time `gorm:"autoCreateTime"`
}

func (Applied) TableName() string { return "schema_migrations" }

// Step 是一个可重复执行但只记录一次的迁移步骤。
// 复杂项目可把 Up 换成读取 SQL 文件；脚手架阶段允许用 AutoMigrate 作为单步实现。
type Step struct {
	ID string
	Up func(*gorm.DB) error
}

// Run 按顺序执行未应用的迁移，并记录版本。
func Run(db *infradb.Database, steps ...Step) error {
	if db == nil || db.DB == nil {
		return infradb.ErrDbIsNil
	}
	if len(steps) == 0 {
		return fmt.Errorf("no migration steps provided")
	}

	if err := db.DB.AutoMigrate(&Applied{}); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	for _, step := range steps {
		var count int64
		if err := db.DB.Model(&Applied{}).Where("id = ?", step.ID).Count(&count).Error; err != nil {
			return fmt.Errorf("check migration %s: %w", step.ID, err)
		}
		if count > 0 {
			continue
		}

		if err := db.DB.Transaction(func(tx *gorm.DB) error {
			if err := step.Up(tx); err != nil {
				return err
			}
			return tx.Create(&Applied{ID: step.ID}).Error
		}); err != nil {
			return fmt.Errorf("apply migration %s: %w", step.ID, err)
		}
	}
	return nil
}
