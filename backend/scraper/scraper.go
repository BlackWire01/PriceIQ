package scraper

import (
	"context"

	"priceiq-backend/models"
)

// Scraper is the interface all platform scrapers implement
type Scraper interface {
	Platform() string
	ScrapeProduct(ctx context.Context, url string) (*models.ScrapedProduct, error)
	ScrapeReviews(ctx context.Context, url string, page int) ([]models.ScrapedReview, error)
}

// Registry holds all registered scrapers
type Registry struct {
	scrapers map[string]Scraper
}

func NewRegistry(httpClient *HTTPClient) *Registry {
	r := &Registry{scrapers: make(map[string]Scraper)}

	r.Register(&AmazonScraper{client: httpClient})
	r.Register(&FlipkartScraper{client: httpClient})
	r.Register(&SnapdealScraper{client: httpClient})
	r.Register(&MyntraScraper{client: httpClient})
	r.Register(&MeeshoScraper{client: httpClient})

	return r
}

func (r *Registry) Register(s Scraper) {
	r.scrapers[s.Platform()] = s
}

func (r *Registry) GetScraper(platform string) Scraper {
	return r.scrapers[platform]
}

func (r *Registry) AllPlatforms() []string {
	platforms := make([]string, 0, len(r.scrapers))
	for p := range r.scrapers {
		platforms = append(platforms, p)
	}
	return platforms
}
