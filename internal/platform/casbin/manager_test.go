package casbin

import (
	"context"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestPathMethodPermissions(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "casbin.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}

	manager, err := New(db, "../../../etc/casbin_model.conf")
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	ctx := context.Background()
	if err := manager.SyncRolePermissions(ctx, "OPERATOR", [][]string{
		{"/api/v1/roles/:id/permissions", "GET"},
		{"/api/v1/users", "GET"},
	}); err != nil {
		t.Fatalf("sync permissions: %v", err)
	}

	rules, err := manager.RolePermissions(ctx, "OPERATOR")
	if err != nil {
		t.Fatalf("read permissions: %v", err)
	}
	if len(rules) != 2 {
		t.Fatalf("permissions = %v, want 2 rules", rules)
	}

	cases := []struct {
		role, path, method string
		want               bool
	}{
		{"OPERATOR", "/api/v1/users", "GET", true},
		{"OPERATOR", "/api/v1/users", "POST", false},
		{"OPERATOR", "/api/v1/roles/42/permissions", "GET", true},
		{"OPERATOR", "/api/v1/roles/42/permissions", "PUT", false},
		{"ADMIN", "/api/v1/users", "DELETE", false},
	}
	for _, tc := range cases {
		got, err := manager.Enforce(tc.role, tc.path, tc.method)
		if err != nil {
			t.Fatalf("enforce %s %s %s: %v", tc.role, tc.path, tc.method, err)
		}
		if got != tc.want {
			t.Errorf("enforce %s %s %s = %v, want %v", tc.role, tc.path, tc.method, got, tc.want)
		}
	}

	if err := manager.SyncRolePermissions(ctx, "ADMIN", [][]string{{"*", "*"}}); err != nil {
		t.Fatalf("sync admin wildcard: %v", err)
	}
	ok, err := manager.Enforce("ADMIN", "/api/v1/users", "DELETE")
	if err != nil {
		t.Fatalf("enforce admin wildcard: %v", err)
	}
	if !ok {
		t.Fatal("admin wildcard should allow any route")
	}
}
