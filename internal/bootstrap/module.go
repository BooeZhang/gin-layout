package bootstrap

import "gin-layout/internal/http/router"

// Module 是业务模块向应用贡献路由、数据模型和生命周期的唯一契约。
// 进程生命周期归 App，模块不持有 Start/Stop。
type Module interface {
	router.Mounter
	Name() string
	Models() []any
}
