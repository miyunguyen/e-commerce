package order

import (
	"time"

	"github.com/miyunguyen/e-commerce/internal/user"
)

type Status string

const (
	StatusPending Status = "pending"
)

type Order struct {
	ID         string       `json:"id"`
	Status     Status       `json:"status"`
	Customer   user.User    `json:"customer"`
	Items      []ItemDetail `json:"items"`
	TotalPrice int          `json:"total_price"`
	CreatedAt  time.Time    `json:"created_at"`
}

type OrderItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type ItemDetail struct {
	ProductID    string `json:"product_id"`
	ProductName  string `json:"product_name"`
	ProductPrice int    `json:"product_price"`
	Quantity     int    `json:"quantity"`
}

type PlaceOrderRequest struct {
	CustomerID string      `json:"customer_id"`
	OrderItems []OrderItem `json:"items"`
}
