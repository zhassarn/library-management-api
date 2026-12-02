package handlers

import (
	"net/http"

	"library-management-api/internal/models"
	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

type ReaderHandler struct {
	service *services.ReaderService
}

func NewReaderHandler(service *services.ReaderService) *ReaderHandler {
	return &ReaderHandler{service: service}
}

func (h *ReaderHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, h.service.GetAll(r.URL.Query().Get("name")))
}

func (h *ReaderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	reader, err := h.service.GetByID(id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, reader)
}

func (h *ReaderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in models.ReaderInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reader, err := h.service.Create(in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, reader)
}

func (h *ReaderHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in models.ReaderInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reader, err := h.service.Update(id, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, reader)
}

func (h *ReaderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.service.Delete(id); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"deletedId": id})
}

func (h *ReaderHandler) GetLoans(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	loans, err := h.service.GetLoans(id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, loans)
}
