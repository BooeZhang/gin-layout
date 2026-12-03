package bootstrap

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"gin-layout/config"
	"gin-layout/internal/kernel/policy"
	"gin-layout/internal/modules/system"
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

// 幂等地初始化管理员账号与角色，并给管理员角色一条通配策略。
// 业务权限由管理后台维护，不在代码里写死。
func seedSystem(ctx context.Context, db *gorm.DB, policies policy.Manager, cfg *config.Config) error {
	seed := seedConfigFrom(cfg)
	account := cmp.Or(seed.account, "admin")
	password := cmp.Or(seed.password, "admin123")
	roleName := cmp.Or(seed.roleName, "超级管理员")
	roleCode := cmp.Or(seed.roleCode, "ADMIN")

	roleRepo := system.NewRoleRepository(db)
	userRepo := system.NewUserRepository(db)

	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		roles := roleRepo.WithTx(tx)
		users := userRepo.WithTx(tx)

		r, found, err := roles.FindByCode(ctx, roleCode)
		if err != nil {
			return err
		}
		if !found {
			r = &system.Role{Code: roleCode, Name: roleName, Enabled: true}
			if err := roles.Create(ctx, r); err != nil {
				return err
			}
		}

		u, found, err := users.FindByAccount(ctx, account)
		if err != nil {
			return err
		}
		if !found {
			u = &system.SysUserRow{Account: account, NickName: "超级管理员", Enabled: true}
			if err := u.SetPassword(password); err != nil {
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

	if policies == nil {
		return errors.New("system seed: policy manager is nil")
	}

	if err := policies.SyncRolePermissions(ctx, roleCode, [][]string{{"*", "*"}}); err != nil {
		return fmt.Errorf("sync admin permissions: %w", err)
	}
	return nil
}
