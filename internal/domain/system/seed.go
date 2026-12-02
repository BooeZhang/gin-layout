package system

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"gin-layout/config"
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

func (m *Module) Init(ctx context.Context) error {
	cfg := m.seed
	account := cmp.Or(cfg.account, "admin")
	password := cmp.Or(cfg.password, "admin123")
	roleName := cmp.Or(cfg.roleName, "超级管理员")
	roleCode := cmp.Or(cfg.roleCode, "ADMIN")

	if err := m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		roles := m.roles.WithTx(tx)
		users := m.users.WithTx(tx)

		role, found, err := roles.FindByCode(ctx, roleCode)
		if err != nil {
			return err
		}
		if !found {
			role = &Role{Code: roleCode, Name: roleName, Enabled: true}
			if err := roles.Create(ctx, role); err != nil {
				return err
			}
		}

		user, found, err := users.FindByAccount(ctx, account)
		if err != nil {
			return err
		}
		if !found {
			hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				return fmt.Errorf("hash admin password: %w", err)
			}
			user = &User{Account: account, Password: string(hash), NickName: "超级管理员", Enabled: true}
			if err := users.Create(ctx, user); err != nil {
				return err
			}
		}
		return users.ReplaceRoles(ctx, user.ID, []int64{role.ID})
	}); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	if m.policy == nil {
		return errors.New("system: policy manager is nil")
	}
	if err := m.policy.SyncUserRoles(ctx, account, []string{roleCode}); err != nil {
		return fmt.Errorf("sync admin roles: %w", err)
	}
	permissions := [][]string{
		{PermUserList, "exec"},
		{PermUserCreate, "exec"},
		{PermRoleList, "exec"},
	}
	if err := m.policy.SyncRolePermissions(ctx, roleCode, permissions); err != nil {
		return fmt.Errorf("sync admin permissions: %w", err)
	}
	return nil
}
