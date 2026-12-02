// Package transport 定义业务模块声明 HTTP 接口所需的最小契约。
// domain 只依赖本包，不依赖 gin。
package transport

import (
	"context"
	"fmt"
	"net/http"

	"gin-layout/internal/contract/apperr"
)

type Context interface {
	Context() context.Context

	Param(name string) string

	BindJSON(dst any) error
	BindQuery(dst any) error

	JSON(status int, body any)
	Error(err error)
	Abort()
}

type Handler func(Context)

type OptionKind int

const (
	OptionAuth OptionKind = iota + 1
	OptionPermit
)

// Option 是路由级横切能力声明，由框架层解释。
type Option struct {
	kind OptionKind
	perm string
}

func (o Option) Kind() OptionKind   { return o.kind }
func (o Option) Permission() string { return o.perm }

func Auth() Option              { return Option{kind: OptionAuth} }
func Permit(code string) Option { return Option{kind: OptionPermit, perm: code} }

type Router interface {
	Group(prefix string, opts ...Option) Router
	GET(path string, h Handler, opts ...Option)
	POST(path string, h Handler, opts ...Option)
	PUT(path string, h Handler, opts ...Option)
	PATCH(path string, h Handler, opts ...Option)
	DELETE(path string, h Handler, opts ...Option)
}

type TypedHandler[Req, Res any] func(c Context, req Req) (Res, error)

type Response struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func writeOK(c Context, data any) {
	c.JSON(http.StatusOK, Response{Code: 0, Message: "ok", Data: data})
}

func wrap[Req, Res any](h TypedHandler[Req, Res], bind func(Context, any) error, malformed *apperr.Error) Handler {
	return func(c Context) {
		var req Req
		if err := bind(c, &req); err != nil {
			c.Error(fmt.Errorf("%w: %v", malformed, err))
			c.Abort()
			return
		}
		res, err := h(c, req)
		if err != nil {
			c.Error(err)
			c.Abort()
			return
		}
		writeOK(c, res)
	}
}

func JSON[Req, Res any](h TypedHandler[Req, Res]) Handler {
	return wrap(h, func(c Context, dst any) error { return c.BindJSON(dst) }, apperr.ErrMalformedBody)
}

func Query[Req, Res any](h TypedHandler[Req, Res]) Handler {
	return wrap(h, func(c Context, dst any) error { return c.BindQuery(dst) }, apperr.ErrMalformedQuery)
}
