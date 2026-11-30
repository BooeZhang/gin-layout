package access

import (
	"context"
	"errors"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	infradb "gin-layout/internal/infra/db"
	"gin-layout/internal/shared/page"
)

type RoleRepository struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

func (r *RoleRepository) conn(ctx context.Context) *gorm.DB {
	if tx, ok := infradb.FromContext(ctx); ok {
		return tx.Gorm()
	}
	return r.db.WithContext(ctx)
}

func (r *RoleRepository) write(ctx context.Context) *gorm.DB {
	return infradb.MustTx(ctx).Gorm()
}

type roleListQuery struct {
	page.Request
	Name    *string
	Code    *string
	Enabled *bool
}

func (r *RoleRepository) Create(ctx context.Context, role *Role) error {
	return gorm.G[Role](r.write(ctx)).Create(ctx, role)
}

func (r *RoleRepository) Update(ctx context.Context, role *Role) error {
	return r.write(ctx).Save(role).Error
}

func (r *RoleRepository) Delete(ctx context.Context, id int64) error {
	_, err := gorm.G[Role](r.write(ctx)).Where("id = ?", id).Delete(ctx)
	return err
}

func (r *RoleRepository) FindByID(ctx context.Context, id int64) (*Role, bool, error) {
	m, err := gorm.G[Role](r.conn(ctx)).Where("id = ?", id).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &m, true, nil
}

func (r *RoleRepository) FindByIDs(ctx context.Context, ids []int64) ([]Role, error) {
	if len(ids) == 0 {
		return []Role{}, nil
	}
	return gorm.G[Role](r.conn(ctx)).Where("id IN ?", ids).Find(ctx)
}

func (r *RoleRepository) List(ctx context.Context, q roleListQuery) ([]Role, int64, error) {
	var total int64
	query := q.Normalize()

	filter := r.conn(ctx).Model(&Role{})
	if q.Name != nil {
		filter = filter.Where("name LIKE ?", *q.Name+"%")
	}
	if q.Code != nil {
		filter = filter.Where("code LIKE ?", *q.Code+"%")
	}
	if q.Enabled != nil {
		filter = filter.Where("enabled = ?", *q.Enabled)
	}

	if err := filter.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []Role
	if err := filter.Offset(query.Offset()).Limit(query.PageSize).Find(&models).Error; err != nil {
		return nil, 0, err
	}
	return models, total, nil
}

// DeleteWithRoleID 在调用方事务内删除角色及其关联。
func (r *RoleRepository) DeleteWithRoleID(ctx context.Context, roleID int64) error {
	db := r.write(ctx)
	if err := db.Where("role_id = ?", roleID).Delete(&RoleMenu{}).Error; err != nil {
		return err
	}
	if err := db.Where("role_id = ?", roleID).Delete(&SysUserRole{}).Error; err != nil {
		return err
	}
	return db.Where("id = ?", roleID).Delete(&Role{}).Error
}

func (r *RoleRepository) FindByCode(ctx context.Context, code string) (*Role, bool, error) {
	m, err := gorm.G[Role](r.conn(ctx)).Where("code = ?", code).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &m, true, nil
}

func (r *RoleRepository) FindCodesByIDs(ctx context.Context, roleIDs []int64) ([]string, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	var codes []string
	if err := r.conn(ctx).Model(&Role{}).Where("id IN ?", roleIDs).Pluck("code", &codes).Error; err != nil {
		return nil, err
	}
	return codes, nil
}

func (r *RoleRepository) FindByUserIDs(ctx context.Context, userIDs []int64, enabled *bool) ([]Role, error) {
	if len(userIDs) == 0 {
		return []Role{}, nil
	}

	db := r.conn(ctx).Model(&Role{}).
		Joins("JOIN sys_user_roles ON sys_user_roles.role_id = roles.id").
		Where("sys_user_roles.user_id IN ?", userIDs)
	if enabled != nil {
		db = db.Where("roles.enabled = ?", *enabled)
	}

	var models []Role
	if err := db.Order("roles.sort ASC, roles.id ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	return models, nil
}

type userRoleCode struct {
	UserID int64
	Code   string
}

func (r *RoleRepository) FindRoleCodesByUserIDs(ctx context.Context, userIDs []int64) (map[int64][]string, error) {
	out := make(map[int64][]string, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}

	var rows []userRoleCode
	if err := r.conn(ctx).Table("sys_user_roles").
		Select("sys_user_roles.user_id, roles.code").
		Joins("JOIN roles ON roles.id = sys_user_roles.role_id").
		Where("sys_user_roles.user_id IN ?", userIDs).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.Code)
	}
	return out, nil
}

func (r *RoleRepository) FindByIDWithPerm(ctx context.Context, roleID int64) (*Role, bool, error) {
	m, found, err := r.FindByID(ctx, roleID)
	if err != nil || !found {
		return m, found, err
	}

	var menuIDs []int64
	if err := r.conn(ctx).Model(&RoleMenu{}).Where("role_id = ?", roleID).Pluck("menu_id", &menuIDs).Error; err != nil {
		return nil, false, err
	}
	m.MenuIDs = menuIDs
	return m, true, nil
}

func (r *RoleRepository) ListAll(ctx context.Context) ([]Role, error) {
	return gorm.G[Role](r.conn(ctx)).Where("enabled = ?", true).Order("sort ASC, id ASC").Find(ctx)
}

func (r *RoleRepository) RoleAddUser(ctx context.Context, data []SysUserRole) error {
	if len(data) == 0 {
		return nil
	}
	return r.write(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&data).Error
}

func (r *RoleRepository) RoleRemoveUser(ctx context.Context, roleID int64, userIDs []int64) error {
	if len(userIDs) == 0 {
		return nil
	}
	return r.write(ctx).Where("role_id = ? AND user_id IN ?", roleID, userIDs).Delete(&SysUserRole{}).Error
}

// ReplaceRoleMenus 在调用方事务内替换角色菜单；空切片表示清空。
func (r *RoleRepository) ReplaceRoleMenus(ctx context.Context, roleID int64, menuIDs []int64) error {
	db := r.write(ctx)
	if err := db.Where("role_id = ?", roleID).Delete(&RoleMenu{}).Error; err != nil {
		return err
	}
	if len(menuIDs) == 0 {
		return nil
	}

	items := lo.Map(menuIDs, func(item int64, _ int) RoleMenu {
		return RoleMenu{RoleID: roleID, MenuID: item}
	})
	return db.Clauses(clause.OnConflict{DoNothing: true}).Create(&items).Error
}
