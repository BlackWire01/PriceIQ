package models

import "time"

type PriceSnapshot struct {
	ID          string    `json:"id"`
	ListingID   string    `json:"listing_id"`
	Price       float64   `json:"price"`
	MRP         float64   `json:"mrp,omitempty"`
	DiscountPct float64   `json:"discount_pct,omitempty"`
	InStock     bool      `json:"in_stock"`
	RecordedAt  time.Time `json:"recorded_at"`
}

type PriceHistoryResponse struct {
	ListingID string          `json:"listing_id"`
	Platform  string          `json:"platform"`
	Range     string          `json:"range"`
	MinPrice  float64         `json:"min_price"`
	MaxPrice  float64         `json:"max_price"`
	AvgPrice  float64         `json:"avg_price"`
	History   []PriceSnapshot `json:"history"`
}

type PricePrediction struct {
	ID             string    `json:"id"`
	ListingID      string    `json:"listing_id"`
	PredictedDate  string    `json:"predicted_date"`
	PredictedPrice float64   `json:"predicted_price"`
	ConfidenceLow  float64   `json:"confidence_low"`
	ConfidenceHigh float64   `json:"confidence_high"`
	ModelVersion   string    `json:"model_version"`
	CreatedAt      time.Time `json:"created_at"`
}

type ComparisonResponse struct {
	Product  Product           `json:"product"`
	Listings []ComparisonEntry `json:"listings"`
	BestDeal *ComparisonEntry  `json:"best_deal,omitempty"`
}

type ComparisonEntry struct {
	Platform     string   `json:"platform"`
	Price        float64  `json:"price"`
	MRP          float64  `json:"mrp,omitempty"`
	DiscountPct  float64  `json:"discount_pct,omitempty"`
	Seller       string   `json:"seller,omitempty"`
	URL          string   `json:"url"`
	AffiliateURL string   `json:"affiliate_url,omitempty"`
	InStock      bool     `json:"in_stock"`
	IsBestDeal   bool     `json:"is_best_deal"`
}
