package httpserver

import "github.com/gin-gonic/gin"

// RouteRegistrar 是模块可选实现的路由注册接口
type RouteRegistrar interface {
	RegisterRoutes(*gin.RouterGroup)
}
