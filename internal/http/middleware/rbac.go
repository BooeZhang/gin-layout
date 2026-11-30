package middleware

import (
	"gin-layout/internal/infra/log"
	"gin-layout/internal/shared/policy"
	"gin-layout/internal/shared/reqctx"
	"gin-layout/internal/shared/token"

	"github.com/gin-gonic/gin"
)

// Require 校验当前用户是否拥有指定权限码。
// 权限码由路由声明，避免每次请求从菜单表做 URL → 权限码查表。
func Require(enforcer policy.Manager, code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if enforcer == nil {
			_ = c.Error(token.ErrUnauthenticated)
			c.Abort()
			return
		}

		user, ok := reqctx.CurrentUserFromContext(c.Request.Context())
		if !ok {
			_ = c.Error(token.ErrUnauthenticated)
			c.Abort()
			return
		}

		pass, err := enforcer.Enforce(user.Account, code, "exec")
		if err != nil {
			log.Ctx(c.Request.Context()).Error().Err(err).
				Str("userAccount", user.Account).
				Str("url", c.Request.URL.Path).
				Str("method", c.Request.Method).
				Str("permissionCode", code).
				Msg("enforcer.Enforce failed")
			_ = c.Error(err)
			c.Abort()
			return
		}

		if !pass {
			_ = c.Error(policy.ErrPermissionDenied)
			c.Abort()
			return
		}

		c.Next()
	}
}
