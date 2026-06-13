package services

import (
	"database/sql"

	"priceiq-backend/models"
)

type ComparisonService struct {
	db *sql.DB
}

func NewComparisonService(db *sql.DB) *ComparisonService {
	return &ComparisonService{db: db}
}

func (s *ComparisonService) CompareProduct(productID string) (*models.ComparisonResponse, error) {
	// Get product
	var product models.Product
	err := s.db.QueryRow(`
		SELECT id, name, category, brand, COALESCE(image_url, ''), created_at, updated_at
		FROM products WHERE id = $1`, productID).
		Scan(&product.ID, &product.Name, &product.Category, &product.Brand,
			&product.ImageURL, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return nil, err
	}

	// Get latest price for each listing
	rows, err := s.db.Query(`
		SELECT DISTINCT ON (pl.id)
			pl.platform, ph.price, COALESCE(ph.mrp, 0), COALESCE(ph.discount_pct, 0),
			COALESCE(pl.seller, ''), pl.url, COALESCE(pl.affiliate_url, ''), ph.in_stock
		FROM platform_listings pl
		JOIN price_history ph ON ph.listing_id = pl.id
		WHERE pl.product_id = $1 AND pl.is_available = true
		ORDER BY pl.id, ph.recorded_at DESC`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []models.ComparisonEntry
	var bestIdx int
	bestPrice := float64(999999999)

	for rows.Next() {
		var e models.ComparisonEntry
		rows.Scan(&e.Platform, &e.Price, &e.MRP, &e.DiscountPct,
			&e.Seller, &e.URL, &e.AffiliateURL, &e.InStock)

		if e.InStock && e.Price < bestPrice {
			bestPrice = e.Price
			bestIdx = len(entries)
		}
		entries = append(entries, e)
	}

	var bestDeal *models.ComparisonEntry
	if len(entries) > 0 {
		entries[bestIdx].IsBestDeal = true
		bestDeal = &entries[bestIdx]
	}

	return &models.ComparisonResponse{
		Product:  product,
		Listings: entries,
		BestDeal: bestDeal,
	}, nil
}
