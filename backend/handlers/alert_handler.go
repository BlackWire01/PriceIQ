package handlers

import (
	"encoding/json"
	"net/http"

	"priceiq-backend/config"
	"priceiq-backend/middleware"
	"priceiq-backend/models"
	"priceiq-backend/services"
	"priceiq-backend/utils"

	"github.com/gorilla/mux"
)

type AlertHandler struct {
	alertService *services.AlertService
	validator    *utils.Validator
}

func NewAlertHandler(as *services.AlertService, v *utils.Validator) *AlertHandler {
	return &AlertHandler{alertService: as, validator: v}
}

func (h *AlertHandler) CreateAlert(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req models.CreateAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.ValidationErrorResponse(w, err)
		return
	}

	alert, err := h.alertService.CreateAlert(userID, &req)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}
	utils.SuccessResponse(w, http.StatusCreated, alert)
}

func (h *AlertHandler) GetAlerts(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	alerts, err := h.alertService.GetUserAlerts(userID)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, alerts)
}

func (h *AlertHandler) UpdateAlert(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	alertID := mux.Vars(r)["id"]

	var req models.UpdateAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	alert, err := h.alertService.UpdateAlert(userID, alertID, &req)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusNotFound, err.Error(), config.ErrorNotFound)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, alert)
}

func (h *AlertHandler) DeleteAlert(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	alertID := mux.Vars(r)["id"]

	if err := h.alertService.DeleteAlert(userID, alertID); err != nil {
		utils.ErrorResponseWithCode(w, http.StatusNotFound, err.Error(), config.ErrorNotFound)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, map[string]string{"message": "Alert deleted"})
}
