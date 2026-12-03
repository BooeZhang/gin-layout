package system

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type RoleRepository struct{ db *gorm.DB }

func NewRoleRepository(db *gorm.DB) *RoleRepository { return &RoleRepository{db: db} }

func (r *RoleRepository) WithTx(tx *gorm.DB) *RoleRepository {
	return &RoleRepository{db: tx}
}

func (r *RoleRepository) FindByCode(ctx context.Context, code string) (*Role, bool, error) {
	role, err := gorm.G[Role](r.db).Where("code = ?", code).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &role, true, nil
}

func (r *RoleRepository) FindByID(ctx context.Context, id int64) (*Role, bool, error) {
	role, err := gorm.G[Role](r.db).Where("id = ?", id).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &role, true, nil
}

func (r *RoleRepository) FindByIDs(ctx context.Context, ids []int64) ([]Role, error) {
	if len(ids) == 0 {
		return []Role{}, nil
	}
	return gorm.G[Role](r.db).Where("id IN ?", ids).Find(ctx)
}

func (r *RoleRepository) ListAll(ctx context.Context) ([]Role, error) {
	return gorm.G[Role](r.db).Where("enabled = ?", true).Order("id ASC").Find(ctx)
}

// CodesByUserID 用户已启用角色的编码
func (r *RoleRepository) CodesByUserID(ctx context.Context, userID int64) ([]string, error) {
	codes := make([]string, 0)
	err := r.db.WithContext(ctx).
		Table("sys_roles").
		Joins("JOIN sys_user_roles ON sys_user_roles.role_id = sys_roles.id").
		Where("sys_user_roles.user_id = ? AND sys_roles.enabled = ?", userID, true).
		Order("sys_roles.id ASC").
		Pluck("sys_roles.code", &codes).Error
	if err != nil {
		return nil, err
	}

	return codes, nil
}

func (r *RoleRepository) Create(ctx context.Context, role *Role) error {
	return r.db.WithContext(ctx).Create(role).Error
}
