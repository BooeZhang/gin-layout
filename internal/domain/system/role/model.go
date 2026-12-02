package role

import "time"

type Role struct {
	ID        int64     `gorm:"primaryKey"`
	Code      string    `gorm:"uniqueIndex;size:50;not null"`
	Name      string    `gorm:"size:100;not null"`
	Enabled   bool      `gorm:"default:true"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (Role) TableName() string { return "sys_roles" }

func Models() []any { return []any{&Role{}} }
