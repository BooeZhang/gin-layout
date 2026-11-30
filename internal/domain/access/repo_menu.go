package access

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	infradb "gin-layout/internal/infra/db"
)

type MenuRepository struct {
	db *gorm.DB
}

func NewMenuRepository(db *gorm.DB) *MenuRepository {
	return &MenuRepository{db: db}
}

func (r *MenuRepository) conn(ctx context.Context) *gorm.DB {
	if tx, ok := infradb.FromContext(ctx); ok {
		return tx.Gorm()
	}
	return r.db.WithContext(ctx)
}

func (r *MenuRepository) write(ctx context.Context) *gorm.DB {
	return infradb.MustTx(ctx).Gorm()
}

func (r *MenuRepository) Create(ctx context.Context, m *Menu) error {
	return gorm.G[Menu](r.write(ctx)).Create(ctx, m)
}

func (r *MenuRepository) Update(ctx context.Context, m *Menu) error {
	return r.write(ctx).Save(m).Error
}

func (r *MenuRepository) Delete(ctx context.Context, id int64) error {
	_, err := gorm.G[Menu](r.write(ctx)).Where("id = ?", id).Delete(ctx)
	return err
}

func (r *MenuRepository) FindByID(ctx context.Context, id int64) (*Menu, bool, error) {
	m, err := gorm.G[Menu](r.conn(ctx)).Where("id = ?", id).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &m, true, nil
}

func (r *MenuRepository) FindByIDs(ctx context.Context, ids []int64) ([]Menu, error) {
	if len(ids) == 0 {
		return []Menu{}, nil
	}
	return gorm.G[Menu](r.conn(ctx)).Where("id IN ?", ids).Find(ctx)
}

func (r *MenuRepository) ListAll(ctx context.Context) ([]Menu, error) {
	return gorm.G[Menu](r.conn(ctx)).Order("sort asc, id asc").Find(ctx)
}

func (r *MenuRepository) FindByCode(ctx context.Context, code string) (*Menu, bool, error) {
	m, err := gorm.G[Menu](r.conn(ctx)).Where("code = ?", code).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &m, true, nil
}

func (r *MenuRepository) FindMenusByRoleIDs(ctx context.Context, roleIDs []int64, enabled *bool) ([]Menu, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}

	db := r.conn(ctx).Table("menus").
		Joins("JOIN role_menus ON role_menus.menu_id = menus.id").
		Where("role_menus.role_id IN ?", roleIDs)

	if enabled != nil {
		db = db.Where("menus.enabled = ?", *enabled)
	}

	var models []Menu
	if err := db.Select("DISTINCT menus.*").Order("menus.sort ASC, menus.id ASC").Scan(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

// CreateAll 在调用方事务内批量 upsert 菜单。
func (r *MenuRepository) CreateAll(ctx context.Context, menus []Menu) error {
	if len(menus) == 0 {
		return nil
	}
	return r.write(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "perm_code"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"parent_id", "name", "type", "path", "redirect", "component",
			"icon", "active_menu", "link", "query", "remark", "sort", "level",
			"hidden", "cache", "affix", "breadcrumb", "always_show", "external",
			"iframe", "enabled", "method", "api_path", "perm_code",
		}),
	}).Create(&menus).Error
}
