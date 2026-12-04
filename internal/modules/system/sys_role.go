package system

import "time"

type SysRoleRow struct {
	ID          int64     `gorm:"primaryKey"`
	Code        string    `gorm:"uniqueIndex;size:50;not null"`
	Name        string    `gorm:"size:100;not null"`
	Description string    `gorm:"size:255"`
	Sort        int       `gorm:"default:0"`
	Enabled     bool      `gorm:"default:true"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}

func (SysRoleRow) TableName() string { return "sys_roles" }

// SysRoleMenuRow 角色-菜单关联表。
type SysRoleMenuRow struct {
	RoleID int64 `gorm:"primaryKey"`
	MenuID int64 `gorm:"primaryKey;index"`
}

func (SysRoleMenuRow) TableName() string { return "role_menus" }
