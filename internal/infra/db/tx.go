package db

import (
	"context"

	"gorm.io/gorm"
)

// Tx 是业务用例内可见的事务句柄。
// 写操作显式接收 Tx，避免在事务外静默写入。
type Tx interface {
	Gorm() *gorm.DB
	// OnCommit 注册提交后回调；事务回滚时不会执行。
	OnCommit(func(context.Context))
}

type transaction struct {
	db        *gorm.DB
	callbacks []func(context.Context)
}

func (t *transaction) Gorm() *gorm.DB { return t.db }

func (t *transaction) OnCommit(fn func(context.Context)) {
	if fn != nil {
		t.callbacks = append(t.callbacks, fn)
	}
}

type txKey struct{}

// FromContext 取当前上下文中的事务；嵌套调用时复用外层事务。
func FromContext(ctx context.Context) (Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(*transaction)
	return tx, ok
}

// MustTx 返回当前事务；写操作必须在事务内执行，否则 panic。
// 这是脚手架对"事务边界在业务层"的运行时保护。
func MustTx(ctx context.Context) Tx {
	tx, ok := FromContext(ctx)
	if !ok {
		panic("db: write operation outside transaction")
	}
	return tx
}

// Runner 负责开启事务、传递事务上下文，并在提交后执行回调。
type Runner struct {
	db *gorm.DB
}

func NewRunner(db *gorm.DB) *Runner {
	return &Runner{db: db}
}

// Run 开启事务并执行 fn；嵌套调用复用已存在的事务，回调统一由最外层执行。
func (r *Runner) Run(ctx context.Context, fn func(context.Context, Tx) error) error {
	if tx, ok := FromContext(ctx); ok {
		return fn(ctx, tx)
	}

	var tx *transaction
	err := r.db.WithContext(ctx).Transaction(func(gormDB *gorm.DB) error {
		tx = &transaction{db: gormDB}
		return fn(context.WithValue(ctx, txKey{}, tx), tx)
	})
	if err != nil {
		return err
	}

	for _, cb := range tx.callbacks {
		cb(ctx)
	}
	return nil
}
