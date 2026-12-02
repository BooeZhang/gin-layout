package user

import (
	"time"

	domainuser "gin-layout/internal/domain/system/user"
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

type CreateUserReq struct {
	Account  string  `json:"account" binding:"required"`
	Password string  `json:"password" binding:"required"`
	NickName string  `json:"nickName"`
	RoleIDs  []int64 `json:"roleIds"`
}

type CreateUserRes struct {
	ID int64 `json:"id"`
}

type ListUserReq struct {
	page.Request
	Account *string `json:"account" form:"account"`
	Enabled *bool   `json:"enabled" form:"enabled"`
}

type UserItem struct {
	ID          int64       `json:"id"`
	Account     string      `json:"account"`
	NickName    string      `json:"nickName"`
	Enabled     bool        `json:"enabled"`
	LastLoginAt *time.Time  `json:"lastLoginAt"`
	CreatedAt   time.Time   `json:"createdAt"`
	Roles       []RoleBrief `json:"roles"`
}

type RoleBrief struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

func fromDomain(item domainuser.Item) UserItem {
	roles := make([]RoleBrief, 0, len(item.Roles))
	for _, r := range item.Roles {
		roles = append(roles, RoleBrief{ID: r.ID, Code: r.Code, Name: r.Name})
	}

	return UserItem{
		ID:          item.ID,
		Account:     item.Account,
		NickName:    item.NickName,
		Enabled:     item.Enabled,
		LastLoginAt: item.LastLoginAt,
		CreatedAt:   item.CreatedAt,
		Roles:       roles,
	}
}
