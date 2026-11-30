package access

import "gin-layout/internal/shared/apperror"

// 角色领域的错误，码与文案写在一起；状态码与取号规则见 apperror 包注释。
var (
	ErrInvalidRoleID      = apperror.New(42211, "无效的角色 ID")
	ErrRoleExists         = apperror.New(40904, "角色编码已存在")
	ErrRoleNotFound       = apperror.New(40403, "角色不存在")
	ErrPermissionNotFound = apperror.New(40404, "权限不存在")
	ErrRoleDisabled       = apperror.New(40303, "角色已禁用")

	ErrCannotDeleteAdminRole = apperror.New(40905, "不允许删除管理员角色")
)
