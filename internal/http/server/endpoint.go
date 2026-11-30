package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/http/web"
	"gin-layout/internal/shared/apperror"
)

// TypedHandler 是带类型请求和响应的 handler 签名。
type TypedHandler[Req, Res any] func(c *gin.Context, req Req) (Res, error)

type binder func(*gin.Context, any) error

func bindJSON(c *gin.Context, dst any) error  { return c.ShouldBindJSON(dst) }
func bindQuery(c *gin.Context, dst any) error { return c.ShouldBindQuery(dst) }
func bindForm(c *gin.Context, dst any) error  { return c.ShouldBind(dst) }

// wrap 把 TypedHandler 包装成 gin.HandlerFunc：绑定 → 调用 → 统一响应。
func wrap[Req, Res any](h TypedHandler[Req, Res], bind binder, malformedCode *apperror.Error) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Req
		if err := bind(c, &req); err != nil {
			_ = c.Error(malformed(malformedCode, err))
			return
		}
		res, err := h(c, req)
		if err != nil {
			_ = c.Error(err)
			return
		}
		web.OK(c, res)
	}
}

// JSON 使用 ShouldBindJSON 绑定请求体。
func JSON[Req, Res any](h TypedHandler[Req, Res]) gin.HandlerFunc {
	return wrap(h, bindJSON, apperror.ErrMalformedBody)
}

// Query 使用 ShouldBindQuery 绑定查询参数。
func Query[Req, Res any](h TypedHandler[Req, Res]) gin.HandlerFunc {
	return wrap(h, bindQuery, apperror.ErrMalformedQuery)
}

// Form 使用 ShouldBind（混合绑定）。
func Form[Req, Res any](h TypedHandler[Req, Res]) gin.HandlerFunc {
	return wrap(h, bindForm, apperror.ErrMalformedBody)
}

// Auto 根据 HTTP 方法自动选择绑定方式：
//   - GET / DELETE → ShouldBindQuery
//   - 其他 → ShouldBindJSON
func Auto[Req, Res any](h TypedHandler[Req, Res]) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Req
		var bindErr error
		code := apperror.ErrMalformedBody
		switch c.Request.Method {
		case http.MethodGet, http.MethodDelete:
			code = apperror.ErrMalformedQuery
			bindErr = bindQuery(c, &req)
		default:
			bindErr = bindJSON(c, &req)
		}
		if bindErr != nil {
			_ = c.Error(malformed(code, bindErr))
			return
		}
		res, err := h(c, req)
		if err != nil {
			_ = c.Error(err)
			return
		}
		web.OK(c, res)
	}
}

// malformed 把解析器/校验器错误归口为 400xx，同时保留原始 cause 供日志。
func malformed(code *apperror.Error, cause error) error {
	return fmt.Errorf("%w: %v", code, cause)
}
