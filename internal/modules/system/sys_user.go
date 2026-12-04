package system

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)

type SysUserRow struct {
	ID          int64      `gorm:"primaryKey"`
	Account     string     `gorm:"uniqueIndex;size:50;not null"`
	Password    string     `gorm:"column:password;size:255;not null"`
	NickName    string     `gorm:"size:100"`
	Email       string     `gorm:"size:100;index"`
	Phone       string     `gorm:"size:20;index"`
	Avatar      string     `gorm:"size:500"`
	Enabled     bool       `gorm:"default:true"`
	LastLoginAt *time.Time `gorm:"column:last_login_at"`
	CreatedAt   time.Time  `gorm:"autoCreateTime"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime"`
}

func (SysUserRow) TableName() string { return "sys_users" }

// SetPassword 生成密码哈希并写入实体
func (u *SysUserRow) SetPassword(raw string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	u.Password = string(hash)

	return nil
}

// VerifyPassword 校验明文密码
func (u *SysUserRow) VerifyPassword(raw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(raw)) == nil
}

type SysUserRoleRow struct {
	UserID int64 `gorm:"primaryKey"`
	RoleID int64 `gorm:"primaryKey;index"`
}

func (SysUserRoleRow) TableName() string { return "sys_user_roles" }
