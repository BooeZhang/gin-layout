package router

import (
	"github.com/gin-gonic/gin"

	"gin-layout/internal/http/server"
)

// Mounter 是业务模块向 HTTP 层贡献路由的最小契约。
type Mounter interface {
	Mount(*server.Group)
}

// Mount 把模块的路由挂载到引擎上。
func Mount(engine *gin.Engine, modules ...Mounter) {
	root := server.NewGroup(engine)
	for _, m := range modules {
		m.Mount(root)
	}
}

// Adapter 把模块列表适配为 server.Router，供 bootstrap 传给 HTTP 服务器。
func Adapter(modules ...Mounter) server.Router {
	return mountAdapter(modules)
}

type mountAdapter []Mounter

func (m mountAdapter) Register(engine *gin.Engine) {
	Mount(engine, m...)
}
