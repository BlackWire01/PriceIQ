package handlers

import (
	"context"
	"net/http"
	"sync"
	"time"

	"priceiq-backend/config"
	"priceiq-backend/scraper"
	"priceiq-backend/services"
	"priceiq-backend/utils"

	"github.com/gorilla/mux"
)

type AdminHandler struct {
	productService  *services.ProductService
	scraperRegistry *scraper.Registry
	logger          *utils.Logger
}

func NewAdminHandler(ps *services.ProductService, sr *scraper.Registry, logger *utils.Logger) *AdminHandler {
	return &AdminHandler{productService: ps, scraperRegistry: sr, logger: logger}
}

func (h *AdminHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	var productCount, listingCount, alertCount, reviewCount, priceCount int

	h.productService.DB().QueryRow(`SELECT COUNT(*) FROM products`).Scan(&productCount)
	h.productService.DB().QueryRow(`SELECT COUNT(*) FROM platform_listings`).Scan(&listingCount)
	h.productService.DB().QueryRow(`SELECT COUNT(*) FROM alerts WHERE is_active = true`).Scan(&alertCount)
	h.productService.DB().QueryRow(`SELECT COUNT(*) FROM reviews`).Scan(&reviewCount)
	h.productService.DB().QueryRow(`SELECT COUNT(*) FROM price_history`).Scan(&priceCount)

	utils.SuccessResponse(w, http.StatusOK, map[string]interface{}{
		"products":        productCount,
		"listings":        listingCount,
		"active_alerts":   alertCount,
		"reviews":         reviewCount,
		"price_snapshots": priceCount,
	})
}

func (h *AdminHandler) ForceScrape(w http.ResponseWriter, r *http.Request) {
	productID := mux.Vars(r)["product_id"]

	product, err := h.productService.GetProduct(productID)
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusNotFound, "Product not found", config.ErrorNotFound)
		return
	}

	if len(product.Listings) == 0 {
		utils.ErrorResponseWithCode(w, http.StatusBadRequest, "No listings to scrape", config.ErrorValidation)
		return
	}

	// Scrape all listings concurrently
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	type scrapeResult struct {
		ListingID string `json:"listing_id"`
		Platform  string `json:"platform"`
		Price     float64 `json:"price,omitempty"`
		Success   bool   `json:"success"`
		Error     string `json:"error,omitempty"`
	}

	var (
		results []scrapeResult
		mu      sync.Mutex
		wg      sync.WaitGroup
	)

	for _, listing := range product.Listings {
		s := h.scraperRegistry.GetScraper(listing.Platform)
		if s == nil {
			results = append(results, scrapeResult{
				ListingID: listing.ID,
				Platform:  listing.Platform,
				Success:   false,
				Error:     "no scraper available",
			})
			continue
		}

		wg.Add(1)
		go func(scrp scraper.Scraper, listingID, platform, url string) {
			defer wg.Done()

			scraped, err := scrp.ScrapeProduct(ctx, url)

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				h.logger.Warn("Force scrape failed", "platform", platform, "error", err.Error())
				results = append(results, scrapeResult{
					ListingID: listingID,
					Platform:  platform,
					Success:   false,
					Error:     err.Error(),
				})
				return
			}

			if saveErr := h.productService.SavePriceSnapshot(listingID, scraped); saveErr != nil {
				h.logger.Error("Failed to save price snapshot", saveErr, "listing", listingID)
				results = append(results, scrapeResult{
					ListingID: listingID,
					Platform:  platform,
					Success:   false,
					Error:     "save failed: " + saveErr.Error(),
				})
				return
			}

			h.productService.UpdateListingScraped(listingID)

			results = append(results, scrapeResult{
				ListingID: listingID,
				Platform:  platform,
				Price:     scraped.Price,
				Success:   true,
			})
		}(s, listing.ID, listing.Platform, listing.URL)
	}

	wg.Wait()

	succeeded := 0
	for _, r := range results {
		if r.Success {
			succeeded++
		}
	}

	utils.SuccessResponse(w, http.StatusOK, map[string]interface{}{
		"product":   product.Name,
		"total":     len(results),
		"succeeded": succeeded,
		"failed":    len(results) - succeeded,
		"results":   results,
	})
}

func (h *AdminHandler) ForceScrapeAll(w http.ResponseWriter, r *http.Request) {
	listings, err := h.productService.GetAllListings()
	if err != nil {
		utils.ErrorResponseWithCode(w, http.StatusInternalServerError, err.Error(), config.ErrorInternal)
		return
	}

	// Run in background — don't block the HTTP response
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
		defer cancel()

		scraped, failed := 0, 0
		for _, listing := range listings {
			s := h.scraperRegistry.GetScraper(listing.Platform)
			if s == nil {
				continue
			}

			product, err := s.ScrapeProduct(ctx, listing.URL)
			if err != nil {
				h.logger.Warn("Scrape failed", "url", listing.URL, "error", err.Error())
				failed++
				continue
			}

			if err := h.productService.SavePriceSnapshot(listing.ID, product); err != nil {
				failed++
				continue
			}

			h.productService.UpdateListingScraped(listing.ID)
			scraped++
		}

		h.logger.Info("Force scrape all completed", "scraped", scraped, "failed", failed)
	}()

	utils.SuccessResponse(w, http.StatusAccepted, map[string]interface{}{
		"message":  "Full scrape started in background",
		"listings": len(listings),
	})
}
