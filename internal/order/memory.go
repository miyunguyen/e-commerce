package order

import (
	"context"
	"sort"
	"sync"

	"github.com/miyunguyen/e-commerce/internal/platform/errorsx"
)

type MemoryRepository struct {
	mu     sync.RWMutex
	orders map[string]Order
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{orders: make(map[string]Order)}
}

func (r *MemoryRepository) Create(_ context.Context, order Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.orders[order.ID] = order
	return nil
}

func (r *MemoryRepository) ByID(_ context.Context, id string) (Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, ok := r.orders[id]

	if !ok {
		return Order{}, errorsx.ErrOrderNotFound
	}

	return u, nil
}

func (r *MemoryRepository) List(_ context.Context) ([]Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	out := make([]Order, 0, len(r.orders))

	for _, u := range r.orders {
		out = append(out, u)
	}

	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })

	return out, nil
}
