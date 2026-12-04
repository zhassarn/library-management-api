package handlers

import (
	"net/http"

	"library-management-api/internal/middleware"
	"library-management-api/internal/models"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

type AuthHandler struct {
	service *services.AuthService
}

func NewAuthHandler(service *services.AuthService) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in models.RegisterInput
	if !decodeJSON(w, r, &in) {
		return
	}
	user, err := h.service.Register(r.Context(), in)
	respond(w, http.StatusCreated, user, err)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in models.LoginInput
	if !decodeJSON(w, r, &in) {
		return
	}
	result, err := h.service.Login(r.Context(), in)
	respond(w, http.StatusOK, result, err)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		response.FromError(w, services.ErrTokenMissing)
		return
	}
	user, err := h.service.Me(r.Context(), claims.UserID)
	respond(w, http.StatusOK, user, err)
}
