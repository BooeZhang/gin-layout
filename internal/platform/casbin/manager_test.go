package casbin

import (
	"context"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func newTestManager(t *testing.T) *Manager {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "casbin.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	manager, err := New(db, "../../../etc/casbin_model.conf")
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	return manager
}

func TestPathMethodPermissions(t *testing.T) {
	manager := newTestManager(t)
	ctx := context.Background()

	if err := manager.SyncRolePermissions(ctx, "OPERATOR", [][]string{
		{"/api/v1/roles/:id/permissions", "GET"},
		{"/api/v1/users", "GET"},
	}); err != nil {
		t.Fatalf("sync permissions: %v", err)
	}
	if err := manager.SyncUserRoles(ctx, "operator", []string{"OPERATOR"}); err != nil {
		t.Fatalf("sync user roles: %v", err)
	}

	rules, err := manager.RolePermissions(ctx, "OPERATOR")
	if err != nil {
		t.Fatalf("read permissions: %v", err)
	}
	if len(rules) != 2 {
		t.Fatalf("permissions = %v, want 2 rules", rules)
	}

	cases := []struct {
		subject, path, method string
		want                  bool
	}{
		{"operator", "/api/v1/users", "GET", true},
		{"operator", "/api/v1/users", "POST", false},
		{"operator", "/api/v1/roles/42/permissions", "GET", true},
		{"operator", "/api/v1/roles/42/permissions", "PUT", false},
		{"admin", "/api/v1/users", "DELETE", false},
	}
	for _, tc := range cases {
		got, err := manager.Enforce(tc.subject, tc.path, tc.method)
		if err != nil {
			t.Fatalf("enforce %s %s %s: %v", tc.subject, tc.path, tc.method, err)
		}
		if got != tc.want {
			t.Errorf("enforce %s %s %s = %v, want %v", tc.subject, tc.path, tc.method, got, tc.want)
		}
	}

	if err := manager.SyncRolePermissions(ctx, "ADMIN", [][]string{{"*", "*"}}); err != nil {
		t.Fatalf("sync admin wildcard: %v", err)
	}
	if err := manager.SyncUserRoles(ctx, "admin", []string{"ADMIN"}); err != nil {
		t.Fatalf("sync admin roles: %v", err)
	}
	ok, err := manager.Enforce("admin", "/api/v1/users", "DELETE")
	if err != nil {
		t.Fatalf("enforce admin wildcard: %v", err)
	}
	if !ok {
		t.Fatal("admin wildcard should allow any route")
	}
}

func TestUserRoleGrouping(t *testing.T) {
	manager := newTestManager(t)
	ctx := context.Background()

	if err := manager.SyncRolePermissions(ctx, "OPERATOR", [][]string{
		{"/api/v1/users", "GET"},
		{"/api/v1/roles/:id", "DELETE"},
	}); err != nil {
		t.Fatalf("sync permissions: %v", err)
	}
	if err := manager.SyncUserRoles(ctx, "alice", []string{"OPERATOR"}); err != nil {
		t.Fatalf("sync user roles: %v", err)
	}

	assertEnforce(t, manager, "alice", "/api/v1/users", "GET", true)
	assertEnforce(t, manager, "alice", "/api/v1/users", "POST", false)
	assertEnforce(t, manager, "alice", "/api/v1/roles/42", "DELETE", true)

	// 移除角色后，同一账号的下一次请求必须立即被拒绝。
	if err := manager.SyncUserRoles(ctx, "alice", nil); err != nil {
		t.Fatalf("clear user roles: %v", err)
	}
	assertEnforce(t, manager, "alice", "/api/v1/users", "GET", false)

	if err := manager.SyncUserRoles(ctx, "alice", []string{"OPERATOR"}); err != nil {
		t.Fatalf("restore user roles: %v", err)
	}
	if err := manager.DeleteUser(ctx, "alice"); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	assertEnforce(t, manager, "alice", "/api/v1/users", "GET", false)

	if err := manager.SyncUserRoles(ctx, "alice", []string{"OPERATOR"}); err != nil {
		t.Fatalf("restore user roles: %v", err)
	}
	if err := manager.DeleteRole(ctx, "OPERATOR"); err != nil {
		t.Fatalf("delete role: %v", err)
	}
	assertEnforce(t, manager, "alice", "/api/v1/users", "GET", false)

	// 管理员通过 g + 通配 p 获得所有权限，不依赖模型里的硬编码角色名。
	if err := manager.SyncRolePermissions(ctx, "ADMIN", [][]string{{"*", "*"}}); err != nil {
		t.Fatalf("sync admin wildcard: %v", err)
	}
	if err := manager.SyncUserRoles(ctx, "root", []string{"ADMIN"}); err != nil {
		t.Fatalf("sync admin roles: %v", err)
	}
	assertEnforce(t, manager, "root", "/api/v1/anything", "PATCH", true)

	// 账号与角色码同名时，删除账号不能清掉角色策略。
	if err := manager.SyncRolePermissions(ctx, "SHARED", [][]string{{"/api/v1/shared", "GET"}}); err != nil {
		t.Fatalf("sync shared permissions: %v", err)
	}
	if err := manager.SyncUserRoles(ctx, "root2", []string{"SHARED"}); err != nil {
		t.Fatalf("sync root2 roles: %v", err)
	}
	if err := manager.DeleteUser(ctx, "SHARED"); err != nil {
		t.Fatalf("delete same-named user: %v", err)
	}
	assertEnforce(t, manager, "root2", "/api/v1/shared", "GET", true)

	// 删除角色只清理该角色的成员，不影响同名账号的其他角色。
	if err := manager.SyncRolePermissions(ctx, "ROLE1", [][]string{{"/api/v1/one", "GET"}}); err != nil {
		t.Fatalf("sync role1 permissions: %v", err)
	}
	if err := manager.SyncUserRoles(ctx, "OP", []string{"ROLE1"}); err != nil {
		t.Fatalf("sync OP roles: %v", err)
	}
	if err := manager.DeleteRole(ctx, "OP"); err != nil {
		t.Fatalf("delete same-named role: %v", err)
	}
	assertEnforce(t, manager, "OP", "/api/v1/one", "GET", true)
}

func assertEnforce(t *testing.T, manager *Manager, subject, path, method string, want bool) {
	t.Helper()

	got, err := manager.Enforce(subject, path, method)
	if err != nil {
		t.Fatalf("enforce %s %s %s: %v", subject, path, method, err)
	}
	if got != want {
		t.Errorf("enforce %s %s %s = %v, want %v", subject, path, method, got, want)
	}
}
