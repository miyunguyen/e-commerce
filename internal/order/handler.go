package order

import (
	"encoding/json"
	"net/http"

	"github.com/miyunguyen/e-commerce/internal/platform/httpx"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /orders", h.list)
	mux.HandleFunc("GET /orders/{id}", h.get)
	mux.HandleFunc("POST /orders", h.create)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userList, err := h.svc.List(r.Context())

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.JSON(w, http.StatusOK, userList)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	user, err := h.svc.Get(r.Context(), id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	httpx.JSON(w, http.StatusOK, user)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	payload := PlaceOrderRequest{}
	err := json.NewDecoder(r.Body).Decode(&payload)

	if err != nil {
		http.Error(w, "error reading json", http.StatusBadRequest)
		return
	}

	newOrder, err := h.svc.Create(r.Context(), payload)

	if err != nil {
		// if errors.Is(err, ErrCustomerNotFound) || errors.Is(err, Er)

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	httpx.JSON(w, http.StatusCreated, newOrder)
}
