// Package domain 汇总全部业务模块。
//
// 新增模块：make new-module name=orders，生成器会自动在下面插入一行。
package domain

import (
	"gin-layout/internal/contract/migration"
	"gin-layout/internal/contract/module"
	"gin-layout/internal/domain/health"
	"gin-layout/internal/domain/system"
	// scaffold:imports
)

// Definitions 是应用内业务模块的唯一清单，注册顺序决定初始化与挂载顺序。
var Definitions = []module.Definition{
	health.Definition,
	system.Definition,
	// scaffold:insert
}

func Migrations() []migration.Step {
	return module.Migrations(Definitions...)
}
