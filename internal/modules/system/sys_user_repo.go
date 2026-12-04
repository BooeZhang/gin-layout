package system

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"gin-layout/internal/kernel/page"
)

type UserRepository struct{ db *gorm.DB }

func NewUserRepository(db *gorm.DB) *UserRepository { return &UserRepository{db: db} }

// WithTx 返回绑定事务的 Repository；事务块内只使用它。
func (r *UserRepository) WithTx(tx *gorm.DB) *UserRepository {
	return &UserRepository{db: tx}
}

func (r *UserRepository) FindByAccount(ctx context.Context, account string) (*SysUserRow, bool, error) {
	u, err := gorm.G[SysUserRow](r.db).Where("account = ?", account).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}

	if err != nil {
		return nil, false, err
	}

	return &u, true, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id int64) (*SysUserRow, bool, error) {
	u, err := gorm.G[SysUserRow](r.db).Where("id = ?", id).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &u, true, nil
}

type userListQuery struct {
	page.Request
	Account  *string
	NickName *string
	Email    *string
	Phone    *string
	Enabled  *bool
}

func (r *UserRepository) List(ctx context.Context, q userListQuery) ([]SysUserRow, int64, error) {
	req := q.Request.Normalize()

	conds := make([]clause.Expression, 0, 5)
	if q.Account != nil && *q.Account != "" {
		conds = append(conds, clause.Expr{SQL: "account LIKE ?", Vars: []any{*q.Account + "%"}})
	}

	if q.NickName != nil && *q.NickName != "" {
		conds = append(conds, clause.Expr{SQL: "nick_name LIKE ?", Vars: []any{*q.NickName + "%"}})
	}

	if q.Email != nil && *q.Email != "" {
		conds = append(conds, clause.Expr{SQL: "email LIKE ?", Vars: []any{*q.Email + "%"}})
	}

	if q.Phone != nil && *q.Phone != "" {
		conds = append(conds, clause.Expr{SQL: "phone LIKE ?", Vars: []any{*q.Phone + "%"}})
	}

	if q.Enabled != nil {
		conds = append(conds, clause.Expr{SQL: "enabled = ?", Vars: []any{*q.Enabled}})
	}

	opts := make([]clause.Expression, 0, 1)
	if len(conds) > 0 {
		opts = append(opts, clause.Where{Exprs: conds})
	}

	query := gorm.G[SysUserRow](r.db, opts...)

	total, err := query.Count(ctx, "*")
	if err != nil {
		return nil, 0, err
	}

	users, err := query.Order("id ASC").
		Offset(req.Offset()).
		Limit(req.PageSize).
		Find(ctx)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *UserRepository) Create(ctx context.Context, u *SysUserRow) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *UserRepository) Update(ctx context.Context, u *SysUserRow) error {
	return r.db.WithContext(ctx).Save(u).Error
}

// DeleteWithRelations 删除用户及其角色关联。
func (r *UserRepository) DeleteWithRelations(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", id).Delete(&SysUserRoleRow{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&SysUserRow{}).Error
	})
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, id int64, at time.Time) error {
	return r.db.WithContext(ctx).Model(&SysUserRow{}).Where("id = ?", id).Update("last_login_at", at).Error
}

func (r *UserRepository) ReplaceRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&SysUserRoleRow{}).Error; err != nil {
		return err
	}

	if len(roleIDs) == 0 {
		return nil
	}

	rows := make([]SysUserRoleRow, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		rows = append(rows, SysUserRoleRow{UserID: userID, RoleID: roleID})
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&rows).Error
}

// RoleIDsByUserIDs 批量读取用户角色
func (r *UserRepository) RoleIDsByUserIDs(ctx context.Context, userIDs []int64) (map[int64][]int64, error) {
	out := make(map[int64][]int64, len(userIDs))
	if len(userIDs) == 0 {
		return out, nil
	}

	rows, err := gorm.G[SysUserRoleRow](r.db).Where("user_id IN ?", userIDs).Find(ctx)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.RoleID)
	}

	return out, nil
}
