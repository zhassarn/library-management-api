package handlers

import (
	"net/http"
	"time"

	"library-management-api/internal/response"
	"library-management-api/internal/services"
)

type HealthHandler struct {
	service   *services.HealthService
	startedAt time.Time
}

func NewHealthHandler(service *services.HealthService) *HealthHandler {
	return &HealthHandler{service: service, startedAt: time.Now()}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]any{
		"status":        "UP",
		"time":          time.Now().Format(time.RFC3339),
		"uptimeSeconds": int(time.Since(h.startedAt).Seconds()),
	})
}

func (h *HealthHandler) Database(w http.ResponseWriter, r *http.Request) {
	if err := h.service.CheckDB(r.Context()); err != nil {
		response.FromError(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]any{"database": "UP"})
}
