package product

import (
	"context"
	"fmt"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu       sync.RWMutex
	products map[string]Product
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{products: make(map[string]Product)}
}

func (r *MemoryRepository) Create(_ context.Context, product Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.products[product.ID] = product
	return nil
}

func (r *MemoryRepository) ByID(_ context.Context, id string) (Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p, ok := r.products[id]

	if !ok {
		return Product{}, ErrNotFound
	}

	return p, nil
}

func (r *MemoryRepository) List(_ context.Context) ([]Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]Product, 0, len(r.products))

	for _, u := range r.products {
		out = append(out, u)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })

	return out, nil
}

func (r *MemoryRepository) UpdateByID(_ context.Context, id string, updatedProduct Product) (Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, ok := r.products[id]

	if !ok {
		return Product{}, ErrNotFound
	}

	r.products[id] = updatedProduct

	return updatedProduct, nil
}

func (r *MemoryRepository) TakeStock(_ context.Context, quantities map[string]int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, quantity := range quantities {
		product, ok := r.products[id]

		if !ok {
			return ErrNotFound
		}

		if product.Stock < quantity {
			return fmt.Errorf("%w: %s (%d left)", ErrInsufficientStock, product.Name, product.Stock)
		}

		product.Stock -= quantity

		r.products[id] = product
	}

	return nil
}
