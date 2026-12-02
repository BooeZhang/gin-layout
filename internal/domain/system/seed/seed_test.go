package seed

import (
	"context"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"gin-layout/internal/domain/system/role"
	"gin-layout/internal/domain/system/user"
)

type fakePolicy struct {
	roles       [][]string
	permissions [][]string
}

func (f *fakePolicy) Enforce(string, string, string) (bool, error) { return true, nil }
func (f *fakePolicy) SyncUserRoles(_ context.Context, _ string, codes []string) error {
	f.roles = append(f.roles, codes)
	return nil
}
func (f *fakePolicy) SyncRolePermissions(_ context.Context, _ string, perms [][]string) error {
	f.permissions = append(f.permissions, perms...)
	return nil
}

func TestInitIsIdempotent(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	models := append(role.Models(), user.Models()...)
	if err := db.AutoMigrate(models...); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	policy := &fakePolicy{}
	module := &Module{
		db:     db,
		users:  user.NewRepository(db),
		roles:  role.NewRepository(db),
		policy: policy,
		seed: seedConfig{
			account:  "admin",
			password: "admin123",
			roleName: "超级管理员",
			roleCode: "ADMIN",
		},
	}

	if err := module.Init(context.Background()); err != nil {
		t.Fatalf("first init: %v", err)
	}
	if err := module.Init(context.Background()); err != nil {
		t.Fatalf("second init: %v", err)
	}

	var users int64
	if err := db.Model(&user.User{}).Count(&users).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	if users != 1 {
		t.Fatalf("users = %d, want 1", users)
	}
	var roles int64
	if err := db.Model(&role.Role{}).Count(&roles).Error; err != nil {
		t.Fatalf("count roles: %v", err)
	}
	if roles != 1 {
		t.Fatalf("roles = %d, want 1", roles)
	}
	if len(policy.roles) != 2 || len(policy.permissions) != 6 {
		t.Fatalf("policy calls = roles:%d permissions:%d", len(policy.roles), len(policy.permissions))
	}
}
