package web_test

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"gin-layout/internal/domain/access"
	"gin-layout/internal/http/web"
	"gin-layout/internal/shared/apperror"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/token"
)

func TestDecodeError(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want web.ErrorDescriptor
	}{
		{
			name: "sysuser not found",
			err:  access.ErrUserNotFound,
			want: web.ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40401, Message: "用户不存在"},
		},
		{
			name: "wrapped unauthenticated",
			err:  fmt.Errorf("authenticate request: %w", token.ErrUnauthenticated),
			want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40102, Message: "未登录或登录已过期"},
		},
		{
			name: "role permission not found",
			err:  access.ErrPermissionNotFound,
			want: web.ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40404, Message: "权限不存在"},
		},
		{
			name: "permission denied",
			err:  policy.ErrPermissionDenied,
			want: web.ErrorDescriptor{HTTPStatus: http.StatusForbidden, Code: 40301, Message: "没有权限"},
		},
		{
			name: "malformed body",
			err:  fmt.Errorf("%w: %v", apperror.ErrMalformedBody, errors.New("unexpected EOF")),
			want: web.ErrorDescriptor{HTTPStatus: http.StatusBadRequest, Code: 40001, Message: "请求体格式不正确"},
		},
		{
			name: "malformed query",
			err:  fmt.Errorf("%w: %v", apperror.ErrMalformedQuery, errors.New("bad number")),
			want: web.ErrorDescriptor{HTTPStatus: http.StatusBadRequest, Code: 40002, Message: "查询参数格式不正确"},
		},
		{
			name: "unknown error",
			err:  errors.New("database unavailable"),
			want: web.ErrorDescriptor{HTTPStatus: http.StatusInternalServerError, Code: 50001, Message: "internal server error"},
		},
		{
			name: "structured not found",
			err:  apperror.New(40499, "资源不存在"),
			want: web.ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40499, Message: "资源不存在"},
		},
		{
			name: "structured validation error",
			err:  apperror.New(42299, "字段不合法"),
			want: web.ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42299, Message: "字段不合法"},
		},
		{
			name: "status is derived from the code",
			err:  apperror.New(40999, "状态冲突"),
			want: web.ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40999, Message: "状态冲突"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := web.DecodeError(tc.err); got != tc.want {
				t.Fatalf("web.DecodeError() = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestDecodeErrorDomainErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		err  error
		want web.ErrorDescriptor
	}{
		{name: "invalid menu id", err: access.ErrInvalidMenuID, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42212, Message: "无效的菜单 ID"}},
		{name: "menu exists", err: access.ErrMenuExists, want: web.ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40906, Message: "菜单已存在"}},
		{name: "menu not found", err: access.ErrMenuNotFound, want: web.ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40402, Message: "菜单不存在"}},
		{name: "invalid role id", err: access.ErrInvalidRoleID, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42211, Message: "无效的角色 ID"}},
		{name: "role exists", err: access.ErrRoleExists, want: web.ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40904, Message: "角色编码已存在"}},
		{name: "role not found", err: access.ErrRoleNotFound, want: web.ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40403, Message: "角色不存在"}},
		{name: "role permission not found", err: access.ErrPermissionNotFound, want: web.ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40404, Message: "权限不存在"}},
		{name: "role disabled", err: access.ErrRoleDisabled, want: web.ErrorDescriptor{HTTPStatus: http.StatusForbidden, Code: 40303, Message: "角色已禁用"}},
		{name: "cannot delete admin role", err: access.ErrCannotDeleteAdminRole, want: web.ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40905, Message: "不允许删除管理员角色"}},
		{name: "invalid account format", err: access.ErrInvalidAccountFormat, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42201, Message: "用户名格式错"}},
		{name: "invalid user id", err: access.ErrInvalidUserID, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42210, Message: "无效的用户 ID"}},
		{name: "weak password", err: access.ErrWeakPassword, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42202, Message: "密码强度不足"}},
		{name: "account exists", err: access.ErrAccountExists, want: web.ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40901, Message: "账号已存在"}},
		{name: "user not found", err: access.ErrUserNotFound, want: web.ErrorDescriptor{HTTPStatus: http.StatusNotFound, Code: 40401, Message: "用户不存在"}},
		{name: "user disabled", err: access.ErrUserDisabled, want: web.ErrorDescriptor{HTTPStatus: http.StatusForbidden, Code: 40302, Message: "用户已禁用"}},
		{name: "cannot delete admin", err: access.ErrCannotDeleteAdmin, want: web.ErrorDescriptor{HTTPStatus: http.StatusConflict, Code: 40902, Message: "不能删除超级管理员"}},
		{name: "invalid credentials", err: access.ErrInvalidCredentials, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40107, Message: "用户名或密码错误"}},
		{name: "password identical", err: access.ErrPasswordIdentical, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnprocessableEntity, Code: 42213, Message: "新密码不能与旧密码相同"}},
		{name: "invalid access token", err: token.ErrInvalidAccessToken, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40101, Message: "访问令牌无效或缺失"}},
		{name: "unauthenticated", err: token.ErrUnauthenticated, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40102, Message: "未登录或登录已过期"}},
		{name: "token invalid", err: token.ErrTokenInvalid, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40103, Message: "令牌无效"}},
		{name: "invalid refresh token", err: token.ErrInvalidRefreshToken, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40104, Message: "刷新令牌无效"}},
		{name: "token expired", err: token.ErrTokenExpired, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40105, Message: "令牌已过期"}},
		{name: "token revoked", err: token.ErrTokenRevoked, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40106, Message: "令牌已失效"}},
		{name: "token not active", err: token.ErrTokenNotActive, want: web.ErrorDescriptor{HTTPStatus: http.StatusUnauthorized, Code: 40108, Message: "令牌尚未生效"}},
		{name: "permission denied", err: policy.ErrPermissionDenied, want: web.ErrorDescriptor{HTTPStatus: http.StatusForbidden, Code: 40301, Message: "没有权限"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := web.DecodeError(tc.err); got != tc.want {
				t.Fatalf("web.DecodeError(%q) = %#v, want %#v", tc.err, got, tc.want)
			}

			wrapped := fmt.Errorf("wrapped: %w", tc.err)
			if got := web.DecodeError(wrapped); got != tc.want {
				t.Fatalf("web.DecodeError(wrapped %q) = %#v, want %#v", tc.err, got, tc.want)
			}
		})
	}
}
