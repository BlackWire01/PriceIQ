package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"priceiq-backend/models"
)

type MeeshoScraper struct {
	client *HTTPClient
}

func (s *MeeshoScraper) Platform() string { return "meesho" }

func (s *MeeshoScraper) ScrapeProduct(ctx context.Context, url string) (*models.ScrapedProduct, error) {
	// Meesho is an SPA - try parsing embedded JSON from page source
	body, err := s.client.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("meesho scrape failed: %w", err)
	}

	html := string(body)

	product := &models.ScrapedProduct{
		Platform: "meesho",
		URL:      url,
		InStock:  true,
	}

	// Try to find __NEXT_DATA__ or similar embedded JSON
	nextDataRegex := regexp.MustCompile(`<script id="__NEXT_DATA__"[^>]*>([^<]+)</script>`)
	if matches := nextDataRegex.FindStringSubmatch(html); len(matches) >= 2 {
		var nextData map[string]interface{}
		if err := json.Unmarshal([]byte(matches[1]), &nextData); err == nil {
			product = extractMeeshoFromNextData(nextData, url)
			if product != nil && product.Name != "" {
				return product, nil
			}
		}
	}

	// Fallback: regex on page source
	product = &models.ScrapedProduct{
		Platform: "meesho",
		URL:      url,
		InStock:  true,
	}

	titleRegex := regexp.MustCompile(`<title>([^<]+)</title>`)
	if matches := titleRegex.FindStringSubmatch(html); len(matches) >= 2 {
		product.Name = strings.TrimSpace(matches[1])
		product.Name = strings.Split(product.Name, "|")[0]
		product.Name = strings.TrimSpace(product.Name)
	}

	priceRegex := regexp.MustCompile(`"price"\s*:\s*(\d+)`)
	if matches := priceRegex.FindStringSubmatch(html); len(matches) >= 2 {
		product.Price = parseIndianPrice(matches[1])
	}

	mrpRegex := regexp.MustCompile(`"mrp"\s*:\s*(\d+)`)
	if matches := mrpRegex.FindStringSubmatch(html); len(matches) >= 2 {
		product.MRP = parseIndianPrice(matches[1])
	}

	if product.MRP > 0 && product.Price > 0 {
		product.DiscountPct = ((product.MRP - product.Price) / product.MRP) * 100
	}

	// Product ID from URL
	pidRegex := regexp.MustCompile(`/p/([a-zA-Z0-9]+)`)
	if matches := pidRegex.FindStringSubmatch(url); len(matches) >= 2 {
		product.PlatformPID = matches[1]
	}

	if product.Name == "" {
		return nil, fmt.Errorf("could not extract product name from Meesho page")
	}

	return product, nil
}

func (s *MeeshoScraper) ScrapeReviews(ctx context.Context, url string, page int) ([]models.ScrapedReview, error) {
	return nil, fmt.Errorf("Meesho review scraping not yet implemented")
}

func extractMeeshoFromNextData(data map[string]interface{}, url string) *models.ScrapedProduct {
	product := &models.ScrapedProduct{
		Platform: "meesho",
		URL:      url,
		InStock:  true,
	}

	// Navigate the __NEXT_DATA__ structure
	props, ok := data["props"].(map[string]interface{})
	if !ok {
		return nil
	}
	pageProps, ok := props["pageProps"].(map[string]interface{})
	if !ok {
		return nil
	}

	if productData, ok := pageProps["productData"].(map[string]interface{}); ok {
		if name, ok := productData["name"].(string); ok {
			product.Name = name
		}
		if price, ok := productData["price"].(float64); ok {
			product.Price = price
		}
		if mrp, ok := productData["mrp"].(float64); ok {
			product.MRP = mrp
		}
		if images, ok := productData["images"].([]interface{}); ok && len(images) > 0 {
			if img, ok := images[0].(string); ok {
				product.ImageURL = img
			}
		}
	}

	if product.MRP > 0 && product.Price > 0 {
		product.DiscountPct = ((product.MRP - product.Price) / product.MRP) * 100
	}

	return product
}
