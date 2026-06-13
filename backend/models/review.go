package models

import "time"

type Review struct {
	ID               string     `json:"id"`
	ListingID        string     `json:"listing_id"`
	ReviewerName     string     `json:"reviewer_name,omitempty"`
	Text             string     `json:"text"`
	Rating           float64    `json:"rating"`
	VerifiedPurchase bool       `json:"verified_purchase"`
	HelpfulVotes     int        `json:"helpful_votes"`
	ReviewDate       *string    `json:"review_date,omitempty"`
	IsFake           *bool      `json:"is_fake,omitempty"`
	FakeConfidence   *float64   `json:"fake_confidence,omitempty"`
	ClassifiedAt     *time.Time `json:"classified_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type ReviewAnalysis struct {
	ListingID      string  `json:"listing_id"`
	TotalReviews   int     `json:"total_reviews"`
	GenuineCount   int     `json:"genuine_count"`
	FakeCount      int     `json:"fake_count"`
	UnclassifiedCount int  `json:"unclassified_count"`
	AverageRating  float64 `json:"average_rating"`
	GenuineAvgRating float64 `json:"genuine_avg_rating"`
	FakePercentage float64 `json:"fake_percentage"`
}

type ClassifyRequest struct {
	Reviews []ReviewForClassification `json:"reviews"`
}

type ReviewForClassification struct {
	ID               string  `json:"id"`
	Text             string  `json:"text"`
	Rating           float64 `json:"rating"`
	VerifiedPurchase bool    `json:"verified_purchase"`
	HelpfulVotes     int     `json:"helpful_votes"`
	ReviewDate       string  `json:"review_date,omitempty"`
}

type ClassificationResult struct {
	ReviewID       string  `json:"review_id"`
	IsFake         bool    `json:"is_fake"`
	FakeConfidence float64 `json:"fake_confidence"`
}
