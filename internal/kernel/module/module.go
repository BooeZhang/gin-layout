// Package module 定义业务模块的装配契约
package module

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gin-layout/config"
	"gin-layout/internal/kernel/auth"
	"gin-layout/internal/kernel/policy"
)

// Module 是业务模块的最小接口。
// 需要注册 HTTP 路由的模块实现 platform/httpserver.RouteRegistrar；
// 需要启动前初始化的模块实现 Initializer。
type Module interface {
	Name() string
}

// Initializer 是可选接口，需要在 HTTP 启动前初始化数据的模块实现它
type Initializer interface {
	Init(context.Context) error
}

// Deps 是组合根提供给业务模块的共享基础设施
type Deps struct {
	DB     *gorm.DB
	Redis  redis.UniversalClient
	Auth   auth.Manager
	Policy policy.Manager
	Config *config.Config
}

// Definition 描述模块的模型与构造方式
type Definition struct {
	Models []any
	New    func(Deps) (Module, error)
}

// Build 构造模块清单
func Build(defs []Definition, deps Deps) ([]Module, error) {
	modules := make([]Module, 0, len(defs))
	for i, def := range defs {
		if def.New == nil {
			return nil, fmt.Errorf("module #%d has no factory", i)
		}

		m, err := def.New(deps)
		if err != nil {
			return nil, fmt.Errorf("build module #%d: %w", i, err)
		}

		modules = append(modules, m)
	}

	return modules, nil
}

// Validate 检查模块名非空且不重复
func Validate(modules []Module) error {
	seen := make(map[string]struct{}, len(modules))
	for i, m := range modules {
		if m == nil {
			return fmt.Errorf("module #%d is nil", i)
		}

		name := m.Name()
		if name == "" {
			return fmt.Errorf("module #%d has empty name", i)
		}

		if _, ok := seen[name]; ok {
			return fmt.Errorf("duplicate module %q", name)
		}

		seen[name] = struct{}{}
	}

	return nil
}

func Models(defs ...Definition) []any {
	models := make([]any, 0, len(defs))
	for _, def := range defs {
		models = append(models, def.Models...)
	}

	return models
}
