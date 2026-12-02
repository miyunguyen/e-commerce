package product

import (
	"context"
	"sort"
	"sync"
)

type MemoryRepository struct {
	mu     sync.RWMutex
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

	u, ok := r.products[id]

	if !ok {
		return Product{}, ErrNotFound
	}

	return u, nil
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
