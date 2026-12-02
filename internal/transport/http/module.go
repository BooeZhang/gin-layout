// Package httptransport 承载 HTTP 适配层与路由注册。
package httptransport

import "github.com/gin-gonic/gin"

// Mounter 是可挂载到 HTTP 路由的业务模块。
type Mounter interface {
	Mount(*gin.RouterGroup)
}
