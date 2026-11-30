package web

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"gin-layout/internal/domain/menu"
	"gin-layout/internal/domain/role"
	"gin-layout/internal/domain/sysuser"
	"gin-layout/internal/shared/apperror"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/token"
)

func TestDecodeError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want ErrorDescriptor
	}{
		{
			name: "sysuser not found",
			err:  sysuser.ErrUserNotFound,
			want: ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40401, Message: "用户不存在"},
		},
		{
			name: "wrapped unauthenticated",
			err:  fmt.Errorf("authenticate request: %w", token.ErrUnauthenticated),
			want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40102, Message: "未登录或登录已过期"},
		},
		{
			name: "role permission not found",
			err:  role.ErrPermissionNotFound,
			want: ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40404, Message: "权限不存在"},
		},
		{
			name: "permission denied",
			err:  policy.ErrPermissionDenied,
			want: ErrorDescriptor{HTTPStatus: http.StatusForbidden, Code: 40301, Message: "没有权限"},
		},
		{
			name: "malformed body",
			err:  fmt.Errorf("%w: %v", apperror.ErrMalformedBody, errors.New("unexpected EOF")),
			want: ErrorDescriptor{HTTPStatus: http.StatusBadRequest, Code: 40001, Message: "请求体格式不正确"},
		},
		{
			name: "malformed query",
			err:  fmt.Errorf("%w: %v", apperror.ErrMalformedQuery, errors.New("bad number")),
			want: ErrorDescriptor{HTTPStatus: http.StatusBadRequest, Code: 40002, Message: "查询参数格式不正确"},
		},
		{
			name: "unknown error",
			err:  errors.New("database unavailable"),
			want: ErrorDescriptor{HTTPStatus: http.StatusInternalServerError, Code: 50001, Message: "internal server error"},
		},
		{
			name: "structured not found",
			err:  apperror.New(40499, "资源不存在"),
			want: ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40499, Message: "资源不存在"},
		},
		{
			name: "structured validation error",
			err:  apperror.New(42299, "字段不合法"),
			want: ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42299, Message: "字段不合法"},
		},
		{
			name: "status is derived from the code",
			err:  apperror.New(40999, "状态冲突"),
			want: ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40999, Message: "状态冲突"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DecodeError(tc.err); got != tc.want {
				t.Fatalf("DecodeError() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestDecodeErrorDomainErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want ErrorDescriptor
	}{
		{name: "invalid menu id", err: menu.ErrInvalidMenuID, want: ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42212, Message: "无效的菜单 ID"}},
		{name: "menu exists", err: menu.ErrMenuExists, want: ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40906, Message: "菜单已存在"}},
		{name: "menu not found", err: menu.ErrMenuNotFound, want: ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40402, Message: "菜单不存在"}},
		{name: "invalid role id", err: role.ErrInvalidRoleID, want: ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42211, Message: "无效的角色 ID"}},
		{name: "role exists", err: role.ErrRoleExists, want: ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40904, Message: "角色编码已存在"}},
		{name: "role not found", err: role.ErrRoleNotFound, want: ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40403, Message: "角色不存在"}},
		{name: "role permission not found", err: role.ErrPermissionNotFound, want: ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40404, Message: "权限不存在"}},
		{name: "role disabled", err: role.ErrRoleDisabled, want: ErrorDescriptor{HTTPStatus: http.StatusForbidden, Code: 40303, Message: "角色已禁用"}},
		{name: "cannot delete admin role", err: role.ErrCannotDeleteAdminRole, want: ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40905, Message: "不允许删除管理员角色"}},
		{name: "invalid account format", err: sysuser.ErrInvalidAccountFormat, want: ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42201, Message: "用户名格式错"}},
		{name: "invalid user id", err: sysuser.ErrInvalidUserID, want: ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42210, Message: "无效的用户 ID"}},
		{name: "weak password", err: sysuser.ErrWeakPassword, want: ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42202, Message: "密码强度不足"}},
		{name: "account exists", err: sysuser.ErrAccountExists, want: ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40901, Message: "账号已存在"}},
		{name: "user not found", err: sysuser.ErrUserNotFound, want: ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40401, Message: "用户不存在"}},
		{name: "user disabled", err: sysuser.ErrUserDisabled, want: ErrorDescriptor{HTTPStatus: http.StatusForbidden, Code: 40302, Message: "用户已禁用"}},
		{name: "cannot delete admin", err: sysuser.ErrCannotDeleteAdmin, want: ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40902, Message: "不能删除超级管理员"}},
		{name: "invalid credentials", err: sysuser.ErrInvalidCredentials, want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40107, Message: "用户名或密码错误"}},
		{name: "password identical", err: sysuser.ErrPasswordIdentical, want: ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42213, Message: "新密码不能与旧密码相同"}},
		{name: "invalid access token", err: token.ErrInvalidAccessToken, want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40101, Message: "访问令牌无效或缺失"}},
		{name: "unauthenticated", err: token.ErrUnauthenticated, want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40102, Message: "未登录或登录已过期"}},
		{name: "token invalid", err: token.ErrTokenInvalid, want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40103, Message: "令牌无效"}},
		{name: "invalid refresh token", err: token.ErrInvalidRefreshToken, want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40104, Message: "刷新令牌无效"}},
		{name: "token expired", err: token.ErrTokenExpired, want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40105, Message: "令牌已过期"}},
		{name: "token revoked", err: token.ErrTokenRevoked, want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40106, Message: "令牌已失效"}},
		{name: "token not active", err: token.ErrTokenNotActive, want: ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40108, Message: "令牌尚未生效"}},
		{name: "permission denied", err: policy.ErrPermissionDenied, want: ErrorDescriptor{HTTPStatus: http.StatusForbidden, Code: 40301, Message: "没有权限"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DecodeError(tc.err); got != tc.want {
				t.Fatalf("DecodeError(%q) = %#v, want %#v", tc.err, got, tc.want)
			}

			wrapped := fmt.Errorf("wrapped: %w", tc.err)
			if got := DecodeError(wrapped); got != tc.want {
				t.Fatalf("DecodeError(wrapped %q) = %#v, want %#v", tc.err, got, tc.want)
			}
		})
	}
}
