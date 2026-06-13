package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"priceiq-backend/config"
	"priceiq-backend/middleware"
	"priceiq-backend/models"
	"priceiq-backend/scraper"
	"priceiq-backend/services"
	"priceiq-backend/utils"

	"github.com/gorilla/mux"
)

type ProductHandler struct {
	productService   *services.ProductService
	scraperRegistry  *scraper.Registry
	affiliateService *services.AffiliateService
	validator        *utils.Validator
}

func NewProductHandler(
	ps *services.ProductService,
	sr *scraper.Registry,
	as *services.AffiliateService,
	v *utils.Validator,
) *ProductHandler {
	return &ProductHandler{
		productService:   ps,
		scraperRegistry:  sr,
		affiliateService: as,
		validator:        v,
	}
}

func (h *ProductHandler) TrackProduct(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req models.TrackProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.ErrorResponse(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.ValidationErrorResponse(w, err)
		return
	}

	// Parse URL to detect platform
	parsed, err := utils.ParseProductURL(req.URL)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusBadRequest, err.Error(), config.ErrorValidation)
		return
	}

	// Check if listing already exists
	existing, err := h.productService.FindListingByURL(req.URL)
	if err == nil && existing != nil {
		// Already tracked, just add to user's tracked products
		h.productService.TrackProduct(userID, existing.ProductID)
		product, _ := h.productService.GetProduct(existing.ProductID)
		utils.SuccessResponse(w, http.StatusOK, product)
		return
	}

	// Get scraper for this platform
	s := h.scraperRegistry.GetScraper(parsed.Platform)
	if s == nil {
		utils.ErrorResponseWithCode(w, http.StatusBadRequest,
			"Scraper not available for "+parsed.Platform, config.ErrorScraping)
		return
	}

	// Scrape product
	scraped, err := s.ScrapeProduct(r.Context(), req.URL)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError,
			"Failed to scrape product: "+err.Error(), config.ErrorScraping)
		return
	}

	// Create product
	product, err := h.productService.CreateProduct(scraped)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}

	// Create listing
	listing, err := h.productService.CreateListing(product.ID, scraped)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}

	// Save initial price
	h.productService.SavePriceSnapshot(listing.ID, scraped)

	// Track for user
	h.productService.TrackProduct(userID, product.ID)

	// Refresh product with listings
	product, _ = h.productService.GetProduct(product.ID)
	utils.SuccessResponse(w, http.StatusCreated, product)
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	product, err := h.productService.GetProduct(id)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusNotFound, "Product not found", config.ErrorNotFound)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, product)
}

func (h *ProductHandler) GetListings(w http.ResponseWriter, r *http.Request) {
	productID := mux.Vars(r)["id"]
	listings, err := h.productService.GetListingsForProduct(productID)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusNotFound, "Listings not found", config.ErrorNotFound)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, listings)
}

func (h *ProductHandler) SearchProducts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		utils.ErrorResponse(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 || pageSize > config.MaxPageSize {
		pageSize = config.DefaultPageSize
	}

	products, total, err := h.productService.SearchProducts(query, pageSize, (page-1)*pageSize)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}

	totalPages := total / pageSize
	if total%pageSize > 0 {
		totalPages++
	}

	utils.PaginatedSuccessResponse(w, products, &utils.PageMeta{
		Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages,
	})
}

func (h *ProductHandler) GetTrackedProducts(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	products, err := h.productService.GetTrackedProducts(userID)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, products)
}

func (h *ProductHandler) UntrackProduct(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	productID := mux.Vars(r)["id"]

	if err := h.productService.UntrackProduct(userID, productID); err != nil {
		utils.ErrorResponseWithCode(w, http.StatusNotFound, err.Error(), config.ErrorNotFound)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, map[string]string{"message": "Product untracked"})
}

func (h *ProductHandler) GetTrending(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 1 || limit > 50 {
		limit = 10
	}

	products, err := h.productService.GetTrendingProducts(limit)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}
	utils.SuccessResponse(w, http.StatusOK, products)
}
