package user

import "time"

// ListParams 是用户列表查询的业务入参，与 HTTP 绑定无关。
type ListParams struct {
	Page     int
	PageSize int
	Account  *string
	Enabled  *bool
}

// CreateParams 是创建用户的业务入参。
type CreateParams struct {
	Account  string
	Password string
	NickName string
	RoleIDs  []int64
}

// RoleBrief 是用户视图里的角色摘要。
type RoleBrief struct {
	ID   int64
	Code string
	Name string
}

// Item 是用户视图。
type Item struct {
	ID          int64
	Account     string
	NickName    string
	Enabled     bool
	LastLoginAt *time.Time
	CreatedAt   time.Time
	Roles       []RoleBrief
}
