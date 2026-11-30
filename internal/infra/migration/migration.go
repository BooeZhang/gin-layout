package migration

import (
	"fmt"

	"gin-layout/internal/infra"
)

// Run 执行应用模型迁移。模型清单由组合根提供，迁移包不感知具体业务。
func Run(db *infra.Database, models ...any) error {
	if db == nil || db.DB == nil {
		return infra.ErrDbIsNil
	}
	if len(models) == 0 {
		return fmt.Errorf("no models provided for migration")
	}

	if err := db.Migrate(models...); err != nil {
		return fmt.Errorf("auto migrate application schema: %w", err)
	}

	return nil
}
