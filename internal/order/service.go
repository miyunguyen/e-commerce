package order

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/miyunguyen/e-commerce/internal/product"
	"github.com/miyunguyen/e-commerce/internal/user"
)

type Repository interface {
	Create(ctx context.Context, u Order) error
	ByID(ctx context.Context, id string) (Order, error)
	List(ctx context.Context) ([]Order, error)
}

type Service struct {
	repo        Repository
	productRepo product.Repository
	userRepo    user.Repository
}

func NewService(repo Repository, productRepo product.Repository, userRepo user.Repository) *Service {
	return &Service{
		repo:        repo,
		productRepo: productRepo,
		userRepo:    userRepo,
	}
}

func (s *Service) Create(ctx context.Context, payload PlaceOrderRequest) (Order, error) {
	if payload.CustomerID == "" {
		return Order{}, ErrCustomerRequired
	}

	user, err := s.userRepo.ByID(ctx, payload.CustomerID)

	if err != nil || payload.CustomerID == "" {
		return Order{}, ErrCustomerNotFound
	}

	if len(payload.OrderItems) == 0 || payload.OrderItems == nil {
		return Order{}, ErrNoItem
	}

	var totalPrice = 0
	newStock := make(map[string]int)

	var orderItems []ItemDetail

	for _, item := range payload.OrderItems {

		product, err := s.productRepo.ByID(ctx, item.ProductID)

		if err != nil {
			return Order{}, ErrProductNotFound
		}

		if item.Quantity > product.Stock {
			return Order{}, ErrInsufficientStock
		}

		if item.Quantity <= 0 {
			return Order{}, ErrInvalidQuantity
		}

		totalPrice += item.Quantity * product.Price

		newStock[item.ProductID] = product.Stock - item.Quantity

		orderItems = append(orderItems, ItemDetail{
			ProductID:    product.ID,
			ProductName:  product.Name,
			ProductPrice: product.Price,
			Quantity:     item.Quantity,
		})
	}

	for id, newQuantity := range newStock {
		product, err := s.productRepo.ByID(ctx, id)

		if err != nil {
			return Order{}, ErrProductNotFound
		}

		product.Stock = newQuantity

		_, err = s.productRepo.UpdateByID(ctx, id, product)

		if err != nil {
			return Order{}, ErrUpdateStock
		}
	}

	newId := uuid.New().String()
	newOrder := Order{
		ID:         newId,
		Status:     StatusPending,
		Customer:   user,
		Items:      orderItems,
		CreatedAt:  time.Now().UTC(),
		TotalPrice: totalPrice,
	}

	if err := s.repo.Create(ctx, newOrder); err != nil {
		return Order{}, fmt.Errorf("error create order: %w", err)
	}

	return newOrder, nil
}

func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]Order, error) {
	return s.repo.List(ctx)
}
