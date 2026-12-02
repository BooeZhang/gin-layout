package httpserver

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/kernel/apperr"
)

// Response 是所有成功响应的统一信封。
type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// TypedHandler 是绑定与序列化由框架统一处理的业务 Handler。
type TypedHandler[Req, Res any] func(c *gin.Context, req Req) (Res, error)

func JSON[Req, Res any](h TypedHandler[Req, Res]) gin.HandlerFunc {
	return wrap(h, func(c *gin.Context, dst any) error { return c.ShouldBindJSON(dst) }, apperr.ErrMalformedBody)
}

func Query[Req, Res any](h TypedHandler[Req, Res]) gin.HandlerFunc {
	return wrap(h, func(c *gin.Context, dst any) error { return c.ShouldBindQuery(dst) }, apperr.ErrMalformedQuery)
}

func wrap[Req, Res any](h TypedHandler[Req, Res], bind func(*gin.Context, any) error, malformed *apperr.Error) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req Req
		if err := bind(c, &req); err != nil {
			_ = c.Error(fmt.Errorf("%w: %v", malformed, err))
			c.Abort()
			return
		}

		res, err := h(c, req)
		if err != nil {
			_ = c.Error(err)
			c.Abort()
			return
		}

		writeOK(c, res)
	}
}

func writeOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "ok", Data: data})
}

type errorDescriptor struct {
	HTTPStatus int
	Code       int
	Message    string
}

func decodeError(err error) errorDescriptor {
	if err == nil {
		return errorDescriptor{HTTPStatus: http.StatusOK, Code: 0, Message: "ok"}
	}

	var appErr *apperr.Error
	if errors.As(err, &appErr) && appErr != nil {
		return errorDescriptor{HTTPStatus: appErr.Status(), Code: appErr.Code(), Message: appErr.Message()}
	}

	return errorDescriptor{
		HTTPStatus: http.StatusInternalServerError,
		Code:       apperr.ErrInternal.Code(),
		Message:    apperr.ErrInternal.Message(),
	}
}

func writeError(c *gin.Context, err error) {
	d := decodeError(err)
	c.JSON(d.HTTPStatus, Response{Code: d.Code, Message: d.Message})
}
