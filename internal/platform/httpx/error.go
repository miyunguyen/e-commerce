package httpx

import (
	"errors"
	"log"
	"net/http"

	"github.com/miyunguyen/e-commerce/internal/platform/errorsx"
)

type errorRule struct {
	target error
	status int
}

var errorRules = []errorRule{
	{errorsx.ErrUserNotFound, http.StatusNotFound},
	{errorsx.ErrOrderNotFound, http.StatusNotFound},
	{errorsx.ErrCustomerNotFound, http.StatusNotFound},
	{errorsx.ErrProductNotFound, http.StatusNotFound},
	{errorsx.ErrUserNameRequired, http.StatusBadRequest},
	{errorsx.ErrCustomerRequired, http.StatusBadRequest},
	{errorsx.ErrInvalidQuantity, http.StatusBadRequest},
	{errorsx.ErrReadingJSON, http.StatusBadRequest},

	{errorsx.ErrNoItem, http.StatusBadRequest},

	{errorsx.ErrInsufficientStock, http.StatusConflict},

	{errorsx.ErrUpdateStock, http.StatusInternalServerError},
}

func StatusFromError(err error) int {
	for _, rule := range errorRules {
		if errors.Is(err, rule.target) {
			return rule.status
		}
	}
	return http.StatusInternalServerError
}

func Error(w http.ResponseWriter, err error) {
	status := StatusFromError(err)

	msg := err.Error()
	if status == http.StatusInternalServerError {
		log.Printf("internal error: %v", err)
		msg = http.StatusText(status)
	}

	JSON(w, status, map[string]string{"error": msg})
}
