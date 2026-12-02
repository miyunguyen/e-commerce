package product

import (
	"context"
	"fmt"
	"time"
)

var products = []Product{
	{ID: "b545a1fd-b20b-40c4-b378-000000000000", Name: "Computer Systems: A Programmer's Perspective", Price: 300000, Stock: 30},
	{ID: "b545a1fd-b20b-40c4-b378-000000000001", Name: "Clean Code: A Handbook of Agile Software Craftsmanship", Price: 396000, Stock: 10},
	{ID: "b545a1fd-b20b-40c4-b378-000000000002", Name: "Designing Data-Intensive Applications", Price: 420000, Stock: 3},
	{ID: "b545a1fd-b20b-40c4-b378-000000000003", Name: "Computer Networking A Top-Down Approach", Price: 330000, Stock: 12},
}

func Seed(ctx context.Context, repo Repository) error {
	for _, p := range products {
		p.CreatedAt = time.Now().UTC()

		if err := repo.Create(ctx, p); err != nil {
			return fmt.Errorf("seed %s: %w", p.Name, err)
		}
	}

	return nil
}
