package sysuser

import "gin-layout/internal/shared/apperror"

// 用户领域的错误，码与文案写在一起；状态码与取号规则见 apperror 包注释。
var (
	ErrInvalidAccountFormat = apperror.New(42201, "用户名格式错")
	ErrWeakPassword         = apperror.New(42202, "密码强度不足")
	ErrInvalidUserID        = apperror.New(42210, "无效的用户 ID")

	ErrAccountExists = apperror.New(40901, "账号已存在")
	ErrUserNotFound  = apperror.New(40401, "用户不存在")
	ErrUserDisabled  = apperror.New(40302, "用户已禁用")

	ErrCannotDeleteAdmin = apperror.New(40902, "不能删除超级管理员")
	ErrPasswordIdentical = apperror.New(42213, "新密码不能与旧密码相同")

	// 对"账号不存在"和"密码错误"故意使用同一文案，避免该接口被用来枚举账号。
	ErrInvalidCredentials = apperror.New(40107, "用户名或密码错误")
)
