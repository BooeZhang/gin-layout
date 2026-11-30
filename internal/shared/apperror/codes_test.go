package apperror_test

import (
	"testing"

	"gin-layout/internal/domain/menu"
	"gin-layout/internal/domain/role"
	"gin-layout/internal/domain/sysuser"
	"gin-layout/internal/shared/apperror"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/token"
)

// allSentinelErrors 是分布在各包里的全部业务错误。新增错误时把它加进这里，
// 下面的测试会检查唯一性与状态段合法性。Go 的包级 var 无法自枚举，
// 这份清单就是唯一的人工维护点。
var allSentinelErrors = []*apperror.Error{
	sysuser.ErrInvalidAccountFormat,
	sysuser.ErrWeakPassword,
	sysuser.ErrInvalidUserID,
	sysuser.ErrAccountExists,
	sysuser.ErrUserNotFound,
	sysuser.ErrUserDisabled,
	sysuser.ErrCannotDeleteAdmin,
	sysuser.ErrPasswordIdentical,
	sysuser.ErrInvalidCredentials,
	role.ErrInvalidRoleID,
	role.ErrRoleExists,
	role.ErrRoleNotFound,
	role.ErrPermissionNotFound,
	role.ErrRoleDisabled,
	role.ErrCannotDeleteAdminRole,
	menu.ErrInvalidMenuID,
	menu.ErrMenuExists,
	menu.ErrMenuNotFound,
	token.ErrInvalidAccessToken,
	token.ErrUnauthenticated,
	token.ErrTokenInvalid,
	token.ErrInvalidRefreshToken,
	token.ErrTokenExpired,
	token.ErrTokenRevoked,
	token.ErrTokenNotActive,
	policy.ErrPermissionDenied,
	apperror.ErrMalformedBody,
	apperror.ErrMalformedQuery,
	apperror.ErrInternal,
}

// allowedStatuses 是 apperror 文档里允许出现的状态段。新状态必须先改文档再改这里。
var allowedStatuses = map[int]bool{
	400: true,
	401: true,
	403: true,
	404: true,
	409: true,
	413: true,
	422: true,
	429: true,
	500: true,
}

func TestErrorCodesAreUniqueAndValid(t *testing.T) {
	seen := make(map[int]*apperror.Error, len(allSentinelErrors))

	for _, err := range allSentinelErrors {
		if prev, ok := seen[err.Code()]; ok {
			t.Errorf("error code %d is used by both %q and %q", err.Code(), prev.Message(), err.Message())
			continue
		}
		seen[err.Code()] = err

		if err.Code() < 10000 || err.Code() > 99999 {
			t.Errorf("error code %d (%q) is not a five-digit code", err.Code(), err.Message())
		}
		if !allowedStatuses[err.Code()/100] {
			t.Errorf("error code %d (%q) has disallowed status prefix %d", err.Code(), err.Message(), err.Code()/100)
		}
	}
}
