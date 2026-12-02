// Package module 定义业务模块的装配契约。
//
// 新增业务模块只需要在 internal/domain/registry.go 追加一行 Definition，
// 框架层不需要任何修改。
package module

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gin-layout/config"
	"gin-layout/internal/contract/auth"
	"gin-layout/internal/contract/migration"
	"gin-layout/internal/contract/policy"
	"gin-layout/internal/contract/transport"
)

type Module interface {
	Name() string
	Mount(transport.Router)
}

// Initializer 是可选接口：需要在 HTTP 启动前播种数据的模块实现它。
type Initializer interface {
	Init(context.Context) error
}

// Deps 是框架提供给业务模块的基础设施。
// 新增共享基础设施时在这里加字段；新增业务模块不需要修改这里。
type Deps struct {
	DB     *gorm.DB
	Redis  redis.UniversalClient
	Auth   auth.Manager
	Policy policy.Manager
	Config *config.Config
}

type Factory func(Deps) (Module, error)

type Definition struct {
	Migrations []migration.Step
	New        Factory
}

func Build(defs []Definition, deps Deps) ([]Module, error) {
	modules := make([]Module, 0, len(defs))
	seen := make(map[string]struct{}, len(defs))
	for i, def := range defs {
		if def.New == nil {
			return nil, fmt.Errorf("module #%d has no factory", i)
		}
		m, err := def.New(deps)
		if err != nil {
			return nil, fmt.Errorf("build module #%d: %w", i, err)
		}
		if m == nil {
			return nil, fmt.Errorf("module #%d factory returned nil", i)
		}
		name := m.Name()
		if name == "" {
			return nil, fmt.Errorf("module #%d has empty name", i)
		}
		if _, ok := seen[name]; ok {
			return nil, fmt.Errorf("duplicate module %q", name)
		}
		seen[name] = struct{}{}
		modules = append(modules, m)
	}
	return modules, nil
}

func Migrations(defs ...Definition) []migration.Step {
	steps := make([]migration.Step, 0, len(defs))
	for _, def := range defs {
		steps = append(steps, def.Migrations...)
	}
	return steps
}
