package db

import (
	"context"
	"errors"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type txTestModel struct {
	ID   int64 `gorm:"primaryKey"`
	Name string
}

func (txTestModel) TableName() string { return "tx_test_models" }

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	gdb, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := gdb.AutoMigrate(&txTestModel{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return gdb
}

func TestRunCommitsAndFiresOnCommit(t *testing.T) {
	gdb := newTestDB(t)
	runner := NewRunner(gdb)

	var called bool
	err := runner.Run(context.Background(), func(ctx context.Context, tx Tx) error {
		if err := tx.Gorm().Create(&txTestModel{Name: "a"}).Error; err != nil {
			return err
		}
		tx.OnCommit(func(context.Context) { called = true })
		return nil
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !called {
		t.Fatal("on-commit callback was not called")
	}

	var count int64
	if err := gdb.Model(&txTestModel{}).Count(&count).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
}

func TestRunRollsBackAndSkipsOnCommit(t *testing.T) {
	gdb := newTestDB(t)
	runner := NewRunner(gdb)

	var called bool
	wantErr := errors.New("boom")
	err := runner.Run(context.Background(), func(ctx context.Context, tx Tx) error {
		if err := tx.Gorm().Create(&txTestModel{Name: "a"}).Error; err != nil {
			return err
		}
		tx.OnCommit(func(context.Context) { called = true })
		return wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
	if called {
		t.Fatal("on-commit callback must not run after rollback")
	}

	var count int64
	if err := gdb.Model(&txTestModel{}).Count(&count).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("count = %d, want 0", count)
	}
}

func TestRunNestedReusesTransaction(t *testing.T) {
	gdb := newTestDB(t)
	runner := NewRunner(gdb)

	var callbacks []string
	err := runner.Run(context.Background(), func(ctx context.Context, _ Tx) error {
		if err := runner.Run(ctx, func(ctx context.Context, tx Tx) error {
			if err := tx.Gorm().Create(&txTestModel{Name: "nested"}).Error; err != nil {
				return err
			}
			tx.OnCommit(func(context.Context) { callbacks = append(callbacks, "inner") })
			return nil
		}); err != nil {
			return err
		}
		if tx, ok := FromContext(ctx); !ok || tx == nil {
			t.Fatal("nested transaction should be visible from context")
		}
		tx, _ := FromContext(ctx)
		tx.OnCommit(func(context.Context) { callbacks = append(callbacks, "outer") })
		return nil
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(callbacks) != 2 {
		t.Fatalf("callbacks = %v, want 2", callbacks)
	}

	var count int64
	if err := gdb.Model(&txTestModel{}).Count(&count).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
}
