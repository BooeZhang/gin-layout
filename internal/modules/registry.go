// Package modules 汇总业务模块清单
package modules

import (
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/modules/health"
	"gin-layout/internal/modules/system"
	// scaffold:imports
)

// Definitions 是应用内所有模块的唯一清单。
var Definitions = []module.Definition{
	health.Definition,
	system.Definition,
	// scaffold:insert
}
