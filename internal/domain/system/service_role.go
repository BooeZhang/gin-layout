package system

import "context"

type RoleService struct{ repo *RoleRepository }

func NewRoleService(repo *RoleRepository) *RoleService { return &RoleService{repo: repo} }

func (s *RoleService) ListAll(ctx context.Context) ([]RoleItem, error) {
	roles, err := s.repo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]RoleItem, 0, len(roles))
	for _, role := range roles {
		items = append(items, RoleItem{ID: role.ID, Code: role.Code, Name: role.Name})
	}
	return items, nil
}
