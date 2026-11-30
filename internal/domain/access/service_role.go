package access

import (
	"context"
	"fmt"
	"gin-layout/internal/infra/log"

	"github.com/samber/lo"

	infradb "gin-layout/internal/infra/db"
	"gin-layout/internal/shared/page"
	"gin-layout/internal/shared/policy"
)

type RoleService struct {
	AdminPolicy

	tx *infradb.Runner

	repo     RoleStore
	users    *UserRepository
	menus    *MenuService
	policies policy.Manager
}

type RoleDeps struct {
	Admin  AdminPolicy
	Tx     *infradb.Runner
	Repo   RoleStore
	Users  *UserRepository
	Menus  *MenuService
	Policy policy.Manager
}

func NewRoleService(deps RoleDeps) *RoleService {
	return &RoleService{
		AdminPolicy: deps.Admin,
		tx:          deps.Tx,
		repo:        deps.Repo,
		users:       deps.Users,
		menus:       deps.Menus,
		policies:    deps.Policy,
	}
}

func (s *RoleService) List(ctx context.Context, in ListRoleReq) (res page.Result[RoleItem], err error) {
	log.Ctx(ctx).Debug().Any("input", in).Msg("role list")

	q := roleListQuery{
		Request: in.Request,
		Name:    in.Name, Code: in.Code, Enabled: in.Enabled,
	}
	result, total, err := s.repo.List(ctx, q)
	if err != nil {
		return res, err
	}

	items := lo.Map(result, func(item Role, _ int) RoleItem {
		return RoleItem{
			ID: item.ID, Name: item.Name, Code: item.Code,
			Description: item.Description, Sort: item.Sort,
			Enabled: item.Enabled, CreatedAt: item.CreatedAt,
		}
	})
	return page.NewResult(items, total, q.Request.Page, q.Request.PageSize), nil
}

func (s *RoleService) Create(ctx context.Context, in CreateRoleReq) (res CreateRoleRes, err error) {
	log.Ctx(ctx).Debug().Any("input", in).Msg("creating role")

	_, found, err := s.repo.FindByCode(ctx, in.Code)
	if err != nil {
		return res, err
	}
	if found {
		return res, ErrRoleExists
	}

	role := &Role{
		Name: in.Name, Code: in.Code, Description: in.Description,
		Sort: in.Sort, Enabled: in.Enabled,
	}

	var completed []int64
	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		if err := s.repo.Create(ctx, role); err != nil {
			return err
		}
		if in.PermissionIDs != nil {
			var err error
			completed, err = s.menus.CompleteMenuIDsWithAncestors(ctx, in.PermissionIDs)
			if err != nil {
				return err
			}
			return s.repo.ReplaceRoleMenus(ctx, role.ID, completed)
		}
		return nil
	}); err != nil {
		return res, fmt.Errorf("CreateRole (code=%s): %w", in.Code, err)
	}

	if in.PermissionIDs != nil {
		if err := s.syncRolePolicy(ctx, role.Code, completed); err != nil {
			return res, err
		}
	}
	return CreateRoleRes{ID: role.ID}, nil
}

func (s *RoleService) GetOne(ctx context.Context, id int64) (*RoleItem, error) {
	log.Ctx(ctx).Debug().Int64("id", id).Msg("getting role")

	r, found, err := s.repo.FindByIDWithPerm(ctx, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrRoleNotFound
	}

	res := &RoleItem{
		ID: r.ID, Name: r.Name, Code: r.Code,
		Description: r.Description, Sort: r.Sort, Enabled: r.Enabled,
		CreatedAt: r.CreatedAt, PermissionIDs: r.MenuIDs,
	}

	if s.IsAdminRole(res.Code) {
		allMenu, err := s.menus.ListAll(ctx)
		if err != nil {
			return nil, err
		}
		res.PermissionIDs = lo.Map(allMenu, func(item Menu, _ int) int64 { return item.ID })
	}
	return res, nil
}

func (s *RoleService) Update(ctx context.Context, in UpdateRoleReq) (res UpdateRoleRes, err error) {
	log.Ctx(ctx).Debug().Any("input", in).Msg("updating role")

	r, found, err := s.repo.FindByID(ctx, in.RoleID)
	if err != nil {
		return res, err
	}
	if !found {
		return res, ErrRoleNotFound
	}

	if in.Name != nil {
		r.Name = *in.Name
	}
	if in.Description != nil {
		r.Description = *in.Description
	}
	if in.Sort != nil {
		r.Sort = *in.Sort
	}
	if in.Enabled != nil {
		r.Enabled = *in.Enabled
	}

	var completed []int64
	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		if err := s.repo.Update(ctx, r); err != nil {
			return err
		}
		if in.PermissionIDs != nil {
			var err error
			completed, err = s.menus.CompleteMenuIDsWithAncestors(ctx, in.PermissionIDs)
			if err != nil {
				return err
			}
			return s.repo.ReplaceRoleMenus(ctx, r.ID, completed)
		}
		return nil
	}); err != nil {
		return res, err
	}

	if in.PermissionIDs != nil {
		if err := s.syncRolePolicy(ctx, r.Code, completed); err != nil {
			return res, err
		}
	}
	return res, nil
}

func (s *RoleService) Delete(ctx context.Context, id int64) error {
	log.Ctx(ctx).Debug().Int64("roleID", id).Msg("deleting role")

	role, found, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	if s.IsAdminRole(role.Code) {
		return ErrCannotDeleteAdminRole
	}

	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		return s.repo.DeleteWithRoleID(ctx, id)
	}); err != nil {
		return fmt.Errorf("DeleteRole (id=%d): %w", id, err)
	}
	if err := s.policies.DeleteRole(ctx, role.Code); err != nil {
		return fmt.Errorf("DeleteRolePolicy (role=%s): %w", role.Code, err)
	}
	return nil
}

func (s *RoleService) GetAll(ctx context.Context) ([]RoleItem, error) {
	roles, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	items := lo.Map(roles, func(item Role, _ int) RoleItem {
		return RoleItem{ID: item.ID, Name: item.Name, Code: item.Code}
	})
	return items, nil
}

func (s *RoleService) FindByIDs(ctx context.Context, ids []int64) ([]Role, error) {
	return s.repo.FindByIDs(ctx, ids)
}

func (s *RoleService) ListEnabledRoleIDsForUser(ctx context.Context, userID int64) ([]int64, error) {
	enabled := true
	roles, err := s.repo.FindByUserIDs(ctx, []int64{userID}, &enabled)
	if err != nil {
		return nil, err
	}
	return lo.Map(roles, func(item Role, _ int) int64 { return item.ID }), nil
}

func (s *RoleService) UserAdd(ctx context.Context, in UserAddReq) (res UserAddRes, err error) {
	log.Ctx(ctx).Debug().Ints64("userIDs", in.UserIDs).Int64("roleID", in.RoleID).Msg("adding role user")

	role, found, err := s.repo.FindByID(ctx, in.RoleID)
	if err != nil {
		return res, err
	}
	if !found {
		return res, nil
	}

	items := lo.Map(in.UserIDs, func(userID int64, _ int) SysUserRole {
		return SysUserRole{UserID: userID, RoleID: in.RoleID}
	})
	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		return s.repo.RoleAddUser(ctx, items)
	}); err != nil {
		return res, fmt.Errorf("RoleAddUser (roleID=%d, userIDs=%v): %w", in.RoleID, in.UserIDs, err)
	}

	users, err := s.users.FindByIDs(ctx, in.UserIDs)
	if err != nil {
		return res, fmt.Errorf("FindUsers for RoleAdd (roleID=%d, userIDs=%v): %w", in.RoleID, in.UserIDs, err)
	}
	for _, user := range users {
		if err := s.policies.AddRoleToUser(ctx, user.Account, role.Code); err != nil {
			return res, fmt.Errorf("AddRoleToUser (account=%s, role=%s): %w", user.Account, role.Code, err)
		}
	}
	return res, nil
}

func (s *RoleService) UserRemove(ctx context.Context, in UserRemoveReq) (res UserRemoveRes, err error) {
	log.Ctx(ctx).Debug().Ints64("userIDs", in.UserIDs).Int64("roleID", in.RoleID).Msg("removing role user")

	role, found, err := s.repo.FindByID(ctx, in.RoleID)
	if err != nil {
		return res, err
	}
	if !found {
		return res, nil
	}

	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		return s.repo.RoleRemoveUser(ctx, in.RoleID, in.UserIDs)
	}); err != nil {
		return res, fmt.Errorf("RoleRemoveUser (roleID=%d, userIDs=%v): %w", in.RoleID, in.UserIDs, err)
	}

	users, err := s.users.FindByIDs(ctx, in.UserIDs)
	if err != nil {
		return res, fmt.Errorf("FindUsers for RoleRemove (roleID=%d, userIDs=%v): %w", in.RoleID, in.UserIDs, err)
	}
	codesByUser, err := s.repo.FindRoleCodesByUserIDs(ctx, in.UserIDs)
	if err != nil {
		return res, err
	}
	for _, user := range users {
		roleCodes := lo.Filter(codesByUser[user.ID], func(code string, _ int) bool { return code != role.Code })
		if err := s.policies.SyncSysUserRoles(ctx, user.Account, roleCodes); err != nil {
			return res, fmt.Errorf("SyncUserRoles (account=%s, role=%s): %w", user.Account, role.Code, err)
		}
	}
	return res, nil
}

func (s *RoleService) syncRolePolicy(ctx context.Context, roleCode string, completedMenuIDs []int64) error {
	objects, err := s.menus.FindPermissionObjectsByMenuIDs(ctx, completedMenuIDs)
	if err != nil {
		return err
	}
	permissions := lo.Map(objects, func(object string, _ int) []string {
		return []string{object, "exec"}
	})
	return s.policies.SyncRolePermissions(ctx, roleCode, permissions)
}
