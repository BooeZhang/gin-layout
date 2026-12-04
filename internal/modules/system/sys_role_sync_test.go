package system_test

import (
	"context"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"gin-layout/internal/modules/system"
	"gin-layout/internal/platform/casbin"
)

func TestUserRoleGroupingSync(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "system.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&system.SysUserRow{},
		&system.SysRoleRow{},
		&system.SysUserRoleRow{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	ctx := context.Background()
	role := &system.SysRoleRow{Code: "OP", Name: "Operator", Enabled: true}
	if err := db.Create(role).Error; err != nil {
		t.Fatalf("create role: %v", err)
	}
	user := &system.SysUserRow{Account: "alice", Enabled: true}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := db.Create(&system.SysUserRoleRow{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatalf("assign role: %v", err)
	}

	manager, err := casbin.New(db, "../../../etc/casbin_model.conf")
	if err != nil {
		t.Fatalf("new casbin manager: %v", err)
	}
	if err := manager.SyncRolePermissions(ctx, role.Code, [][]string{{"/api/v1/users", "GET"}}); err != nil {
		t.Fatalf("sync permissions: %v", err)
	}

	// 模拟升级：g 为空时由启动回填恢复权限。
	if err := system.BackfillUserRoles(ctx, db, manager); err != nil {
		t.Fatalf("backfill roles: %v", err)
	}
	assertAllowed(t, manager, "alice", true)

	service := system.NewRoleService(
		system.NewRoleRepository(db),
		system.NewUserRepository(db),
		system.NewMenuRepository(db),
		manager,
		"ADMIN",
	)

	enabled := false
	if _, err := service.Update(ctx, system.UpdateRoleReq{RoleID: role.ID, Enabled: &enabled}); err != nil {
		t.Fatalf("disable role: %v", err)
	}
	assertAllowed(t, manager, "alice", false)

	enabled = true
	if _, err := service.Update(ctx, system.UpdateRoleReq{RoleID: role.ID, Enabled: &enabled}); err != nil {
		t.Fatalf("enable role: %v", err)
	}
	assertAllowed(t, manager, "alice", true)

	if _, err := service.UserRemove(ctx, role.ID, system.AssignRoleUsersReq{UserIDs: []int64{user.ID}}); err != nil {
		t.Fatalf("remove user from role: %v", err)
	}
	assertAllowed(t, manager, "alice", false)
}

func assertAllowed(t *testing.T, manager *casbin.Manager, account string, want bool) {
	t.Helper()

	got, err := manager.Enforce(account, "/api/v1/users", "GET")
	if err != nil {
		t.Fatalf("enforce %s: %v", account, err)
	}
	if got != want {
		t.Errorf("enforce %s = %v, want %v", account, got, want)
	}
}
