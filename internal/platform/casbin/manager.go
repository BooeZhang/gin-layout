package casbin

import (
	"context"
	"fmt"
	"time"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	redislib "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"gin-layout/internal/kernel/policy"
)

const reloadChannel = "rbac:reload"

// Manager casbin 权限管理器
type Manager struct {
	enforcer *casbin.TransactionalEnforcer
	redis    redislib.UniversalClient
	cancel   context.CancelFunc
	done     chan struct{}
}

// New 创建 casbin 管理器
func New(db *gorm.DB, modelPath string, redis redislib.UniversalClient) (*Manager, error) {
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

	return &Manager{enforcer: enforcer, redis: redis}, nil
}

// Enforce 是否可执行
func (m *Manager) Enforce(subject, object, action string) (bool, error) {
	return m.enforcer.Enforce(subject, object, action)
}

// SyncUserRoles 同步用户的角色
func (m *Manager) SyncUserRoles(ctx context.Context, account string, roleCodes []string) error {
	err := m.enforcer.WithTransaction(ctx, func(_ *casbin.Transaction) error {
		if _, err := m.enforcer.DeleteRolesForUser(account); err != nil {
			return err
		}

		if len(roleCodes) == 0 {
			return nil
		}
		_, err := m.enforcer.AddRolesForUser(account, roleCodes)

		return err
	})

	if err == nil {
		m.publish(ctx)
	}

	return err
}

// SyncRolePermissions 同步角色的权限
func (m *Manager) SyncRolePermissions(ctx context.Context, roleCode string, permissions [][]string) error {
	err := m.enforcer.WithTransaction(ctx, func(_ *casbin.Transaction) error {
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

	if err == nil {
		m.publish(ctx)
	}

	return err
}

func (m *Manager) Start(ctx context.Context) {
	if m.redis == nil || m.cancel != nil {
		return
	}

	ctx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	m.done = make(chan struct{})

	go m.watch(ctx)
}

func (m *Manager) watch(ctx context.Context) {
	defer close(m.done)

	sub := m.redis.Subscribe(ctx, reloadChannel)
	defer sub.Close()

	messages := sub.Channel()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = m.enforcer.LoadPolicy()
		case _, ok := <-messages:
			if !ok {
				return
			}
			_ = m.enforcer.LoadPolicy()
		}
	}
}

func (m *Manager) Close() {
	if m.cancel == nil {
		return
	}
	m.cancel()
	<-m.done
	m.cancel = nil
}

func (m *Manager) publish(ctx context.Context) {
	if m.redis == nil {
		return
	}
	_ = m.redis.Publish(ctx, reloadChannel, "1").Err()
}

var _ policy.Manager = (*Manager)(nil)
