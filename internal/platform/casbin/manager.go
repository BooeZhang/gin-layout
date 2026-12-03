package casbin

import (
	"context"
	"fmt"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"gorm.io/gorm"

	"gin-layout/internal/kernel/policy"
)

// Manager casbin 权限管理器
type Manager struct {
	enforcer *casbin.TransactionalEnforcer
}

// New 创建 casbin 管理器
func New(db *gorm.DB, modelPath string) (*Manager, error) {
	adapter, err := gormadapter.NewTransactionalAdapterByDB(db)
	if err != nil {
		return nil, fmt.Errorf("init casbin adapter: %w", err)
	}

	enforcer, err := casbin.NewTransactionalEnforcer(modelPath, adapter)
	if err != nil {
		return nil, fmt.Errorf("init casbin enforcer: %w", err)
	}

	if err := enforcer.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("load casbin policy: %w", err)
	}

	return &Manager{enforcer: enforcer}, nil
}

// Enforce 是否可执行
func (m *Manager) Enforce(subject, object, action string) (bool, error) {
	return m.enforcer.Enforce(subject, object, action)
}

// SyncRolePermissions 同步角色权限
func (m *Manager) SyncRolePermissions(ctx context.Context, roleCode string, permissions [][]string) error {
	return m.enforcer.WithTransaction(ctx, func(_ *casbin.Transaction) error {
		if _, err := m.enforcer.DeletePermissionsForUser(roleCode); err != nil {
			return err
		}

		for _, permission := range permissions {
			if _, err := m.enforcer.AddPermissionsForUser(roleCode, permission); err != nil {
				return err
			}
		}

		return nil
	})
}

// RolePermissions 返回角色已配置的路径/方法权限
func (m *Manager) RolePermissions(_ context.Context, roleCode string) ([][]string, error) {
	rules, err := m.enforcer.GetFilteredPolicy(0, roleCode)
	if err != nil {
		return nil, err
	}

	out := make([][]string, 0, len(rules))
	for _, rule := range rules {
		if len(rule) < 3 {
			continue
		}
		out = append(out, []string{rule[1], rule[2]})
	}

	return out, nil
}

var _ policy.Manager = (*Manager)(nil)
