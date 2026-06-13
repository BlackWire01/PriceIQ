package services

import (
	"database/sql"
	"fmt"
	"time"

	"priceiq-backend/models"
)

type PriceService struct {
	db *sql.DB
}

func NewPriceService(db *sql.DB) *PriceService {
	return &PriceService{db: db}
}

func (s *PriceService) GetPriceHistory(listingID, rangeStr string) (*models.PriceHistoryResponse, error) {
	duration, err := parseRange(rangeStr)
	if err != nil {
		return nil, err
	}

	since := time.Now().Add(-duration)

	// Get platform info
	var platform string
	s.db.QueryRow(`SELECT platform FROM platform_listings WHERE id = $1`, listingID).Scan(&platform)

	rows, err := s.db.Query(`
		SELECT id, listing_id, price, COALESCE(mrp, 0), COALESCE(discount_pct, 0), in_stock, recorded_at
		FROM price_history
		WHERE listing_id = $1 AND recorded_at >= $2
		ORDER BY recorded_at ASC`, listingID, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []models.PriceSnapshot
	var minPrice, maxPrice, totalPrice float64
	minPrice = 999999999

	for rows.Next() {
		var p models.PriceSnapshot
		rows.Scan(&p.ID, &p.ListingID, &p.Price, &p.MRP, &p.DiscountPct, &p.InStock, &p.RecordedAt)
		history = append(history, p)

		if p.Price < minPrice {
			minPrice = p.Price
		}
		if p.Price > maxPrice {
			maxPrice = p.Price
		}
		totalPrice += p.Price
	}

	avgPrice := float64(0)
	if len(history) > 0 {
		avgPrice = totalPrice / float64(len(history))
	}
	if minPrice == 999999999 {
		minPrice = 0
	}

	return &models.PriceHistoryResponse{
		ListingID: listingID,
		Platform:  platform,
		Range:     rangeStr,
		MinPrice:  minPrice,
		MaxPrice:  maxPrice,
		AvgPrice:  avgPrice,
		History:   history,
	}, nil
}

func (s *PriceService) GetPredictions(listingID string) ([]models.PricePrediction, error) {
	rows, err := s.db.Query(`
		SELECT id, listing_id, predicted_date, predicted_price,
			   COALESCE(confidence_low, 0), COALESCE(confidence_high, 0),
			   COALESCE(model_version, ''), created_at
		FROM price_predictions
		WHERE listing_id = $1 AND predicted_date >= CURRENT_DATE
		ORDER BY predicted_date ASC`, listingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var predictions []models.PricePrediction
	for rows.Next() {
		var p models.PricePrediction
		rows.Scan(&p.ID, &p.ListingID, &p.PredictedDate, &p.PredictedPrice,
			&p.ConfidenceLow, &p.ConfidenceHigh, &p.ModelVersion, &p.CreatedAt)
		predictions = append(predictions, p)
	}
	return predictions, nil
}

func parseRange(r string) (time.Duration, error) {
	switch r {
	case "7d":
		return 7 * 24 * time.Hour, nil
	case "30d", "":
		return 30 * 24 * time.Hour, nil
	case "90d":
		return 90 * 24 * time.Hour, nil
	case "180d":
		return 180 * 24 * time.Hour, nil
	case "1y":
		return 365 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("invalid range: %s (use 7d, 30d, 90d, 180d, 1y)", r)
	}
}
