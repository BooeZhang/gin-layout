package system

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

type MenuRepository struct{ db *gorm.DB }

func NewMenuRepository(db *gorm.DB) *MenuRepository { return &MenuRepository{db: db} }

func (r *MenuRepository) ListAll(ctx context.Context) ([]SysMenuRow, error) {
	return gorm.G[SysMenuRow](r.db).Order("sort ASC, id ASC").Find(ctx)
}

func (r *MenuRepository) FindByID(ctx context.Context, id int64) (*SysMenuRow, bool, error) {
	row, err := gorm.G[SysMenuRow](r.db).Where("id = ?", id).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &row, true, nil
}

func (r *MenuRepository) FindByIDs(ctx context.Context, ids []int64) ([]SysMenuRow, error) {
	if len(ids) == 0 {
		return []SysMenuRow{}, nil
	}
	return gorm.G[SysMenuRow](r.db).Where("id IN ?", ids).Order("sort ASC, id ASC").Find(ctx)
}

func (r *MenuRepository) FindByCode(ctx context.Context, code string) (*SysMenuRow, bool, error) {
	row, err := gorm.G[SysMenuRow](r.db).Where("code = ?", code).First(ctx)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return &row, true, nil
}

func (r *MenuRepository) Create(ctx context.Context, row *SysMenuRow) error {
	return r.db.WithContext(ctx).Create(row).Error
}

func (r *MenuRepository) Update(ctx context.Context, row *SysMenuRow) error {
	return r.db.WithContext(ctx).Save(row).Error
}

// DeleteWithRelations 删除菜单及其角色关联，返回受影响角色以便刷新策略。
func (r *MenuRepository) DeleteWithRelations(ctx context.Context, id int64) ([]int64, error) {
	roleIDs := make([]int64, 0)
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&SysRoleMenuRow{}).Where("menu_id = ?", id).Pluck("role_id", &roleIDs).Error; err != nil {
			return err
		}
		if err := tx.Where("menu_id = ?", id).Delete(&SysRoleMenuRow{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&SysMenuRow{}).Error
	})
	return roleIDs, err
}

// RoleIDsByMenuID 返回直接关联该菜单的角色。
func (r *MenuRepository) RoleIDsByMenuID(ctx context.Context, menuID int64) ([]int64, error) {
	roleIDs := make([]int64, 0)
	err := r.db.WithContext(ctx).Model(&SysRoleMenuRow{}).Where("menu_id = ?", menuID).Pluck("role_id", &roleIDs).Error
	return roleIDs, err
}

// MenuIDsByRoleIDs 返回角色已分配的菜单 ID。
func (r *MenuRepository) MenuIDsByRoleIDs(ctx context.Context, roleIDs []int64) ([]int64, error) {
	if len(roleIDs) == 0 {
		return []int64{}, nil
	}
	ids := make([]int64, 0)
	err := r.db.WithContext(ctx).Model(&SysRoleMenuRow{}).Where("role_id IN ?", roleIDs).Distinct().Pluck("menu_id", &ids).Error
	return ids, err
}

// ListEnabledByRoleIDs 返回角色可访问且启用的菜单。
func (r *MenuRepository) ListEnabledByRoleIDs(ctx context.Context, roleIDs []int64) ([]SysMenuRow, error) {
	if len(roleIDs) == 0 {
		return []SysMenuRow{}, nil
	}

	rows := make([]SysMenuRow, 0)
	err := r.db.WithContext(ctx).
		Model(&SysMenuRow{}).
		Joins("JOIN role_menus ON role_menus.menu_id = menus.id").
		Where("role_menus.role_id IN ? AND menus.enabled = ?", roleIDs, true).
		Distinct("menus.*").
		Order("menus.sort ASC, menus.id ASC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// CompleteAncestorIDs 补齐被选中菜单的所有父级，保证导航树完整。
func (r *MenuRepository) CompleteAncestorIDs(ctx context.Context, menuIDs []int64) ([]int64, error) {
	if len(menuIDs) == 0 {
		return []int64{}, nil
	}

	rows, err := r.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	parentByID := make(map[int64]*int64, len(rows))
	for _, row := range rows {
		parentByID[row.ID] = row.ParentID
	}

	seen := make(map[int64]struct{}, len(menuIDs))
	completed := make([]int64, 0, len(menuIDs))
	for _, menuID := range menuIDs {
		for id := menuID; ; {
			if _, ok := seen[id]; ok {
				break
			}
			seen[id] = struct{}{}
			completed = append(completed, id)

			parentID, ok := parentByID[id]
			if !ok || parentID == nil {
				break
			}
			id = *parentID
		}
	}
	return completed, nil
}

// PermissionRules 把菜单上的接口映射转换为 casbin 的 path/method 规则。
func (r *MenuRepository) PermissionRules(ctx context.Context, menuIDs []int64) ([][]string, error) {
	rows, err := r.FindByIDs(ctx, menuIDs)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, len(rows))
	rules := make([][]string, 0, len(rows))
	for _, row := range rows {
		path := strings.TrimSpace(row.APIPath)
		method := strings.ToUpper(strings.TrimSpace(row.Method))
		if path == "" || method == "" {
			continue
		}

		key := method + " " + path
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		rules = append(rules, []string{path, method})
	}
	return rules, nil
}
