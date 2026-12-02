package seed

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"gin-layout/config"
	"gin-layout/internal/domain/system/role"
	"gin-layout/internal/domain/system/user"
	"gin-layout/internal/kernel/module"
	"gin-layout/internal/kernel/policy"
)

type seedConfig struct {
	account  string
	password string
	roleName string
	roleCode string
}

func seedConfigFrom(cfg *config.Config) seedConfig {
	if cfg == nil {
		return seedConfig{}
	}
	return seedConfig{
		account:  cfg.Initializer.AdminAccount,
		password: cfg.Initializer.AdminPassword,
		roleName: cfg.Initializer.AdminRoleName,
		roleCode: cfg.Initializer.AdminRoleCode,
	}
}

var Definition = module.Definition{New: New}

type Module struct {
	db     *gorm.DB
	policy policy.Manager
	users  *user.UserRepository
	roles  *role.RoleRepository
	seed   seedConfig
}

func New(deps module.Deps) (module.Module, error) {
	return &Module{
		db:     deps.DB,
		policy: deps.Policy,
		users:  user.NewRepository(deps.DB),
		roles:  role.NewRepository(deps.DB),
		seed:   seedConfigFrom(deps.Config),
	}, nil
}

func (m *Module) Name() string { return "system.seed" }

func (m *Module) Init(ctx context.Context) error {
	cfg := m.seed
	account := cmp.Or(cfg.account, "admin")
	password := cmp.Or(cfg.password, "admin123")
	roleName := cmp.Or(cfg.roleName, "超级管理员")
	roleCode := cmp.Or(cfg.roleCode, "ADMIN")

	if err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		roles := m.roles.WithTx(tx)
		users := m.users.WithTx(tx)

		r, found, err := roles.FindByCode(ctx, roleCode)
		if err != nil {
			return err
		}
		if !found {
			r = &role.Role{Code: roleCode, Name: roleName, Enabled: true}
			if err := roles.Create(ctx, r); err != nil {
				return err
			}
		}

		u, found, err := users.FindByAccount(ctx, account)
		if err != nil {
			return err
		}
		if !found {
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("hash admin password: %w", err)
			}
			u = &user.User{Account: account, Password: string(hash), NickName: "超级管理员", Enabled: true}
			if err := users.Create(ctx, u); err != nil {
				return err
			}
		}
		return users.ReplaceRoles(ctx, u.ID, []int64{r.ID})
	}); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	if m.policy == nil {
		return errors.New("system seed: policy manager is nil")
	}
	if err := m.policy.SyncUserRoles(ctx, account, []string{roleCode}); err != nil {
		return fmt.Errorf("sync admin roles: %w", err)
	}
	permissions := [][]string{
		{user.PermUserList, "exec"},
		{user.PermUserCreate, "exec"},
		{role.PermRoleList, "exec"},
	}
	if err := m.policy.SyncRolePermissions(ctx, roleCode, permissions); err != nil {
		return fmt.Errorf("sync admin permissions: %w", err)
	}
	return nil
}
