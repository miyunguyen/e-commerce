package product

import (
	"context"
)

type Repository interface {
	Create(ctx context.Context, p Product) error
	ByID(ctx context.Context, id string) (Product, error)
	List(ctx context.Context) ([]Product, error)
	UpdateByID(ctx context.Context, id string, p Product) (Product, error)
	TakeStock(ctx context.Context, quantities map[string]int) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(ctx context.Context, payload CreateProductPayload) (Product, error) {
	// TODO

	return Product{}, nil
}

func (s *Service) Get(ctx context.Context, id string) (Product, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]Product, error) {
	return s.repo.List(ctx)
}
