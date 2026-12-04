package casbin

import (
	"context"
	"fmt"
	"slices"
	"strings"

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

// SyncUserRoles 同步用户-角色关系；与现有 g 策略一致时直接返回。
func (m *Manager) SyncUserRoles(ctx context.Context, account string, roleCodes []string) error {
	roles := normalizeUserRoles(roleCodes)

	current, err := m.enforcer.GetRolesForUser(account)
	if err != nil {
		return err
	}
	if slices.Equal(normalizeUserRoles(current), roles) {
		return nil
	}

	return m.enforcer.WithTransaction(ctx, func(_ *casbin.Transaction) error {
		if _, err := m.enforcer.DeleteRolesForUser(account); err != nil {
			return err
		}
		if len(roles) == 0 {
			return nil
		}

		_, err := m.enforcer.AddRolesForUser(account, roles)
		return err
	})
}

// DeleteUser 删除用户的 g 关系。账号不直接绑定 p，避免与同名角色码冲突。
func (m *Manager) DeleteUser(ctx context.Context, account string) error {
	return m.enforcer.WithTransaction(ctx, func(_ *casbin.Transaction) error {
		_, err := m.enforcer.DeleteRolesForUser(account)
		return err
	})
}

// DeleteRole 删除角色的 p 策略和成员 g 关系。
// 只按 g 的第二个字段匹配角色，避免删除与角色码同名的账号自身的角色关系。
func (m *Manager) DeleteRole(ctx context.Context, roleCode string) error {
	return m.enforcer.WithTransaction(ctx, func(_ *casbin.Transaction) error {
		if _, err := m.enforcer.DeletePermissionsForUser(roleCode); err != nil {
			return err
		}

		_, err := m.enforcer.RemoveFilteredGroupingPolicy(1, roleCode)
		return err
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

func normalizeUserRoles(roleCodes []string) []string {
	roles := make([]string, 0, len(roleCodes))
	seen := make(map[string]struct{}, len(roleCodes))
	for _, code := range roleCodes {
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		roles = append(roles, code)
	}
	slices.Sort(roles)
	return roles
}

var _ policy.Manager = (*Manager)(nil)
