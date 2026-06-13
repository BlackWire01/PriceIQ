package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"priceiq-backend/models"

	"github.com/PuerkitoBio/goquery"
)

type FlipkartScraper struct {
	client *HTTPClient
}

func (s *FlipkartScraper) Platform() string { return "flipkart" }

func (s *FlipkartScraper) ScrapeProduct(ctx context.Context, url string) (*models.ScrapedProduct, error) {
	body, err := s.client.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("flipkart scrape failed: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	product := &models.ScrapedProduct{
		Platform: "flipkart",
		URL:      url,
		InStock:  true,
	}

	// Try LD+JSON first
	doc.Find(`script[type="application/ld+json"]`).Each(func(i int, sel *goquery.Selection) {
		var ld map[string]interface{}
		if err := json.Unmarshal([]byte(sel.Text()), &ld); err == nil {
			if ldType, ok := ld["@type"].(string); ok && ldType == "Product" {
				if name, ok := ld["name"].(string); ok {
					product.Name = name
				}
				if brand, ok := ld["brand"].(map[string]interface{}); ok {
					if bName, ok := brand["name"].(string); ok {
						product.Brand = bName
					}
				}
				if image, ok := ld["image"].(string); ok {
					product.ImageURL = image
				}
				if offers, ok := ld["offers"].(map[string]interface{}); ok {
					if price, ok := offers["price"].(float64); ok {
						product.Price = price
					}
					if priceStr, ok := offers["price"].(string); ok {
						product.Price = parseIndianPrice(priceStr)
					}
				}
			}
		}
	})

	// Fallback to HTML parsing
	if product.Name == "" {
		product.Name = strings.TrimSpace(doc.Find("span.VU-ZEz, h1.yhB1nd span").First().Text())
	}

	if product.Price == 0 {
		priceStr := doc.Find("div.Nx9bqj.CxhGGd, div._30jeq3._16Jk6d").First().Text()
		product.Price = parseIndianPrice(priceStr)
	}

	// MRP
	mrpStr := doc.Find("div.yRaY8j.A6\\+E6v, div._3I9_wc._2p6lqe").First().Text()
	product.MRP = parseIndianPrice(mrpStr)

	if product.MRP > 0 && product.Price > 0 {
		product.DiscountPct = ((product.MRP - product.Price) / product.MRP) * 100
	}

	// Seller
	product.Seller = strings.TrimSpace(doc.Find("div._1RLviB span span, #sellerName span").First().Text())

	// Platform PID from URL
	pidIdx := strings.Index(url, "/p/")
	if pidIdx != -1 {
		pid := url[pidIdx+3:]
		if qIdx := strings.Index(pid, "?"); qIdx != -1 {
			pid = pid[:qIdx]
		}
		product.PlatformPID = pid
	}

	if product.Name == "" {
		return nil, fmt.Errorf("could not extract product name from Flipkart page")
	}

	return product, nil
}

func (s *FlipkartScraper) ScrapeReviews(ctx context.Context, url string, page int) ([]models.ScrapedReview, error) {
	body, err := s.client.Get(ctx, url)
	if err != nil {
		return nil, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}

	var reviews []models.ScrapedReview
	doc.Find("div.col.EPCmJX, div._27M-vq").Each(func(i int, sel *goquery.Selection) {
		review := models.ScrapedReview{}
		review.ReviewerName = strings.TrimSpace(sel.Find("p._2NsDsF, p._2sc7ZR").Text())
		review.Text = strings.TrimSpace(sel.Find("div.ZmyHeo, div.t-ZTKy").Text())

		ratingStr := sel.Find("div.XQDdHH, div._3LWZlK").First().Text()
		review.Rating = parseIndianPrice(ratingStr)

		review.VerifiedPurchase = sel.Find("p.MztJPv span:contains('Certified')").Length() > 0

		if review.Text != "" {
			reviews = append(reviews, review)
		}
	})

	return reviews, nil
}
