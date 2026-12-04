package system

import "gin-layout/internal/kernel/apperr"

var (
	ErrRoleNotFound          = apperr.New(40402, "角色不存在")
	ErrInvalidRoleID         = apperr.New(42203, "无效的角色 ID")
	ErrRoleExists            = apperr.New(40903, "角色编码已存在")
	ErrInvalidRoleInput      = apperr.New(42208, "角色名和编码不能为空")
	ErrCannotModifyAdminRole = apperr.New(40303, "不能修改超级管理员权限")
	ErrCannotDeleteAdminRole = apperr.New(40304, "不能删除超级管理员角色")
)
