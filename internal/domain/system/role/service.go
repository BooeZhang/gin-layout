package role

import "context"

type Service struct{ repo *RoleRepository }

func NewService(repo *RoleRepository) *Service { return &Service{repo: repo} }

func (s *Service) ListAll(ctx context.Context) ([]Role, error) {
	return s.repo.ListAll(ctx)
}
