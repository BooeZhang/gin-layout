package access

import (
	"context"
	"errors"
	"time"

	"github.com/samber/lo"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	infradb "gin-layout/internal/infra/db"
	"gin-layout/internal/shared/page"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// conn 在事务内复用事务连接，事务外使用根连接。
func (r *UserRepository) conn(ctx context.Context) *gorm.DB {
	if tx, ok := infradb.FromContext(ctx); ok {
		return tx.Gorm()
	}
	return r.db.WithContext(ctx)
}

// write 返回写连接；未开启事务时 panic，避免事务外静默写入。
func (r *UserRepository) write(ctx context.Context) *gorm.DB {
	return infradb.MustTx(ctx).Gorm()
}

type userListQuery struct {
	page.Request
	Account  *string
	NickName *string
	Email    *string
	Phone    *string
	Enabled  *bool
}

func (r *UserRepository) Create(ctx context.Context, entity *SysUser) error {
	return gorm.G[SysUser](r.write(ctx)).Create(ctx, entity)
}

func (r *UserRepository) Update(ctx context.Context, entity *SysUser) error {
	return r.write(ctx).Save(entity).Error
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	_, err := gorm.G[SysUser](r.write(ctx)).Where("id = ?", id).Delete(ctx)
	return err
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*SysUser, bool, error) {
	m, err := gorm.G[SysUser](r.conn(ctx)).Where("id = ?", id).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &m, true, nil
}

func (r *UserRepository) FindByIDs(ctx context.Context, ids []int64) ([]SysUser, error) {
	if len(ids) == 0 {
		return []SysUser{}, nil
	}
	return gorm.G[SysUser](r.conn(ctx)).Where("id IN ?", ids).Find(ctx)
}

func (r *UserRepository) loadRoleIDs(ctx context.Context, userID int64) ([]int64, error) {
	var ids []int64
	if err := r.conn(ctx).Model(&SysUserRole{}).Where("user_id = ?", userID).Pluck("role_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *UserRepository) List(ctx context.Context, q userListQuery) ([]SysUser, int64, error) {
	var total int64
	query := q.Normalize()

	filter := r.conn(ctx).Model(&SysUser{})
	if q.Account != nil {
		filter = filter.Where("account LIKE ?", *q.Account+"%")
	}
	if q.NickName != nil {
		filter = filter.Where("nick_name LIKE ?", *q.NickName+"%")
	}
	if q.Email != nil {
		filter = filter.Where("email LIKE ?", *q.Email+"%")
	}
	if q.Phone != nil {
		filter = filter.Where("phone LIKE ?", *q.Phone+"%")
	}
	if q.Enabled != nil {
		filter = filter.Where("enabled = ?", *q.Enabled)
	}

	if err := filter.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []SysUser
	err := filter.Offset(query.Offset()).Limit(query.PageSize).Find(&models).Error
	if err != nil {
		return nil, 0, err
	}

	return models, total, nil
}

func (r *UserRepository) FindByAccount(ctx context.Context, account string) (*SysUser, bool, error) {
	m, err := gorm.G[SysUser](r.conn(ctx)).Where("account = ?", account).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &m, true, nil
}

func (r *UserRepository) FindByIDWithRoles(ctx context.Context, id int64) (*SysUser, bool, error) {
	m, found, err := r.FindByID(ctx, id)
	if err != nil || !found {
		return m, found, err
	}
	roleIDs, err := r.loadRoleIDs(ctx, id)
	if err != nil {
		return nil, false, err
	}
	m.RoleIDs = roleIDs
	return m, true, nil
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, userID int64, lastLoginAt time.Time) error {
	_, err := gorm.G[SysUser](r.write(ctx)).Where("id = ?", userID).Update(ctx, "last_login_at", lastLoginAt)
	return err
}

// ReplaceUserRoles 在同一事务内替换用户角色；空切片表示清空。
func (r *UserRepository) ReplaceUserRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	db := r.write(ctx)
	if _, err := gorm.G[SysUserRole](db).Where("user_id = ?", userID).Delete(ctx); err != nil {
		return err
	}
	if len(roleIDs) == 0 {
		return nil
	}

	items := lo.Map(roleIDs, func(roleID int64, _ int) SysUserRole {
		return SysUserRole{UserID: userID, RoleID: roleID}
	})
	return db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&items).Error
}
