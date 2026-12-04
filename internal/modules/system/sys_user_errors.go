package system

import "gin-layout/internal/kernel/apperr"

var (
	ErrInvalidCredentials = apperr.New(40107, "用户名或密码错误")
	ErrUserDisabled       = apperr.New(40302, "用户已禁用")
	ErrUserNotFound       = apperr.New(40401, "用户不存在")
	ErrAccountExists      = apperr.New(40901, "账号已存在")
	ErrInvalidUserID      = apperr.New(42201, "无效的用户 ID")
	ErrInvalidAccount     = apperr.New(42202, "用户名至少 3 个字符")
	ErrWeakPassword       = apperr.New(42209, "密码至少 6 个字符")
	ErrPasswordIdentical  = apperr.New(42210, "新密码不能与原密码相同")
	ErrCannotDeleteAdmin  = apperr.New(40305, "不能删除超级管理员")
)
