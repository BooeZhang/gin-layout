package access

import "gin-layout/internal/shared/apperror"

// 菜单领域的错误，码与文案写在一起；状态码与取号规则见 apperror 包注释。
var (
	ErrInvalidMenuID = apperror.New(42212, "无效的菜单 ID")
	ErrMenuExists    = apperror.New(40906, "菜单已存在")
	ErrMenuNotFound  = apperror.New(40402, "菜单不存在")
)
