package handlers

import (
	"net/http"

	"library-management-api/internal/models"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

type LoanHandler struct {
	service *services.LoanService
}

func NewLoanHandler(service *services.LoanService) *LoanHandler {
	return &LoanHandler{service: service}
}

func (h *LoanHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetAll(r.Context())
	respond(w, http.StatusOK, result, err)
}

func (h *LoanHandler) GetActive(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetActive(r.Context())
	respond(w, http.StatusOK, result, err)
}

func (h *LoanHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	loan, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, loan)
}

func (h *LoanHandler) Borrow(w http.ResponseWriter, r *http.Request) {
	var in models.LoanInput
	if !decodeJSON(w, r, &in) {
		return
	}
	loan, err := h.service.Borrow(r.Context(), in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, loan)
}

func (h *LoanHandler) Return(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	loan, err := h.service.Return(r.Context(), id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, loan)
}

func (h *LoanHandler) Statistics(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.Statistics(r.Context())
	respond(w, http.StatusOK, result, err)
}
