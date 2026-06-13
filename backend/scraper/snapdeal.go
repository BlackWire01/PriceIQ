package scraper

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"priceiq-backend/models"

	"github.com/PuerkitoBio/goquery"
)

type SnapdealScraper struct {
	client *HTTPClient
}

func (s *SnapdealScraper) Platform() string { return "snapdeal" }

func (s *SnapdealScraper) ScrapeProduct(ctx context.Context, url string) (*models.ScrapedProduct, error) {
	body, err := s.client.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("snapdeal scrape failed: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	product := &models.ScrapedProduct{
		Platform: "snapdeal",
		URL:      url,
		InStock:  true,
	}

	product.Name = strings.TrimSpace(doc.Find("h1.pdp-e-i-head").Text())
	product.Brand = strings.TrimSpace(doc.Find(".pdp-e-i-brand a").Text())

	priceStr := doc.Find(".pdp-final-price .payBlkBig").Text()
	product.Price = parseIndianPrice(priceStr)

	mrpStr := doc.Find(".pdpCutPrice").Text()
	product.MRP = parseIndianPrice(mrpStr)

	if product.MRP > 0 && product.Price > 0 {
		product.DiscountPct = ((product.MRP - product.Price) / product.MRP) * 100
	}

	product.ImageURL, _ = doc.Find(".cloudzoom, .product-img img").Attr("src")

	// Extract product ID from URL
	pidRegex := regexp.MustCompile(`/product/[^/]+/(\d+)`)
	if matches := pidRegex.FindStringSubmatch(url); len(matches) >= 2 {
		product.PlatformPID = matches[1]
	}

	// Check stock
	if doc.Find(".out-of-stock, .soldOut").Length() > 0 {
		product.InStock = false
	}

	if product.Name == "" {
		return nil, fmt.Errorf("could not extract product name from Snapdeal page")
	}

	return product, nil
}

func (s *SnapdealScraper) ScrapeReviews(ctx context.Context, url string, page int) ([]models.ScrapedReview, error) {
	body, err := s.client.Get(ctx, url)
	if err != nil {
		return nil, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}

	var reviews []models.ScrapedReview
	doc.Find(".user-review").Each(func(i int, sel *goquery.Selection) {
		review := models.ScrapedReview{}
		review.ReviewerName = strings.TrimSpace(sel.Find(".head .name").Text())
		review.Text = strings.TrimSpace(sel.Find(".user-review-body p").Text())

		ratingStr, _ := sel.Find(".filled-stars").Attr("style")
		if strings.Contains(ratingStr, "100%") {
			review.Rating = 5
		} else if strings.Contains(ratingStr, "80%") {
			review.Rating = 4
		} else if strings.Contains(ratingStr, "60%") {
			review.Rating = 3
		} else if strings.Contains(ratingStr, "40%") {
			review.Rating = 2
		} else {
			review.Rating = 1
		}

		if review.Text != "" {
			reviews = append(reviews, review)
		}
	})

	return reviews, nil
}
