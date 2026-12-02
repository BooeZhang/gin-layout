package bootstrap

import (
	"gin-layout/internal/domain/system/seed"
	"gin-layout/internal/kernel/migration"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/transport/http/health"
	"gin-layout/internal/transport/http/role"
	"gin-layout/internal/transport/http/user"
	// scaffold:imports
)

// Definitions 是应用内业务模块的唯一清单, 注册顺序决定初始化与挂载顺序。
var Definitions = []module.Definition{
	health.Definition,
	role.Definition,
	user.Definition,
	seed.Definition,
	// scaffold:insert
}

func Migrations() []migration.Step {
	return module.Migrations(Definitions...)
}
