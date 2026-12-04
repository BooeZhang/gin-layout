package middleware

import (
	"github.com/gin-gonic/gin"

	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/kernel/reqctx"
)

// RBAC 按账号、请求路径与 HTTP 方法校验
func RBAC(policies policy.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		if policies == nil {
			_ = c.Error(auth.ErrUnauthenticated)
			c.Abort()
			return
		}

		user, ok := reqctx.User(c.Request.Context())
		if !ok {
			_ = c.Error(auth.ErrUnauthenticated)
			c.Abort()
			return
		}

		obj := c.FullPath()
		if obj == "" {
			obj = c.Request.URL.Path
		}
		act := c.Request.Method

		allowed, err := policies.Enforce(user.Account, obj, act)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}
		if allowed {
			c.Next()
			return
		}

		_ = c.Error(policy.ErrPermissionDenied)
		c.Abort()
	}
}
