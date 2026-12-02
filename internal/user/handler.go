package user

import (
	"encoding/json"
	"net/http"

	"github.com/miyunguyen/e-commerce/internal/platform/errorsx"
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
	mux.HandleFunc("GET /users", h.list)
	mux.HandleFunc("GET /users/{id}", h.get)
	mux.HandleFunc("POST /users", h.create)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	userList, err := h.svc.List(r.Context())

	if err != nil {
		httpx.Error(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, userList)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	user, err := h.svc.Get(r.Context(), id)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	httpx.JSON(w, http.StatusOK, user)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	payload := CreateUserPayload{}
	err := json.NewDecoder(r.Body).Decode(&payload)

	if err != nil {
		httpx.Error(w, errorsx.ErrReadingJSON)
		return
	}

	newUser, err := h.svc.Create(r.Context(), payload)

	if err != nil {
		httpx.Error(w, err)
		return
	}

	httpx.JSON(w, http.StatusCreated, newUser)
}
