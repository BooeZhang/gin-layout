package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Group 是路由注册的薄封装，业务模块只依赖它，不直接依赖 gin.Engine。
type Group struct {
	*gin.RouterGroup
}

// NewGroup 从引擎创建根路由组。
func NewGroup(engine *gin.Engine) *Group {
	return &Group{RouterGroup: &engine.RouterGroup}
}

// Group 创建子路由组。
func (g *Group) Group(relativePath string, middleware ...gin.HandlerFunc) *Group {
	return &Group{RouterGroup: g.RouterGroup.Group(relativePath, middleware...)}
}

// Use 在当前组上追加中间件。
func (g *Group) Use(middleware ...gin.HandlerFunc) *Group {
	g.RouterGroup.Use(middleware...)
	return g
}

func (g *Group) GET(path string, h gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.handle(http.MethodGet, path, h, middleware...)
}

func (g *Group) POST(path string, h gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.handle(http.MethodPost, path, h, middleware...)
}

func (g *Group) PUT(path string, h gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.handle(http.MethodPut, path, h, middleware...)
}

func (g *Group) PATCH(path string, h gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.handle(http.MethodPatch, path, h, middleware...)
}

func (g *Group) DELETE(path string, h gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.handle(http.MethodDelete, path, h, middleware...)
}

func (g *Group) handle(method, path string, h gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	handlers := make([]gin.HandlerFunc, 0, len(middleware)+1)
	handlers = append(handlers, middleware...)
	handlers = append(handlers, h)
	g.RouterGroup.Handle(method, path, handlers...)
}
