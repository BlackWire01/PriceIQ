package handlers

import (
	"net/http"

	"priceiq-backend/config"
	"priceiq-backend/models"
	"priceiq-backend/services"
	"priceiq-backend/utils"

	"github.com/gorilla/mux"
)

type ReviewHandler struct {
	reviewService *services.ReviewService
	mlClient      *services.MLClient
}

func NewReviewHandler(rs *services.ReviewService, ml *services.MLClient) *ReviewHandler {
	return &ReviewHandler{reviewService: rs, mlClient: ml}
}

func (h *ReviewHandler) GetReviews(w http.ResponseWriter, r *http.Request) {
	listingID := mux.Vars(r)["listing_id"]
	genuineOnly := r.URL.Query().Get("genuine_only") != "false"

	reviews, err := h.reviewService.GetReviews(listingID, genuineOnly)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, reviews)
}

func (h *ReviewHandler) GetAnalysis(w http.ResponseWriter, r *http.Request) {
	listingID := mux.Vars(r)["listing_id"]

	analysis, err := h.reviewService.GetReviewAnalysis(listingID)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, analysis)
}

func (h *ReviewHandler) ClassifyReviews(w http.ResponseWriter, r *http.Request) {
	listingID := mux.Vars(r)["listing_id"]

	reviews, err := h.reviewService.GetReviews(listingID, false)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}

	// Prepare for ML classification
	var toClassify []models.ReviewForClassification
	for _, rev := range reviews {
		toClassify = append(toClassify, models.ReviewForClassification{
			ID:               rev.ID,
			Text:             rev.Text,
			Rating:           rev.Rating,
			VerifiedPurchase: rev.VerifiedPurchase,
			HelpfulVotes:     rev.HelpfulVotes,
		})
	}

	results, err := h.mlClient.ClassifyReviews(toClassify)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusServiceUnavailable,
			"ML service error: "+err.Error(), config.ErrorInternal)
		return
	}

	// Update classifications in DB
	for _, result := range results {
		h.reviewService.UpdateClassification(result.ReviewID, result.IsFake, result.FakeConfidence)
	}

	utils.SuccessResponse(w, http.StatusOK, map[string]interface{}{
		"classified": len(results),
		"results":    results,
	})
}
