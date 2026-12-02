package httpserver

import (
	"context"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/contract/transport"
)

type requestContext struct {
	gin *gin.Context
}

func (c *requestContext) Context() context.Context  { return c.gin.Request.Context() }
func (c *requestContext) Param(name string) string  { return c.gin.Param(name) }
func (c *requestContext) BindJSON(dst any) error    { return c.gin.ShouldBindJSON(dst) }
func (c *requestContext) BindQuery(dst any) error   { return c.gin.ShouldBindQuery(dst) }
func (c *requestContext) JSON(status int, body any) { c.gin.JSON(status, body) }
func (c *requestContext) Error(err error)           { _ = c.gin.Error(err) }
func (c *requestContext) Abort()                    { c.gin.Abort() }

func toGin(h transport.Handler) gin.HandlerFunc {
	return func(c *gin.Context) { h(&requestContext{gin: c}) }
}

var _ transport.Context = (*requestContext)(nil)
