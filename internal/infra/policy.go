package infra

import (
	"context"
	"fmt"
	"time"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const rbacReloadChannel = "rbac:reload"

type roleCodeFinder interface {
	FindCodesByIDs(ctx context.Context, ids []int64) ([]string, error)
}

// CasbinManager 权限管理对象
type CasbinManager struct {
	db          *gorm.DB
	roles       roleCodeFinder
	modelPath   string
	enforcer    *casbin.TransactionalEnforcer
	redisClient redis.UniversalClient
	cancel      context.CancelFunc
	done        chan struct{}
}

// NewCasbinManager 初始化一个权限管理对象
func NewCasbinManager(db *gorm.DB, roles roleCodeFinder, modelPath string, redisClient redis.UniversalClient) (*CasbinManager, error) {
	adapter, err := gormadapter.NewTransactionalAdapterByDB(db)
	if err != nil {
		return nil, fmt.Errorf("init casbin gorm adapter: %w", err)
	}

	enforcer, err := casbin.NewTransactionalEnforcer(modelPath, adapter)
	if err != nil {
		return nil, fmt.Errorf("init casbin enforcer: %w", err)
	}

	c := &CasbinManager{
		db:          db,
		roles:       roles,
		modelPath:   modelPath,
		enforcer:    enforcer,
		redisClient: redisClient,
	}

	if err := c.enforcer.LoadPolicy(); err != nil {
		return nil, fmt.Errorf("load casbin enforcer: %w", err)
	}

	return c, nil
}

// SyncSysUserRoles 根据角色 code 同步用户角色
func (m *CasbinManager) SyncSysUserRoles(ctx context.Context, userAccount string, roleCodes []string) error {
	if len(roleCodes) == 0 {
		_, err := m.enforcer.DeleteRolesForUser(userAccount)
		if err == nil {
			m.publishReload(ctx)
		}
		return err
	}

	err := m.enforcer.WithTransaction(ctx, func(tx *casbin.Transaction) error {
		if _, err := m.enforcer.DeleteRolesForUser(userAccount); err != nil {
			return fmt.Errorf("delete user roles: %w", err)
		}

		if _, err := m.enforcer.AddRolesForUser(userAccount, roleCodes); err != nil {
			return fmt.Errorf("add user roles: %w", err)
		}

		return nil
	})
	if err == nil {
		m.publishReload(ctx)
	}
	return err
}

// SyncSysUserRolesByIDs 根据角色 ID 同步用户角色
func (m *CasbinManager) SyncSysUserRolesByIDs(ctx context.Context, userAccount string, roleIDs []int64) error {
	if len(roleIDs) == 0 {
		return m.SyncSysUserRoles(ctx, userAccount, nil)
	}

	if m.roles == nil {
		return fmt.Errorf("role repository is nil")
	}

	roleCodes, err := m.roles.FindCodesByIDs(ctx, roleIDs)
	if err != nil {
		return err
	}

	return m.SyncSysUserRoles(ctx, userAccount, roleCodes)
}

// SyncRolePermissions 同步角色权限
func (m *CasbinManager) SyncRolePermissions(ctx context.Context, roleCode string, permissions [][]string) error {
	err := m.enforcer.WithTransaction(ctx, func(tx *casbin.Transaction) error {
		if _, err := m.enforcer.DeletePermissionsForUser(roleCode); err != nil {
			return fmt.Errorf("delete role permissions: %w", err)
		}

		for _, permission := range permissions {
			if _, err := m.enforcer.AddPermissionsForUser(roleCode, permission); err != nil {
				return fmt.Errorf("add role permissions (role=%s, permission=%v): %w", roleCode, permission, err)
			}
		}
		return nil
	})
	if err == nil {
		m.publishReload(ctx)
	}
	return err
}

// AddRoleToUser 用户添加角色
func (m *CasbinManager) AddRoleToUser(ctx context.Context, userAccount string, roleCode string) error {
	if _, err := m.enforcer.AddRoleForUser(userAccount, roleCode); err != nil {
		return fmt.Errorf("add role to user: %w", err)
	}
	m.publishReload(ctx)
	return nil
}

// DeleteRole 删除角色
func (m *CasbinManager) DeleteRole(ctx context.Context, roleCode string) error {
	if _, err := m.enforcer.DeleteRole(roleCode); err != nil {
		return fmt.Errorf("delete role: %w", err)
	}
	m.publishReload(ctx)
	return nil
}

func (m *CasbinManager) Enforce(subject, object, action string) (bool, error) {
	return m.enforcer.Enforce(subject, object, action)
}

// Start 启动多副本策略刷新：订阅 Redis 通知，并每 30 秒对账一次。
func (m *CasbinManager) Start(parent context.Context) {
	if m.redisClient == nil || m.cancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	m.cancel = cancel
	m.done = make(chan struct{})
	go m.watch(ctx)
}

func (m *CasbinManager) watch(ctx context.Context) {
	defer close(m.done)

	sub := m.redisClient.Subscribe(ctx, rbacReloadChannel)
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

// Close 停止刷新协程。
func (m *CasbinManager) Close() {
	if m.cancel == nil {
		return
	}
	m.cancel()
	<-m.done
	m.cancel = nil
}

func (m *CasbinManager) publishReload(ctx context.Context) {
	if m.redisClient == nil {
		return
	}
	_ = m.redisClient.Publish(ctx, rbacReloadChannel, "1").Err()
}
