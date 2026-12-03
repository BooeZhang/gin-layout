package system

import (
	"context"
	"strings"

	"gin-layout/internal/kernel/policy"
)

type PermissionService struct {
	repo      *RoleRepository
	policies  policy.Manager
	adminRole string
}

func NewPermissionService(repo *RoleRepository, policies policy.Manager, adminRole string) *PermissionService {
	return &PermissionService{repo: repo, policies: policies, adminRole: adminRole}
}

func (s *PermissionService) List(ctx context.Context, roleID int64) ([]PermissionItem, error) {
	role, found, err := s.repo.FindByID(ctx, roleID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrRoleNotFound
	}

	rules, err := s.policies.RolePermissions(ctx, role.Code)
	if err != nil {
		return nil, err
	}

	items := make([]PermissionItem, 0, len(rules))
	for _, rule := range rules {
		if len(rule) < 2 {
			continue
		}
		items = append(items, PermissionItem{Path: rule[0], Method: rule[1]})
	}
	return items, nil
}

func (s *PermissionService) Replace(ctx context.Context, roleID int64, items []PermissionItem) error {
	role, found, err := s.repo.FindByID(ctx, roleID)
	if err != nil {
		return err
	}
	if !found {
		return ErrRoleNotFound
	}
	if role.Code == s.adminRole {
		return ErrCannotModifyAdminRole
	}

	rules := make([][]string, 0, len(items))
	for _, item := range items {
		path := strings.TrimSpace(item.Path)
		method := strings.ToUpper(strings.TrimSpace(item.Method))
		if path == "" || method == "" {
			return ErrInvalidPermission
		}
		rules = append(rules, []string{path, method})
	}

	return s.policies.SyncRolePermissions(ctx, role.Code, rules)
}
