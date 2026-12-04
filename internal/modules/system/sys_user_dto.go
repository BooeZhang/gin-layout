package system

import (
	"time"

	"gin-layout/internal/kernel/page"
)

type LoginReq struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type TokenRes struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type RefreshReq struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type LogoutRes struct{}

type ChangePasswordReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}

type CreateUserReq struct {
	Account  string  `json:"account" binding:"required"`
	Password string  `json:"password" binding:"required"`
	NickName string  `json:"nick_name"`
	Email    string  `json:"email"`
	Phone    string  `json:"phone"`
	Avatar   string  `json:"avatar"`
	RoleIDs  []int64 `json:"roleIds"`
}

type CreateUserRes struct {
	ID int64 `json:"id"`
}

type ListUserReq struct {
	page.Request
	Account  *string `json:"account" form:"account"`
	NickName *string `json:"nick_name" form:"nick_name"`
	Email    *string `json:"email" form:"email"`
	Phone    *string `json:"phone" form:"phone"`
	Enabled  *bool   `json:"enabled" form:"enabled"`
}

type UpdateUserReq struct {
	UserID   int64    `json:"-"`
	NickName *string  `json:"nick_name"`
	Password *string  `json:"password"`
	Email    *string  `json:"email"`
	Phone    *string  `json:"phone"`
	Avatar   *string  `json:"avatar"`
	Enabled  *bool    `json:"enabled"`
	RoleIDs  *[]int64 `json:"roleIds"`
}

type UpdateUserRes struct{}

type DeleteUserRes struct{}

type RoleBrief struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type UserItem struct {
	ID          int64       `json:"id"`
	Account     string      `json:"account"`
	NickName    string      `json:"nickName"`
	Email       string      `json:"email"`
	Phone       string      `json:"phone"`
	Avatar      string      `json:"avatar"`
	Enabled     bool        `json:"enabled"`
	LastLoginAt *time.Time  `json:"lastLoginAt"`
	CreatedAt   time.Time   `json:"createdAt"`
	UpdatedAt   time.Time   `json:"updatedAt"`
	Roles       []RoleBrief `json:"roles"`
}
