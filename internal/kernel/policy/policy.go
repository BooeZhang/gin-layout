package policy

import (
	"context"

	"gin-layout/internal/kernel/apperr"
)

var ErrPermissionDenied = apperr.New(40301, "没有权限")

type Manager interface {
	Enforce(subject, object, action string) (bool, error)
	SyncRolePermissions(ctx context.Context, roleCode string, permissions [][]string) error
	RolePermissions(ctx context.Context, roleCode string) ([][]string, error)
	SyncUserRoles(ctx context.Context, account string, roleCodes []string) error
	DeleteUser(ctx context.Context, account string) error
	DeleteRole(ctx context.Context, roleCode string) error
}
