package order

import (
	"errors"
	"time"

	"github.com/miyunguyen/e-commerce/internal/user"
)

var (
	ErrNotFound          = errors.New("order not found")
	ErrCustomerRequired  = errors.New("customer is missing")
	ErrCustomerNotFound  = errors.New("customer not found")
	ErrInvalidQuantity   = errors.New("invalid item's quantity")
	ErrNoItem            = errors.New("order has no item")
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrUpdateStock       = errors.New("failed to update stock")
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
