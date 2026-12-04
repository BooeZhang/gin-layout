package system

import (
	"context"
	"fmt"
	"strings"

	"gin-layout/internal/kernel/policy"
)

// 保存角色-菜单关系，并把菜单上的接口映射同步为 casbin 策略
func syncRoleMenus(
	ctx context.Context,
	roles *RoleRepository,
	menus *MenuRepository,
	policies policy.Manager,
	roleID int64,
	roleCode string,
	menuIDs []int64,
) error {
	if policies == nil {
		return fmt.Errorf("sync role %s: policy manager is nil", roleCode)
	}

	completed, err := menus.CompleteAncestorIDs(ctx, menuIDs)
	if err != nil {
		return fmt.Errorf("complete menu ancestors: %w", err)
	}

	if err := roles.ReplaceRoleMenus(ctx, roleID, completed); err != nil {
		return fmt.Errorf("replace role menus: %w", err)
	}

	rules, err := menus.PermissionRules(ctx, completed)
	if err != nil {
		return fmt.Errorf("load menu permissions: %w", err)
	}

	if err := policies.SyncRolePermissions(ctx, roleCode, rules); err != nil {
		return fmt.Errorf("sync role permissions: %w", err)
	}

	return nil
}

type MenuService struct {
	repo      *MenuRepository
	roles     *RoleRepository
	policies  policy.Manager
	adminRole string
}

func NewMenuService(repo *MenuRepository, roles *RoleRepository, policies policy.Manager, adminRole string) *MenuService {
	return &MenuService{repo: repo, roles: roles, policies: policies, adminRole: adminRole}
}

func (s *MenuService) List(ctx context.Context) ([]MenuItem, error) {
	rows, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}

	return ToMenuTree(rows), nil
}

func (s *MenuService) ListAll(ctx context.Context) ([]SysMenuRow, error) {
	return s.repo.ListAll(ctx)
}

func (s *MenuService) ListByRoleIDs(ctx context.Context, roleIDs []int64) ([]SysMenuRow, error) {
	return s.repo.ListEnabledByRoleIDs(ctx, roleIDs)
}

func (s *MenuService) TreeByRoleIDs(ctx context.Context, roleIDs []int64) ([]MenuItem, error) {
	rows, err := s.ListByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	
	return ToMenuTree(rows), nil
}

func (s *MenuService) Create(ctx context.Context, req CreateMenuReq) (CreateMenuRes, error) {
	name := strings.TrimSpace(req.Name)
	code := strings.TrimSpace(req.Code)
	if name == "" || code == "" {
		return CreateMenuRes{}, ErrInvalidMenuInput
	}

	if err := validateMenuType(req.Type); err != nil {
		return CreateMenuRes{}, err
	}

	if _, found, err := s.repo.FindByCode(ctx, code); err != nil {
		return CreateMenuRes{}, err
	} else if found {
		return CreateMenuRes{}, ErrMenuExists
	}

	if err := s.validateParent(ctx, req.ParentID, 0); err != nil {
		return CreateMenuRes{}, err
	}

	row := &SysMenuRow{
		ParentID:   req.ParentID,
		Name:       name,
		Code:       &code,
		Type:       req.Type,
		Path:       strings.TrimSpace(req.Path),
		Redirect:   strings.TrimSpace(req.Redirect),
		Component:  strings.TrimSpace(req.Component),
		Icon:       strings.TrimSpace(req.Icon),
		ActiveMenu: strings.TrimSpace(req.ActiveMenu),
		Link:       strings.TrimSpace(req.Link),
		Query:      req.Query,
		Remark:     strings.TrimSpace(req.Remark),
		Sort:       req.Sort,
		Level:      req.Level,
		Hidden:     boolValue(req.Hidden, false),
		Cache:      boolValue(req.Cache, true),
		Affix:      boolValue(req.Affix, false),
		Breadcrumb: boolValue(req.Breadcrumb, true),
		AlwaysShow: boolValue(req.AlwaysShow, false),
		External:   boolValue(req.External, false),
		Iframe:     boolValue(req.Iframe, false),
		Enabled:    boolValue(req.Enabled, true),
		Method:     strings.ToUpper(strings.TrimSpace(req.Method)),
		APIPath:    strings.TrimSpace(req.APIPath),
		PermCode:   optionalString(req.PermCode),
	}
	if err := s.repo.Create(ctx, row); err != nil {
		return CreateMenuRes{}, fmt.Errorf("create menu: %w", err)
	}

	return CreateMenuRes{ID: row.ID}, nil
}

func (s *MenuService) GetOne(ctx context.Context, id int64) (*MenuItem, error) {
	row, found, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, ErrMenuNotFound
	}

	item := toMenuItem(*row)

	return &item, nil
}

func (s *MenuService) Update(ctx context.Context, req UpdateMenuReq) (UpdateMenuRes, error) {
	row, found, err := s.repo.FindByID(ctx, req.MenuID)
	if err != nil {
		return UpdateMenuRes{}, err
	}
	if !found {
		return UpdateMenuRes{}, ErrMenuNotFound
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return UpdateMenuRes{}, ErrInvalidMenuInput
		}
		row.Name = name
	}
	if req.Type != nil {
		if err := validateMenuType(*req.Type); err != nil {
			return UpdateMenuRes{}, err
		}
		row.Type = *req.Type
	}
	if req.ParentID.Set {
		if err := s.validateParent(ctx, req.ParentID.Value, row.ID); err != nil {
			return UpdateMenuRes{}, err
		}
		row.ParentID = req.ParentID.Value
	}
	if req.Path != nil {
		row.Path = strings.TrimSpace(*req.Path)
	}
	if req.Redirect != nil {
		row.Redirect = strings.TrimSpace(*req.Redirect)
	}
	if req.Component != nil {
		row.Component = strings.TrimSpace(*req.Component)
	}
	if req.Icon != nil {
		row.Icon = strings.TrimSpace(*req.Icon)
	}
	if req.ActiveMenu != nil {
		row.ActiveMenu = strings.TrimSpace(*req.ActiveMenu)
	}
	if req.Link != nil {
		row.Link = strings.TrimSpace(*req.Link)
	}
	if req.Query != nil {
		row.Query = *req.Query
	}
	if req.Remark != nil {
		row.Remark = strings.TrimSpace(*req.Remark)
	}
	if req.Sort != nil {
		row.Sort = *req.Sort
	}
	if req.Level != nil {
		row.Level = *req.Level
	}
	if req.Hidden != nil {
		row.Hidden = *req.Hidden
	}
	if req.Cache != nil {
		row.Cache = *req.Cache
	}
	if req.Affix != nil {
		row.Affix = *req.Affix
	}
	if req.Breadcrumb != nil {
		row.Breadcrumb = *req.Breadcrumb
	}
	if req.AlwaysShow != nil {
		row.AlwaysShow = *req.AlwaysShow
	}
	if req.External != nil {
		row.External = *req.External
	}
	if req.Iframe != nil {
		row.Iframe = *req.Iframe
	}
	if req.Enabled != nil {
		row.Enabled = *req.Enabled
	}
	if req.Method != nil {
		row.Method = strings.ToUpper(strings.TrimSpace(*req.Method))
	}
	if req.APIPath != nil {
		row.APIPath = strings.TrimSpace(*req.APIPath)
	}
	if req.PermCode != nil {
		row.PermCode = optionalString(*req.PermCode)
	}

	if err := s.repo.Update(ctx, row); err != nil {
		return UpdateMenuRes{}, fmt.Errorf("update menu: %w", err)
	}

	if err := s.refreshRoles(ctx, []int64{row.ID}); err != nil {
		return UpdateMenuRes{}, err
	}

	return UpdateMenuRes{}, nil
}

func (s *MenuService) Delete(ctx context.Context, id int64) error {
	if _, found, err := s.repo.FindByID(ctx, id); err != nil {
		return err
	} else if !found {
		return ErrMenuNotFound
	}

	roleIDs, err := s.repo.DeleteWithRelations(ctx, id)
	if err != nil {
		return fmt.Errorf("delete menu: %w", err)
	}

	// 菜单删除后，关联角色需要重新计算策略,已删除菜单仍可作为“移除”信号
	for _, roleID := range roleIDs {
		if err := s.syncOneRole(ctx, roleID); err != nil {
			return err
		}
	}

	return nil
}

func (s *MenuService) refreshRoles(ctx context.Context, menuIDs []int64) error {
	seen := make(map[int64]struct{}, len(menuIDs))
	for _, menuID := range menuIDs {
		roleIDs, err := s.repo.RoleIDsByMenuID(ctx, menuID)
		if err != nil {
			return err
		}

		for _, roleID := range roleIDs {
			if _, ok := seen[roleID]; ok {
				continue
			}
			seen[roleID] = struct{}{}

			if err := s.syncOneRole(ctx, roleID); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *MenuService) syncOneRole(ctx context.Context, roleID int64) error {
	role, found, err := s.roles.FindByID(ctx, roleID)
	if err != nil {
		return err
	}

	if !found || role.Code == s.adminRole {
		return nil
	}

	menuIDs, err := s.roles.MenuIDsByRoleID(ctx, roleID)
	if err != nil {
		return err
	}

	return syncRoleMenus(ctx, s.roles, s.repo, s.policies, role.ID, role.Code, menuIDs)
}

func (s *MenuService) validateParent(ctx context.Context, parentID *int64, selfID int64) error {
	if parentID == nil {
		return nil
	}
	if *parentID == selfID {
		return ErrInvalidMenuInput
	}
	_, found, err := s.repo.FindByID(ctx, *parentID)
	if err != nil {
		return err
	}
	if !found {
		return ErrMenuNotFound
	}

	return nil
}

func validateMenuType(menuType string) error {
	switch menuType {
	case MenuTypeCatalog, MenuTypeMenu, MenuTypeButton:
		return nil
	default:
		return ErrInvalidMenuType
	}
}

func boolValue(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}

	return *value
}

func optionalString(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func ToMenuTree(rows []SysMenuRow) []MenuItem {
	index := make(map[int64]struct{}, len(rows))
	for _, row := range rows {
		index[row.ID] = struct{}{}
	}

	childrenByParent := make(map[int64][]SysMenuRow)
	roots := make([]SysMenuRow, 0, len(rows))
	for _, row := range rows {
		if row.ParentID == nil {
			roots = append(roots, row)
			continue
		}

		if _, ok := index[*row.ParentID]; !ok {
			roots = append(roots, row)
			continue
		}

		childrenByParent[*row.ParentID] = append(childrenByParent[*row.ParentID], row)
	}

	items := make([]MenuItem, 0, len(roots))
	for i := range roots {
		items = append(items, buildMenuTree(roots[i], childrenByParent))
	}

	return items
}

func buildMenuTree(row SysMenuRow, childrenByParent map[int64][]SysMenuRow) MenuItem {
	item := toMenuItem(row)
	children := childrenByParent[row.ID]
	if len(children) > 0 {
		item.Children = make([]MenuItem, 0, len(children))
		for _, child := range children {
			item.Children = append(item.Children, buildMenuTree(child, childrenByParent))
		}
	}

	return item
}

func toMenuItem(row SysMenuRow) MenuItem {
	return MenuItem{
		ID:         row.ID,
		ParentID:   row.ParentID,
		Name:       row.Name,
		Code:       stringValue(row.Code),
		Type:       row.Type,
		Path:       row.Path,
		Redirect:   row.Redirect,
		Component:  row.Component,
		Icon:       row.Icon,
		ActiveMenu: row.ActiveMenu,
		Link:       row.Link,
		Query:      row.Query,
		Remark:     row.Remark,
		Sort:       row.Sort,
		Level:      row.Level,
		Hidden:     row.Hidden,
		Cache:      row.Cache,
		Affix:      row.Affix,
		Breadcrumb: row.Breadcrumb,
		AlwaysShow: row.AlwaysShow,
		External:   row.External,
		Iframe:     row.Iframe,
		Enabled:    row.Enabled,
		Method:     row.Method,
		APIPath:    row.APIPath,
		PermCode:   stringValue(row.PermCode),
	}
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
