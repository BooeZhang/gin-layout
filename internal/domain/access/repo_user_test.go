package access

import (
	"context"
	"errors"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	infradb "gin-layout/internal/infra/db"
)

func newAccessTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&SysUser{}, &SysUserRole{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func TestUserWriteOutsideTransactionPanics(t *testing.T) {
	db := newAccessTestDB(t)
	repo := NewUserRepository(db)

	defer func() {
		if recover() == nil {
			t.Fatal("expected panic when writing outside transaction")
		}
	}()
	_ = repo.Create(context.Background(), &SysUser{Account: "a", Enabled: true})
}

func TestCreateUserWithRolesCommitsAtomically(t *testing.T) {
	db := newAccessTestDB(t)
	runner := infradb.NewRunner(db)
	repo := NewUserRepository(db)

	err := runner.Run(context.Background(), func(ctx context.Context, _ infradb.Tx) error {
		user := &SysUser{Account: "alice", Enabled: true}
		if err := repo.Create(ctx, user); err != nil {
			return err
		}
		return repo.ReplaceUserRoles(ctx, user.ID, []int64{1, 2})
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	var users int64
	if err := db.Model(&SysUser{}).Count(&users).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	if users != 1 {
		t.Fatalf("users = %d, want 1", users)
	}

	var roles int64
	if err := db.Model(&SysUserRole{}).Count(&roles).Error; err != nil {
		t.Fatalf("count roles: %v", err)
	}
	if roles != 2 {
		t.Fatalf("roles = %d, want 2", roles)
	}
}

func TestCreateUserRollsBackRolesOnError(t *testing.T) {
	db := newAccessTestDB(t)
	runner := infradb.NewRunner(db)
	repo := NewUserRepository(db)

	wantErr := errors.New("boom")
	err := runner.Run(context.Background(), func(ctx context.Context, _ infradb.Tx) error {
		user := &SysUser{Account: "bob", Enabled: true}
		if err := repo.Create(ctx, user); err != nil {
			return err
		}
		if err := repo.ReplaceUserRoles(ctx, user.ID, []int64{1}); err != nil {
			return err
		}
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}

	var users int64
	if err := db.Model(&SysUser{}).Count(&users).Error; err != nil {
		t.Fatalf("count users: %v", err)
	}
	if users != 0 {
		t.Fatalf("users = %d, want 0 after rollback", users)
	}
}
