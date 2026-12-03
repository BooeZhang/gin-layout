package middleware

import (
	"github.com/gin-gonic/gin"

	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/reqctx"
)

// Auth 校验 access token 并把当前用户写入请求上下文
func Auth(tokens auth.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, err := auth.ParseBearer(c.GetHeader("Authorization"))
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		claims, err := tokens.Parse(raw)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		if claims.Type != auth.TypeAccess {
			_ = c.Error(auth.ErrInvalidAccessToken)
			c.Abort()
			return
		}

		revoked, err := tokens.IsRevoked(c.Request.Context(), raw)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		if revoked {
			_ = c.Error(auth.ErrTokenRevoked)
			c.Abort()
			return
		}

		ctx := c.Request.Context()
		ctx = reqctx.WithCurrentUser(ctx, reqctx.CurrentUser{
			UserID:  claims.UserID,
			Account: claims.Subject,
			Roles:   claims.Roles,
		})
		ctx = reqctx.WithCurrentToken(ctx, raw)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
