package models

import "time"

type Product struct {
	ID        string             `json:"id"`
	Name      string             `json:"name"`
	Category  string             `json:"category,omitempty"`
	Brand     string             `json:"brand,omitempty"`
	ImageURL  string             `json:"image_url,omitempty"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Listings  []PlatformListing  `json:"listings,omitempty"`
}

type PlatformListing struct {
	ID           string     `json:"id"`
	ProductID    string     `json:"product_id"`
	Platform     string     `json:"platform"`
	URL          string     `json:"url"`
	PlatformPID  string     `json:"platform_pid,omitempty"`
	Seller       string     `json:"seller,omitempty"`
	AffiliateURL string     `json:"affiliate_url,omitempty"`
	IsAvailable  bool       `json:"is_available"`
	LastScraped  *time.Time `json:"last_scraped,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	CurrentPrice *float64   `json:"current_price,omitempty"`
}

type TrackProductRequest struct {
	URL string `json:"url" validate:"required,url"`
}

type TrackMultipleRequest struct {
	URLs []string `json:"urls" validate:"required,min=1,dive,url"`
}

type ScrapedProduct struct {
	Name        string  `json:"name"`
	Brand       string  `json:"brand,omitempty"`
	Category    string  `json:"category,omitempty"`
	ImageURL    string  `json:"image_url,omitempty"`
	Price       float64 `json:"price"`
	MRP         float64 `json:"mrp,omitempty"`
	DiscountPct float64 `json:"discount_pct,omitempty"`
	Seller      string  `json:"seller,omitempty"`
	InStock     bool    `json:"in_stock"`
	Platform    string  `json:"platform"`
	PlatformPID string  `json:"platform_pid"`
	URL         string  `json:"url"`
}

type ScrapedReview struct {
	ReviewerName     string  `json:"reviewer_name"`
	Text             string  `json:"text"`
	Rating           float64 `json:"rating"`
	VerifiedPurchase bool    `json:"verified_purchase"`
	HelpfulVotes     int     `json:"helpful_votes"`
	ReviewDate       string  `json:"review_date"`
}
