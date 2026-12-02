package migration

import "gorm.io/gorm"

// Step 是一个只执行一次并记录版本的迁移步骤。
type Step struct {
	ID string
	Up func(*gorm.DB) error
}
