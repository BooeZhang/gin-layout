package system

import "time"

type User struct {
	ID          int64      `gorm:"primaryKey"`
	Account     string     `gorm:"uniqueIndex;size:50;not null"`
	Password    string     `gorm:"column:password;size:255;not null"`
	NickName    string     `gorm:"size:100"`
	Enabled     bool       `gorm:"default:true"`
	LastLoginAt *time.Time `gorm:"column:last_login_at"`
	CreatedAt   time.Time  `gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime"`
}

func (User) TableName() string { return "sys_users" }

type Role struct {
	ID        int64     `gorm:"primaryKey"`
	Code      string    `gorm:"uniqueIndex;size:50;not null"`
	Name      string    `gorm:"size:100;not null"`
	Enabled   bool      `gorm:"default:true"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (Role) TableName() string { return "sys_roles" }

type UserRole struct {
	UserID int64 `gorm:"primaryKey"`
	RoleID int64 `gorm:"primaryKey;index"`
}

func (UserRole) TableName() string { return "sys_user_roles" }

func Models() []any {
	return []any{&User{}, &Role{}, &UserRole{}}
}
