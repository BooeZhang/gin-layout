package system

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"gin-layout/internal/kernel/policy"
)

// BackfillUserRoles 用 sys_user_roles 回填 Casbin 的 g 策略。
// 启动时执行一次，兼容新增 g 之前创建的账号；同步是幂等的。
func BackfillUserRoles(ctx context.Context, db *gorm.DB, policies policy.Manager) error {
	if policies == nil {
		return nil
	}

	var users []SysUserRow
	if err := db.WithContext(ctx).Find(&users).Error; err != nil {
		return fmt.Errorf("load users: %w", err)
	}

	roles := NewRoleRepository(db)
	for i := range users {
		var codes []string
		if users[i].Enabled {
			var err error
			codes, err = roles.GetRoleCodesByUserID(ctx, users[i].ID)
			if err != nil {
				return fmt.Errorf("load roles for %s: %w", users[i].Account, err)
			}
		}

		if err := policies.SyncUserRoles(ctx, users[i].Account, codes); err != nil {
			return fmt.Errorf("sync roles for %s: %w", users[i].Account, err)
		}
	}

	return nil
}
