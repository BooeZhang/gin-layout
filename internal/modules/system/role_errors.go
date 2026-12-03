package system

import "gin-layout/internal/kernel/apperr"

var (
	ErrRoleNotFound          = apperr.New(40402, "角色不存在")
	ErrInvalidRoleID         = apperr.New(42203, "无效的角色 ID")
	ErrInvalidPermission     = apperr.New(42204, "权限项必须包含 path 和 method")
	ErrCannotModifyAdminRole = apperr.New(40303, "不能修改超级管理员权限")
)
