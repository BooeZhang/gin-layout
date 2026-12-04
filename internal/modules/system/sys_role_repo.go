package system

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"gin-layout/internal/kernel/page"
)

type RoleRepository struct{ db *gorm.DB }

func NewRoleRepository(db *gorm.DB) *RoleRepository { return &RoleRepository{db: db} }

func (r *RoleRepository) WithTx(tx *gorm.DB) *RoleRepository {
	return &RoleRepository{db: tx}
}

type roleListQuery struct {
	page.Request
	Name    *string
	Code    *string
	Enabled *bool
}

func (r *RoleRepository) List(ctx context.Context, q roleListQuery) ([]SysRoleRow, int64, error) {
	req := q.Request.Normalize()

	conds := make([]clause.Expression, 0, 3)
	if q.Name != nil && *q.Name != "" {
		conds = append(conds, clause.Expr{SQL: "name LIKE ?", Vars: []any{*q.Name + "%"}})
	}
	if q.Code != nil && *q.Code != "" {
		conds = append(conds, clause.Expr{SQL: "code LIKE ?", Vars: []any{*q.Code + "%"}})
	}
	if q.Enabled != nil {
		conds = append(conds, clause.Expr{SQL: "enabled = ?", Vars: []any{*q.Enabled}})
	}

	opts := make([]clause.Expression, 0, 1)
	if len(conds) > 0 {
		opts = append(opts, clause.Where{Exprs: conds})
	}
	query := gorm.G[SysRoleRow](r.db, opts...)

	total, err := query.Count(ctx, "*")
	if err != nil {
		return nil, 0, err
	}

	roles, err := query.Order("sort ASC, id ASC").
		Offset(req.Offset()).
		Limit(req.PageSize).
		Find(ctx)
	if err != nil {
		return nil, 0, err
	}
	return roles, total, nil
}

func (r *RoleRepository) FindByCode(ctx context.Context, code string) (*SysRoleRow, bool, error) {
	role, err := gorm.G[SysRoleRow](r.db).Where("code = ?", code).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &role, true, nil
}

func (r *RoleRepository) FindByID(ctx context.Context, id int64) (*SysRoleRow, bool, error) {
	role, err := gorm.G[SysRoleRow](r.db).Where("id = ?", id).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &role, true, nil
}

func (r *RoleRepository) FindByIDs(ctx context.Context, ids []int64) ([]SysRoleRow, error) {
	if len(ids) == 0 {
		return []SysRoleRow{}, nil
	}
	return gorm.G[SysRoleRow](r.db).Where("id IN ?", ids).Order("sort ASC, id ASC").Find(ctx)
}

func (r *RoleRepository) ListAll(ctx context.Context) ([]SysRoleRow, error) {
	return gorm.G[SysRoleRow](r.db).Where("enabled = ?", true).Order("sort ASC, id ASC").Find(ctx)
}

// GetRoleCodesByUserID 用户已启用角色的编码
func (r *RoleRepository) GetRoleCodesByUserID(ctx context.Context, userID int64) ([]string, error) {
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

// EnabledRoleIDsByUserID 用户已启用角色的 ID
func (r *RoleRepository) EnabledRoleIDsByUserID(ctx context.Context, userID int64) ([]int64, error) {
	ids := make([]int64, 0)
	err := r.db.WithContext(ctx).
		Table("sys_roles").
		Joins("JOIN sys_user_roles ON sys_user_roles.role_id = sys_roles.id").
		Where("sys_user_roles.user_id = ? AND sys_roles.enabled = ?", userID, true).
		Order("sys_roles.id ASC").
		Pluck("sys_roles.id", &ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *RoleRepository) Create(ctx context.Context, role *SysRoleRow) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *RoleRepository) Update(ctx context.Context, role *SysRoleRow) error {
	return r.db.WithContext(ctx).Save(role).Error
}

// DeleteWithRelations 删除角色、角色菜单与用户关联。
func (r *RoleRepository) DeleteWithRelations(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", id).Delete(&SysRoleMenuRow{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", id).Delete(&SysUserRoleRow{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&SysRoleRow{}).Error
	})
}

func (r *RoleRepository) MenuIDsByRoleID(ctx context.Context, roleID int64) ([]int64, error) {
	ids := make([]int64, 0)
	err := r.db.WithContext(ctx).Model(&SysRoleMenuRow{}).Where("role_id = ?", roleID).Pluck("menu_id", &ids).Error
	return ids, err
}

// UserIDsByRoleID 角色下的用户 ID，用于启用状态变化后重算 g。
func (r *RoleRepository) UserIDsByRoleID(ctx context.Context, roleID int64) ([]int64, error) {
	ids := make([]int64, 0)
	err := r.db.WithContext(ctx).Model(&SysUserRoleRow{}).Where("role_id = ?", roleID).Pluck("user_id", &ids).Error
	return ids, err
}

func (r *RoleRepository) ReplaceRoleMenus(ctx context.Context, roleID int64, menuIDs []int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("role_id = ?", roleID).Delete(&SysRoleMenuRow{}).Error; err != nil {
			return err
		}
		if len(menuIDs) == 0 {
			return nil
		}

		rows := make([]SysRoleMenuRow, 0, len(menuIDs))
		for _, menuID := range menuIDs {
			rows = append(rows, SysRoleMenuRow{RoleID: roleID, MenuID: menuID})
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
	})
}

func (r *RoleRepository) AddUsers(ctx context.Context, roleID int64, userIDs []int64) error {
	if len(userIDs) == 0 {
		return nil
	}
	rows := make([]SysUserRoleRow, 0, len(userIDs))
	for _, userID := range userIDs {
		rows = append(rows, SysUserRoleRow{UserID: userID, RoleID: roleID})
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
}

func (r *RoleRepository) RemoveUsers(ctx context.Context, roleID int64, userIDs []int64) error {
	if len(userIDs) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Where("role_id = ? AND user_id IN ?", roleID, userIDs).
		Delete(&SysUserRoleRow{}).Error
}
