package handlers

import (
	"net/http"

	"priceiq-backend/db"
	"priceiq-backend/services"
	"priceiq-backend/utils"
)

type HealthHandler struct {
	dbClient *db.SupabaseClient
	mlClient *services.MLClient
}

func NewHealthHandler(dbClient *db.SupabaseClient, mlClient *services.MLClient) *HealthHandler {
	return &HealthHandler{dbClient: dbClient, mlClient: mlClient}
}

func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	dbStatus := "ok"
	if err := h.dbClient.Health(); err != nil {
		dbStatus = "error: " + err.Error()
	}

	mlStatus := "ok"
	if err := h.mlClient.Health(); err != nil {
		mlStatus = "unavailable"
	}

	utils.SuccessResponse(w, http.StatusOK, map[string]interface{}{
		"status":     "ok",
		"service":    "priceiq-backend",
		"database":   dbStatus,
		"ml_service": mlStatus,
	})
}
