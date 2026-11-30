package access

import (
	"context"
	"fmt"
	"gin-layout/internal/infra/log"

	infradb "gin-layout/internal/infra/db"
	"gin-layout/internal/shared/common"
)

type MenuService struct {
	common.BaseService

	tx *infradb.Runner

	repo MenuStore
}

type MenuDeps struct {
	Base common.BaseService
	Tx   *infradb.Runner
	Repo MenuStore
}

func NewMenuService(deps MenuDeps) *MenuService {
	return &MenuService{
		BaseService: deps.Base,
		tx:          deps.Tx,
		repo:        deps.Repo,
	}
}

func (s *MenuService) List(ctx context.Context) ([]MenuItem, error) {
	log.Ctx(ctx).Debug().Msg("listing menus")
	rows, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	return ToMenuTree(rows), nil
}

func (s *MenuService) ListAll(ctx context.Context) ([]Menu, error) {
	rows, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *MenuService) Create(ctx context.Context, in CreateMenuReq) (res CreateMenuRes, err error) {
	log.Ctx(ctx).Debug().Any("input", in).Msg("creating menu")

	existing, found, err := s.repo.FindByCode(ctx, *in.Code)
	if err != nil {
		return res, err
	}
	if found && existing != nil {
		return res, ErrMenuExists
	}

	m := &Menu{}
	applyCreateInput(m, in)

	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		return s.repo.Create(ctx, m)
	}); err != nil {
		return res, fmt.Errorf("CreateMenu (name=%s): %w", in.Name, err)
	}
	return CreateMenuRes{ID: m.ID}, nil
}

func (s *MenuService) GetOne(ctx context.Context, id int64) (*MenuItem, error) {
	m, found, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrMenuNotFound
	}
	return toMenuItem(m), nil
}

func (s *MenuService) Update(ctx context.Context, in UpdateMenuReq) (res UpdateMenuRes, err error) {
	log.Ctx(ctx).Debug().Any("input", in).Msg("updating menu")

	m, found, err := s.repo.FindByID(ctx, in.MenuID)
	if err != nil {
		return res, err
	}
	if !found {
		return res, ErrMenuNotFound
	}
	applyUpdateFields(m, in)

	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		return s.repo.Update(ctx, m)
	}); err != nil {
		return res, err
	}
	return res, nil
}

func (s *MenuService) Delete(ctx context.Context, id int64) error {
	log.Ctx(ctx).Debug().Int64("menuID", id).Msg("deleting menu")
	if err := s.tx.Run(ctx, func(ctx context.Context, _ infradb.Tx) error {
		return s.repo.Delete(ctx, id)
	}); err != nil {
		return fmt.Errorf("DeleteMenu (id=%d): %w", id, err)
	}
	return nil
}

func (s *MenuService) FindAllMenuIDs(ctx context.Context) ([]int64, error) {
	rows, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	menuIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		menuIDs = append(menuIDs, row.ID)
	}
	return menuIDs, nil
}

func (s *MenuService) CompleteMenuIDsWithAncestors(ctx context.Context, menuIDs []int64) ([]int64, error) {
	if len(menuIDs) == 0 {
		return []int64{}, nil
	}

	rows, err := s.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	parentByID := make(map[int64]*int64, len(rows))
	for _, row := range rows {
		parentByID[row.ID] = row.ParentID
	}

	seen := make(map[int64]struct{}, len(menuIDs))
	completed := make([]int64, 0, len(menuIDs))
	var addWithAncestors func(int64)
	addWithAncestors = func(menuID int64) {
		if _, ok := seen[menuID]; ok {
			return
		}
		seen[menuID] = struct{}{}
		completed = append(completed, menuID)
		if parentID := parentByID[menuID]; parentID != nil {
			addWithAncestors(*parentID)
		}
	}

	for _, menuID := range menuIDs {
		addWithAncestors(menuID)
	}
	return completed, nil
}

func (s *MenuService) FindPermissionObjectsByMenuIDs(ctx context.Context, menuIDs []int64) ([]string, error) {
	if len(menuIDs) == 0 {
		return []string{}, nil
	}

	rows, err := s.repo.FindByIDs(ctx, menuIDs)
	if err != nil {
		return nil, err
	}

	objects := make([]string, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		object := row.APIPath
		if row.PermCode != nil && *row.PermCode != "" {
			object = *row.PermCode
		}
		if object == "" {
			continue
		}
		if _, ok := seen[object]; ok {
			continue
		}
		seen[object] = struct{}{}
		objects = append(objects, object)
	}
	return objects, nil
}

func (s *MenuService) ListEnabledByRoleIDs(ctx context.Context, roleIDs []int64) ([]Menu, error) {
	if len(roleIDs) == 0 {
		return []Menu{}, nil
	}
	enabled := true
	return s.repo.FindMenusByRoleIDs(ctx, roleIDs, &enabled)
}

func (s *MenuService) FindByRoleIDs(ctx context.Context, roleIDs []int64, enabled *bool) ([]Menu, error) {
	return s.repo.FindMenusByRoleIDs(ctx, roleIDs, enabled)
}

func (s *MenuService) ToMenuTree(rows []Menu) []MenuItem {
	return ToMenuTree(rows)
}
