package system

import "context"

type RoleService struct{ repo *RoleRepository }

func NewRoleService(repo *RoleRepository) *RoleService { return &RoleService{repo: repo} }

func (s *RoleService) ListAll(ctx context.Context) ([]Role, error) {
	return s.repo.ListAll(ctx)
}

func (s *RoleService) FindByIDs(ctx context.Context, ids []int64) ([]Role, error) {
	return s.repo.FindByIDs(ctx, ids)
}

func (s *RoleService) CodesByUserID(ctx context.Context, userID int64) ([]string, error) {
	return s.repo.CodesByUserID(ctx, userID)
}
