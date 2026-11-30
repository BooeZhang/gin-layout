package migration_test

import (
	"path/filepath"
	"testing"

	"gin-layout/config"
	"gin-layout/internal/bootstrap"
	infradb "gin-layout/internal/infra/db"
	"gin-layout/internal/infra/migration"
)

func TestRunAppliesVersionedSteps(t *testing.T) {
	db, err := infradb.NewDatabase(&config.DatabaseConfig{
		Driver: "sqlite",
		DSN:    filepath.Join(t.TempDir(), "migration.db"),
	})
	if err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	steps := bootstrap.Migrations()
	if err := migration.Run(db, steps...); err != nil {
		t.Fatalf("run migration: %v", err)
	}

	for _, table := range []string{
		"sys_user",
		"sys_user_roles",
		"roles",
		"role_menus",
		"menus",
		"schema_migrations",
	} {
		if !db.DB.Migrator().HasTable(table) {
			t.Errorf("table %q was not created", table)
		}
	}

	// 第二次执行必须幂等，不重复记录版本。
	if err := migration.Run(db, steps...); err != nil {
		t.Fatalf("rerun migration: %v", err)
	}
	var count int64
	if err := db.DB.Model(&migration.Applied{}).Count(&count).Error; err != nil {
		t.Fatalf("count applied: %v", err)
	}
	if count != int64(len(steps)) {
		t.Fatalf("applied = %d, want %d", count, len(steps))
	}
}
