package order

import (
	"context"
)

type Repository interface {
	Create(ctx context.Context, u Order) error
	ByID(ctx context.Context, id string) (Order, error)
	List(ctx context.Context) ([]Order, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Create(ctx context.Context, payload PlaceOrderRequest) (Order, error) {
	// TODO

	return Order{}, nil
}

func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]Order, error) {
	return s.repo.List(ctx)
}
