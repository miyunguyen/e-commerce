package errorsx

import "errors"

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrUserNotFound      = errors.New("user not found")
	ErrUserNameRequired  = errors.New("user name is missing")
	ErrOrderNotFound     = errors.New("order not found")
	ErrCustomerRequired  = errors.New("customer is missing")
	ErrCustomerNotFound  = errors.New("customer not found")
	ErrInvalidQuantity   = errors.New("invalid item's quantity")
	ErrNoItem            = errors.New("order has no item")
	ErrUpdateStock       = errors.New("failed to update stock")
	ErrReadingJSON       = errors.New("failed to read JSON")
)
