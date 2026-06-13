package services

import (
	"database/sql"
	"time"

	"priceiq-backend/models"
)

type ReviewService struct {
	db *sql.DB
}

func NewReviewService(db *sql.DB) *ReviewService {
	return &ReviewService{db: db}
}

func (s *ReviewService) GetReviews(listingID string, genuineOnly bool) ([]models.Review, error) {
	query := `
		SELECT id, listing_id, COALESCE(reviewer_name, ''), text, COALESCE(rating, 0),
			   verified_purchase, helpful_votes, review_date, is_fake, fake_confidence,
			   classified_at, created_at
		FROM reviews WHERE listing_id = $1`

	if genuineOnly {
		query += ` AND (is_fake = false OR is_fake IS NULL)`
	}
	query += ` ORDER BY created_at DESC`

	rows, err := s.db.Query(query, listingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []models.Review
	for rows.Next() {
		var r models.Review
		rows.Scan(&r.ID, &r.ListingID, &r.ReviewerName, &r.Text, &r.Rating,
			&r.VerifiedPurchase, &r.HelpfulVotes, &r.ReviewDate, &r.IsFake,
			&r.FakeConfidence, &r.ClassifiedAt, &r.CreatedAt)
		reviews = append(reviews, r)
	}
	return reviews, nil
}

func (s *ReviewService) GetReviewAnalysis(listingID string) (*models.ReviewAnalysis, error) {
	analysis := &models.ReviewAnalysis{ListingID: listingID}

	s.db.QueryRow(`SELECT COUNT(*) FROM reviews WHERE listing_id = $1`, listingID).
		Scan(&analysis.TotalReviews)

	s.db.QueryRow(`SELECT COUNT(*) FROM reviews WHERE listing_id = $1 AND is_fake = false`, listingID).
		Scan(&analysis.GenuineCount)

	s.db.QueryRow(`SELECT COUNT(*) FROM reviews WHERE listing_id = $1 AND is_fake = true`, listingID).
		Scan(&analysis.FakeCount)

	s.db.QueryRow(`SELECT COUNT(*) FROM reviews WHERE listing_id = $1 AND is_fake IS NULL`, listingID).
		Scan(&analysis.UnclassifiedCount)

	s.db.QueryRow(`SELECT COALESCE(AVG(rating), 0) FROM reviews WHERE listing_id = $1`, listingID).
		Scan(&analysis.AverageRating)

	s.db.QueryRow(`SELECT COALESCE(AVG(rating), 0) FROM reviews WHERE listing_id = $1 AND is_fake = false`, listingID).
		Scan(&analysis.GenuineAvgRating)

	if analysis.TotalReviews > 0 {
		analysis.FakePercentage = float64(analysis.FakeCount) / float64(analysis.TotalReviews) * 100
	}

	return analysis, nil
}

func (s *ReviewService) SaveReviews(listingID string, reviews []models.ScrapedReview) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO reviews (listing_id, reviewer_name, text, rating, verified_purchase, helpful_votes, review_date)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT DO NOTHING`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, r := range reviews {
		stmt.Exec(listingID, r.ReviewerName, r.Text, r.Rating,
			r.VerifiedPurchase, r.HelpfulVotes, r.ReviewDate)
	}

	return tx.Commit()
}

func (s *ReviewService) GetUnclassifiedReviews(limit int) ([]models.Review, error) {
	rows, err := s.db.Query(`
		SELECT id, listing_id, COALESCE(reviewer_name, ''), text, COALESCE(rating, 0),
			   verified_purchase, helpful_votes, review_date, is_fake, fake_confidence,
			   classified_at, created_at
		FROM reviews WHERE is_fake IS NULL
		ORDER BY created_at ASC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []models.Review
	for rows.Next() {
		var r models.Review
		rows.Scan(&r.ID, &r.ListingID, &r.ReviewerName, &r.Text, &r.Rating,
			&r.VerifiedPurchase, &r.HelpfulVotes, &r.ReviewDate, &r.IsFake,
			&r.FakeConfidence, &r.ClassifiedAt, &r.CreatedAt)
		reviews = append(reviews, r)
	}
	return reviews, nil
}

func (s *ReviewService) UpdateClassification(reviewID string, isFake bool, confidence float64) error {
	_, err := s.db.Exec(`
		UPDATE reviews SET is_fake = $1, fake_confidence = $2, classified_at = $3
		WHERE id = $4`, isFake, confidence, time.Now(), reviewID)
	return err
}
