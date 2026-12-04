package system

import "gin-layout/internal/kernel/apperr"

var (
	ErrMenuNotFound     = apperr.New(40403, "菜单不存在")
	ErrMenuExists       = apperr.New(40902, "菜单编码已存在")
	ErrInvalidMenuID    = apperr.New(42205, "无效的菜单 ID")
	ErrInvalidMenuType  = apperr.New(42206, "菜单类型必须是 catalog、menu 或 button")
	ErrInvalidMenuInput = apperr.New(42207, "菜单名称和编码不能为空")
)
