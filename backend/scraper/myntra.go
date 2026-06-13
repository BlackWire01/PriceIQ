package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"priceiq-backend/models"
)

type MyntraScraper struct {
	client *HTTPClient
}

func (s *MyntraScraper) Platform() string { return "myntra" }

func (s *MyntraScraper) ScrapeProduct(ctx context.Context, url string) (*models.ScrapedProduct, error) {
	body, err := s.client.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("myntra scrape failed: %w", err)
	}

	html := string(body)

	product := &models.ScrapedProduct{
		Platform: "myntra",
		URL:      url,
		InStock:  true,
	}

	// Myntra embeds product data in a window.__myx variable
	pdpRegex := regexp.MustCompile(`"pdpData"\s*:\s*(\{[^}]*"name"[^}]*\})`)
	if matches := pdpRegex.FindStringSubmatch(html); len(matches) >= 2 {
		var pdp map[string]interface{}
		if err := json.Unmarshal([]byte(matches[1]), &pdp); err == nil {
			if name, ok := pdp["name"].(string); ok {
				product.Name = name
			}
			if brand, ok := pdp["brand"].(map[string]interface{}); ok {
				if bName, ok := brand["name"].(string); ok {
					product.Brand = bName
				}
			}
		}
	}

	// Fallback: try price data from script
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

	// Image from meta tag
	imgRegex := regexp.MustCompile(`"image"\s*:\s*"(https?://[^"]+)"`)
	if matches := imgRegex.FindStringSubmatch(html); len(matches) >= 2 {
		product.ImageURL = matches[1]
	}

	// Product ID from URL (last segment)
	parts := strings.Split(strings.TrimRight(url, "/"), "/")
	if len(parts) > 0 {
		product.PlatformPID = parts[len(parts)-1]
	}

	if product.Name == "" {
		// Try meta title
		titleRegex := regexp.MustCompile(`<title>([^<]+)</title>`)
		if matches := titleRegex.FindStringSubmatch(html); len(matches) >= 2 {
			product.Name = strings.TrimSpace(matches[1])
			product.Name = strings.TrimSuffix(product.Name, " - Buy Online")
		}
	}

	if product.Name == "" {
		return nil, fmt.Errorf("could not extract product name from Myntra page")
	}

	return product, nil
}

func (s *MyntraScraper) ScrapeReviews(ctx context.Context, url string, page int) ([]models.ScrapedReview, error) {
	// Myntra reviews are loaded via internal API, difficult to scrape
	return nil, fmt.Errorf("Myntra review scraping not yet implemented")
}
