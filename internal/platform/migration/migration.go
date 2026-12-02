package migration

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"gin-layout/internal/contract/migration"
)

type Applied struct {
	ID        string    `gorm:"primaryKey;size:120"`
	AppliedAt time.Time `gorm:"autoCreateTime"`
}

func (Applied) TableName() string { return "schema_migrations" }

func Run(db *gorm.DB, steps ...migration.Step) error {
	if db == nil {
		return fmt.Errorf("database is nil")
	}
	if len(steps) == 0 {
		return fmt.Errorf("no migration steps provided")
	}
	if err := db.AutoMigrate(&Applied{}); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	for _, step := range steps {
		var count int64
		if err := db.Model(&Applied{}).Where("id = ?", step.ID).Count(&count).Error; err != nil {
			return fmt.Errorf("check migration %s: %w", step.ID, err)
		}
		if count > 0 {
			continue
		}
		if err := db.Transaction(func(tx *gorm.DB) error {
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
