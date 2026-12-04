package system

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"gin-layout/config"
	"gin-layout/internal/kernel/policy"
)

type seedConfig struct {
	account  string
	password string
	roleName string
	roleCode string
}

func seedConfigFrom(cfg *config.Config) seedConfig {
	seed := seedConfig{
		account:  "admin",
		password: "admin123",
		roleName: "超级管理员",
		roleCode: "ADMIN",
	}
	if cfg == nil {
		return seed
	}

	seed.account = cmp.Or(cfg.Initializer.AdminAccount, seed.account)
	seed.password = cmp.Or(cfg.Initializer.AdminPassword, seed.password)
	seed.roleName = cmp.Or(cfg.Initializer.AdminRoleName, seed.roleName)
	seed.roleCode = cmp.Or(cfg.Initializer.AdminRoleCode, seed.roleCode)
	return seed
}

// Init 在 HTTP 启动前幂等初始化管理员账号、角色、菜单和策略。
func (m *Module) Init(ctx context.Context) error {
	return seedSystem(ctx, m.db, m.policy, m.seed)
}

// seedSystem 幂等地初始化管理员账号、角色、菜单，并给管理员角色一条通配策略。
// 业务权限由管理后台维护，不在代码里写死。
func seedSystem(ctx context.Context, db *gorm.DB, policies policy.Manager, seed seedConfig) error {
	roleRepo := NewRoleRepository(db)
	userRepo := NewUserRepository(db)

	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		roles := roleRepo.WithTx(tx)
		users := userRepo.WithTx(tx)

		r, found, err := roles.FindByCode(ctx, seed.roleCode)
		if err != nil {
			return err
		}
		if !found {
			r = &SysRoleRow{Code: seed.roleCode, Name: seed.roleName, Enabled: true}
			if err := roles.Create(ctx, r); err != nil {
				return err
			}
		}

		u, found, err := users.FindByAccount(ctx, seed.account)
		if err != nil {
			return err
		}
		if !found {
			u = &SysUserRow{Account: seed.account, NickName: "超级管理员", Enabled: true}
			if err := u.SetPassword(seed.password); err != nil {
				return fmt.Errorf("hash admin password: %w", err)
			}
			if err := users.Create(ctx, u); err != nil {
				return err
			}
		}

		return users.ReplaceRoles(ctx, u.ID, []int64{r.ID})
	}); err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	if err := SeedMenus(ctx, db); err != nil {
		return fmt.Errorf("seed menus: %w", err)
	}

	if policies == nil {
		return errors.New("system seed: policy manager is nil")
	}

	if err := policies.SyncRolePermissions(ctx, seed.roleCode, [][]string{{"*", "*"}}); err != nil {
		return fmt.Errorf("sync admin permissions: %w", err)
	}

	if err := BackfillUserRoles(ctx, db, policies); err != nil {
		return fmt.Errorf("backfill user roles: %w", err)
	}
	return nil
}
