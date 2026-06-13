package handlers

import (
	"encoding/json"
	"net/http"

	"priceiq-backend/config"
	"priceiq-backend/middleware"
	"priceiq-backend/models"
	"priceiq-backend/scraper"
	"priceiq-backend/services"
	"priceiq-backend/utils"

	"github.com/gorilla/mux"
)

type ComparisonHandler struct {
	comparisonService *services.ComparisonService
	productService    *services.ProductService
	scraperRegistry   *scraper.Registry
}

func NewComparisonHandler(
	cs *services.ComparisonService,
	ps *services.ProductService,
	sr *scraper.Registry,
) *ComparisonHandler {
	return &ComparisonHandler{
		comparisonService: cs,
		productService:    ps,
		scraperRegistry:   sr,
	}
}

func (h *ComparisonHandler) CompareProduct(w http.ResponseWriter, r *http.Request) {
	productID := mux.Vars(r)["product_id"]

	comparison, err := h.comparisonService.CompareProduct(productID)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusNotFound, "Product not found", config.ErrorNotFound)
		return
	}

	utils.SuccessResponse(w, http.StatusOK, comparison)
}

// CompareByURL handles POST /api/compare/url
// User pastes a product URL -> we scrape it, find/create the product,
// then try to find matching products on other platforms.
func (h *ComparisonHandler) CompareByURL(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req models.TrackProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if req.URL == "" {
		utils.ErrorResponseWithCode(w, http.StatusBadRequest, "URL is required", config.ErrorValidation)
		return
	}

	// Parse URL to detect platform
	parsed, err := utils.ParseProductURL(req.URL)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusBadRequest, err.Error(), config.ErrorValidation)
		return
	}

	// Check if this URL is already tracked
	existing, err := h.productService.FindListingByURL(req.URL)
	if err == nil && existing != nil {
		// Product exists — return comparison for it
		comparison, err := h.comparisonService.CompareProduct(existing.ProductID)
		if err != nil {
			utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
			return
		}
		utils.SuccessResponse(w, http.StatusOK, comparison)
		return
	}

	// Scrape the source URL
	sourceScraper := h.scraperRegistry.GetScraper(parsed.Platform)
	if sourceScraper == nil {
		utils.ErrorResponseWithCode(w, http.StatusBadRequest,
			"Scraper not available for "+parsed.Platform, config.ErrorScraping)
		return
	}

	scraped, err := sourceScraper.ScrapeProduct(r.Context(), req.URL)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError,
			"Failed to scrape: "+err.Error(), config.ErrorScraping)
		return
	}

	// Create the product
	product, err := h.productService.CreateProduct(scraped)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}

	// Create listing for the source platform
	listing, err := h.productService.CreateListing(product.ID, scraped)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}

	// Save initial price snapshot
	h.productService.SavePriceSnapshot(listing.ID, scraped)

	// Track for user if authenticated
	if userID != "" {
		h.productService.TrackProduct(userID, product.ID)
	}

	// Now try to find the same product on other platforms (async-like, best effort)
	otherPlatforms := h.scraperRegistry.AllPlatforms()
	crossPlatformResults := []models.ComparisonEntry{
		{
			Platform:    scraped.Platform,
			Price:       scraped.Price,
			MRP:         scraped.MRP,
			DiscountPct: scraped.DiscountPct,
			Seller:      scraped.Seller,
			URL:         scraped.URL,
			InStock:     scraped.InStock,
			IsBestDeal:  true, // only one so far
		},
	}

	// For each other platform, try a search-based match
	// This is best-effort: we search the product name on each platform
	// and see if we get a high-confidence match
	for _, platform := range otherPlatforms {
		if platform == parsed.Platform {
			continue
		}

		s := h.scraperRegistry.GetScraper(platform)
		if s == nil {
			continue
		}

		// We don't have search URLs for other platforms yet,
		// so we note them as "not found" for now.
		// Cross-platform auto-search is a Phase 2 feature.
		// For now, only the source platform is returned.
		_ = s
	}

	// Determine best deal
	bestPrice := float64(999999999)
	bestIdx := 0
	for i, e := range crossPlatformResults {
		if e.InStock && e.Price > 0 && e.Price < bestPrice {
			bestPrice = e.Price
			bestIdx = i
		}
	}
	crossPlatformResults[bestIdx].IsBestDeal = true

	utils.SuccessResponse(w, http.StatusCreated, models.ComparisonResponse{
		Product:  *product,
		Listings: crossPlatformResults,
		BestDeal: &crossPlatformResults[bestIdx],
	})
}
