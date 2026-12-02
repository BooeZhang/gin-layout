package policy

import (
	"context"

	"gin-layout/internal/contract/apperr"
)

var ErrPermissionDenied = apperr.New(40301, "没有权限")

type Manager interface {
	Enforce(subject, object, action string) (bool, error)
	SyncUserRoles(ctx context.Context, account string, roleCodes []string) error
	SyncRolePermissions(ctx context.Context, roleCode string, permissions [][]string) error
}
