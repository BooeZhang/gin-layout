package system

import (
	"context"
	"fmt"
	"strings"

	"gin-layout/internal/kernel/page"
	"gin-layout/internal/kernel/policy"
)

type RoleService struct {
	repo      *RoleRepository
	users     *UserRepository
	menus     *MenuRepository
	policies  policy.Manager
	adminRole string
}

func NewRoleService(repo *RoleRepository, users *UserRepository, menus *MenuRepository, policies policy.Manager, adminRole string) *RoleService {
	return &RoleService{repo: repo, users: users, menus: menus, policies: policies, adminRole: adminRole}
}

func (s *RoleService) List(ctx context.Context, req ListRoleReq) (page.Result[RoleItem], error) {
	q := roleListQuery{
		Request: page.Request{Page: req.Page, PageSize: req.PageSize},
		Name:    req.Name,
		Code:    req.Code,
		Enabled: req.Enabled,
	}
	rows, total, err := s.repo.List(ctx, q)
	if err != nil {
		return page.Result[RoleItem]{}, err
	}

	items := make([]RoleItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toRoleItem(row))
	}

	normalized := q.Request.Normalize()

	return page.NewResult(items, total, normalized.Page, normalized.PageSize), nil
}

func (s *RoleService) FindByIDs(ctx context.Context, ids []int64) ([]SysRoleRow, error) {
	return s.repo.FindByIDs(ctx, ids)
}

func (s *RoleService) getRoleCodesByUserID(ctx context.Context, userID int64) ([]string, error) {
	return s.repo.GetRoleCodesByUserID(ctx, userID)
}

func (s *RoleService) EnabledRoleIDsByUserID(ctx context.Context, userID int64) ([]int64, error) {
	return s.repo.EnabledRoleIDsByUserID(ctx, userID)
}

func (s *RoleService) Create(ctx context.Context, req CreateRoleReq) (CreateRoleRes, error) {
	name := strings.TrimSpace(req.Name)
	code := strings.TrimSpace(req.Code)
	if name == "" || code == "" {
		return CreateRoleRes{}, ErrInvalidRoleInput
	}

	if _, found, err := s.repo.FindByCode(ctx, code); err != nil {
		return CreateRoleRes{}, err
	} else if found {
		return CreateRoleRes{}, ErrRoleExists
	}

	row := &SysRoleRow{
		Name:        name,
		Code:        code,
		Description: strings.TrimSpace(req.Description),
		Sort:        req.Sort,
		Enabled:     req.Enabled,
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return CreateRoleRes{}, fmt.Errorf("create role: %w", err)
	}

	menuIDs := req.PermissionIDs
	if menuIDs == nil {
		menuIDs = []int64{}
	}

	if err := syncRoleMenus(ctx, s.repo, s.menus, s.policies, row.ID, row.Code, menuIDs); err != nil {
		return CreateRoleRes{}, err
	}

	return CreateRoleRes{ID: row.ID}, nil
}

func (s *RoleService) GetOne(ctx context.Context, id int64) (*RoleItem, error) {
	row, found, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrRoleNotFound
	}

	item := toRoleItem(*row)
	menuIDs, err := s.repo.MenuIDsByRoleID(ctx, id)
	if err != nil {
		return nil, err
	}

	if row.Code == s.adminRole {
		all, err := s.menus.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		menuIDs = make([]int64, 0, len(all))
		for _, menu := range all {
			menuIDs = append(menuIDs, menu.ID)
		}
	}

	item.PermissionIDs = menuIDs

	return &item, nil
}

func (s *RoleService) Update(ctx context.Context, req UpdateRoleReq) (UpdateRoleRes, error) {
	row, found, err := s.repo.FindByID(ctx, req.RoleID)
	if err != nil {
		return UpdateRoleRes{}, err
	}
	if !found {
		return UpdateRoleRes{}, ErrRoleNotFound
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return UpdateRoleRes{}, ErrInvalidRoleInput
		}

		row.Name = name
	}
	if req.Description != nil {
		row.Description = strings.TrimSpace(*req.Description)
	}
	if req.Sort != nil {
		row.Sort = *req.Sort
	}
	if req.Enabled != nil {
		if row.Code == s.adminRole && !*req.Enabled {
			return UpdateRoleRes{}, ErrCannotModifyAdminRole
		}

		row.Enabled = *req.Enabled
	}

	if err := s.repo.Update(ctx, row); err != nil {
		return UpdateRoleRes{}, fmt.Errorf("update role: %w", err)
	}

	if req.Enabled != nil {
		userIDs, err := s.repo.UserIDsByRoleID(ctx, row.ID)
		if err != nil {
			return UpdateRoleRes{}, err
		}

		if err := s.syncUserPolicies(ctx, userIDs); err != nil {
			return UpdateRoleRes{}, err
		}
	}

	// 超级管理员始终使用通配策略, 界面上的勾选不覆盖它
	if req.PermissionIDs != nil && row.Code != s.adminRole {
		if err := syncRoleMenus(ctx, s.repo, s.menus, s.policies, row.ID, row.Code, *req.PermissionIDs); err != nil {
			return UpdateRoleRes{}, err
		}
	}

	return UpdateRoleRes{}, nil
}

func (s *RoleService) Delete(ctx context.Context, id int64) error {
	row, found, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if !found {
		return ErrRoleNotFound
	}

	if row.Code == s.adminRole {
		return ErrCannotDeleteAdminRole
	}

	// 先撤销授权再删库：后续失败时按拒绝访问处理（fail closed）。
	if s.policies != nil {
		if err := s.policies.DeleteRole(ctx, row.Code); err != nil {
			return fmt.Errorf("delete role policy: %w", err)
		}
	}

	if err := s.repo.DeleteWithRelations(ctx, id); err != nil {
		return fmt.Errorf("delete role: %w", err)
	}

	return nil
}

func (s *RoleService) GetAll(ctx context.Context) ([]RoleItem, error) {
	rows, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]RoleItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, toRoleItem(row))
	}

	return items, nil
}

func (s *RoleService) UserAdd(ctx context.Context, roleID int64, req AssignRoleUsersReq) (AssignRoleUsersRes, error) {
	if _, found, err := s.repo.FindByID(ctx, roleID); err != nil {
		return AssignRoleUsersRes{}, err
	} else if !found {
		return AssignRoleUsersRes{}, ErrRoleNotFound
	}

	if err := s.repo.AddUsers(ctx, roleID, req.UserIDs); err != nil {
		return AssignRoleUsersRes{}, err
	}

	if err := s.syncUserPolicies(ctx, req.UserIDs); err != nil {
		return AssignRoleUsersRes{}, err
	}

	return AssignRoleUsersRes{}, nil
}

func (s *RoleService) UserRemove(ctx context.Context, roleID int64, req AssignRoleUsersReq) (AssignRoleUsersRes, error) {
	if _, found, err := s.repo.FindByID(ctx, roleID); err != nil {
		return AssignRoleUsersRes{}, err
	} else if !found {
		return AssignRoleUsersRes{}, ErrRoleNotFound
	}

	if err := s.repo.RemoveUsers(ctx, roleID, req.UserIDs); err != nil {
		return AssignRoleUsersRes{}, err
	}

	if err := s.syncUserPolicies(ctx, req.UserIDs); err != nil {
		return AssignRoleUsersRes{}, err
	}

	return AssignRoleUsersRes{}, nil
}

// 从数据库重新计算用户的角色并同步 Casbin g, 禁用用户清空授权
func (s *RoleService) syncUserPolicies(ctx context.Context, userIDs []int64) error {
	if s.policies == nil || len(userIDs) == 0 {
		return nil
	}
	for _, userID := range userIDs {
		u, found, err := s.users.FindByID(ctx, userID)
		if err != nil {
			return err
		}

		if !found {
			continue
		}

		if err := s.syncUserPolicy(ctx, u); err != nil {
			// 同步失败时撤销该账号全部 g，避免旧角色继续放行
			_ = s.clearUserPolicy(ctx, u.Account)

			return err
		}
	}

	return nil
}

func (s *RoleService) syncUserPolicy(ctx context.Context, u *SysUserRow) error {
	if s.policies == nil {
		return nil
	}

	var codes []string
	if u.Enabled {
		var err error
		codes, err = s.repo.GetRoleCodesByUserID(ctx, u.ID)
		if err != nil {
			return fmt.Errorf("load roles for %s: %w", u.Account, err)
		}
	}

	if err := s.policies.SyncUserRoles(ctx, u.Account, codes); err != nil {
		return fmt.Errorf("sync roles for %s: %w", u.Account, err)
	}

	return nil
}

// 删除用户的 g 关系，用于删除账号前撤销授权
func (s *RoleService) clearUserPolicy(ctx context.Context, account string) error {
	if s.policies == nil {
		return nil
	}

	if err := s.policies.DeleteUser(ctx, account); err != nil {
		return fmt.Errorf("delete user policy %s: %w", account, err)
	}

	return nil
}

func toRoleItem(row SysRoleRow) RoleItem {
	return RoleItem{
		ID:          row.ID,
		Name:        row.Name,
		Code:        row.Code,
		Description: row.Description,
		Sort:        row.Sort,
		CreatedAt:   row.CreatedAt,
		Enabled:     row.Enabled,
	}
}
