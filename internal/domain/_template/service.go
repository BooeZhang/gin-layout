package example

import (
	"context"

	infradb "gin-layout/internal/infra/db"
)

type Service struct {
	repo *Repository
	tx   *infradb.Runner
}

func NewService(repo *Repository, tx *infradb.Runner) *Service {
	return &Service{repo: repo, tx: tx}
}

func (s *Service) List(ctx context.Context) ([]Item, error) {
	return s.repo.List(ctx)
}

func (s *Service) Create(ctx context.Context, name string) (*Item, error) {
	item := &Item{Name: name}
	err := s.tx.Run(ctx, func(ctx context.Context, tx infradb.Tx) error {
		return s.repo.Create(ctx, tx, item)
	})
	if err != nil {
		return nil, err
	}
	return item, nil
}
