package middleware

import (
	"gin-layout/internal/infra/log"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/http/web"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		descriptor := web.DecodeError(err)

		// 5xx 是程序 bug 或依赖故障，打 error 并保留 cause；
		// 4xx 是客户端问题，打 debug，避免日志被 404/422 淹没。
		logger := log.Ctx(c.Request.Context())
		evt := logger.Debug()
		if descriptor.HTTPStatus >= 500 {
			evt = logger.Error()
		}

		evt.Err(err).
			Int("biz_code", descriptor.Code).
			Int("http_status", descriptor.HTTPStatus).
			Str("biz_message", descriptor.Message).
			Msg("request failed")

		web.Error(c, err)
		c.Abort()
	}
}
