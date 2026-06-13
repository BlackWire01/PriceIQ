package scraper

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"priceiq-backend/models"

	"github.com/PuerkitoBio/goquery"
)

type AmazonScraper struct {
	client *HTTPClient
}

func (s *AmazonScraper) Platform() string { return "amazon" }

func (s *AmazonScraper) ScrapeProduct(ctx context.Context, url string) (*models.ScrapedProduct, error) {
	body, err := s.client.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("amazon scrape failed: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	product := &models.ScrapedProduct{
		Platform: "amazon",
		URL:      url,
		InStock:  true,
	}

	// Product name
	product.Name = strings.TrimSpace(doc.Find("#productTitle").Text())
	if product.Name == "" {
		product.Name = strings.TrimSpace(doc.Find("h1.a-size-large span").First().Text())
	}

	// Brand
	product.Brand = strings.TrimSpace(doc.Find("#bylineInfo").Text())
	product.Brand = strings.TrimPrefix(product.Brand, "Visit the ")
	product.Brand = strings.TrimPrefix(product.Brand, "Brand: ")
	product.Brand = strings.TrimSuffix(product.Brand, " Store")

	// Price
	priceStr := doc.Find(".a-price .a-offscreen").First().Text()
	product.Price = parseIndianPrice(priceStr)

	// MRP
	mrpStr := doc.Find(".a-price.a-text-price .a-offscreen").First().Text()
	product.MRP = parseIndianPrice(mrpStr)

	// Discount
	if product.MRP > 0 && product.Price > 0 {
		product.DiscountPct = ((product.MRP - product.Price) / product.MRP) * 100
	}

	// Image
	product.ImageURL, _ = doc.Find("#landingImage, #imgBlkFront").Attr("src")

	// Seller
	product.Seller = strings.TrimSpace(doc.Find("#sellerProfileTriggerId").Text())

	// ASIN
	asinRegex := regexp.MustCompile(`/(?:dp|gp/product)/([A-Z0-9]{10})`)
	if matches := asinRegex.FindStringSubmatch(url); len(matches) >= 2 {
		product.PlatformPID = matches[1]
	}

	// Availability
	availability := strings.ToLower(strings.TrimSpace(doc.Find("#availability span").Text()))
	if strings.Contains(availability, "unavailable") || strings.Contains(availability, "out of stock") {
		product.InStock = false
	}

	if product.Name == "" {
		return nil, fmt.Errorf("could not extract product name from Amazon page")
	}

	return product, nil
}

func (s *AmazonScraper) ScrapeReviews(ctx context.Context, url string, page int) ([]models.ScrapedReview, error) {
	// Convert product URL to reviews URL
	asinRegex := regexp.MustCompile(`/(?:dp|gp/product)/([A-Z0-9]{10})`)
	matches := asinRegex.FindStringSubmatch(url)
	if len(matches) < 2 {
		return nil, fmt.Errorf("could not extract ASIN")
	}

	reviewsURL := fmt.Sprintf("https://www.amazon.in/product-reviews/%s/ref=cm_cr_dp_d_show_all_btm?pageNumber=%d", matches[1], page)

	body, err := s.client.Get(ctx, reviewsURL)
	if err != nil {
		return nil, err
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, err
	}

	var reviews []models.ScrapedReview
	doc.Find("[data-hook='review']").Each(func(i int, sel *goquery.Selection) {
		review := models.ScrapedReview{}
		review.ReviewerName = strings.TrimSpace(sel.Find(".a-profile-name").Text())
		review.Text = strings.TrimSpace(sel.Find("[data-hook='review-body'] span").Text())

		ratingStr := sel.Find("[data-hook='review-star-rating'] span").Text()
		if parts := strings.Fields(ratingStr); len(parts) > 0 {
			review.Rating, _ = strconv.ParseFloat(parts[0], 64)
		}

		review.VerifiedPurchase = sel.Find("[data-hook='avp-badge']").Length() > 0
		review.ReviewDate = strings.TrimSpace(sel.Find("[data-hook='review-date']").Text())

		helpfulText := sel.Find("[data-hook='helpful-vote-statement']").Text()
		if parts := strings.Fields(helpfulText); len(parts) > 0 {
			review.HelpfulVotes, _ = strconv.Atoi(strings.Replace(parts[0], ",", "", -1))
		}

		if review.Text != "" {
			reviews = append(reviews, review)
		}
	})

	return reviews, nil
}

func parseIndianPrice(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "₹", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.ReplaceAll(s, " ", "")
	price, _ := strconv.ParseFloat(s, 64)
	return price
}
