package example

import (
	"context"

	"gorm.io/gorm"

	infradb "gin-layout/internal/infra/db"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context) ([]Item, error) {
	return gorm.G[Item](r.db.WithContext(ctx)).Order("id ASC").Find(ctx)
}

// Create 的写操作显式接收事务句柄。
func (r *Repository) Create(ctx context.Context, tx infradb.Tx, item *Item) error {
	return gorm.G[Item](tx.Gorm()).Create(ctx, item)
}
