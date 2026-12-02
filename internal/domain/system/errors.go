package system

import "gin-layout/internal/contract/apperr"

var (
	ErrInvalidCredentials = apperr.New(40107, "用户名或密码错误")
	ErrUserDisabled       = apperr.New(40302, "用户已禁用")
	ErrUserNotFound       = apperr.New(40401, "用户不存在")
	ErrAccountExists      = apperr.New(40901, "账号已存在")
	ErrInvalidAccount     = apperr.New(42201, "用户名格式错误")
	ErrWeakPassword       = apperr.New(42202, "密码强度不足")
)
