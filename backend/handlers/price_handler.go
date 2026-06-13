package handlers

import (
	"net/http"

	"priceiq-backend/config"
	"priceiq-backend/services"
	"priceiq-backend/utils"

	"github.com/gorilla/mux"
)

type PriceHandler struct {
	priceService *services.PriceService
}

func NewPriceHandler(ps *services.PriceService) *PriceHandler {
	return &PriceHandler{priceService: ps}
}

func (h *PriceHandler) GetPriceHistory(w http.ResponseWriter, r *http.Request) {
	listingID := mux.Vars(r)["listing_id"]
	rangeStr := r.URL.Query().Get("range")
	if rangeStr == "" {
		rangeStr = "30d"
	}

	history, err := h.priceService.GetPriceHistory(listingID, rangeStr)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusBadRequest, err.Error(), config.ErrorValidation)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, history)
}

func (h *PriceHandler) GetPredictions(w http.ResponseWriter, r *http.Request) {
	listingID := mux.Vars(r)["listing_id"]

	predictions, err := h.priceService.GetPredictions(listingID)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, predictions)
}
