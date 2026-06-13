package services

import (
	"database/sql"
	"fmt"

	"priceiq-backend/models"
)

type ProductService struct {
	db *sql.DB
}

func NewProductService(db *sql.DB) *ProductService {
	return &ProductService{db: db}
}

func (s *ProductService) DB() *sql.DB {
	return s.db
}

func (s *ProductService) CreateProduct(product *models.ScrapedProduct) (*models.Product, error) {
	var p models.Product
	err := s.db.QueryRow(`
		INSERT INTO products (name, category, brand, image_url)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, category, brand, COALESCE(image_url, ''), created_at, updated_at`,
		product.Name, product.Category, product.Brand, product.ImageURL).
		Scan(&p.ID, &p.Name, &p.Category, &p.Brand, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
	return &p, err
}

func (s *ProductService) GetProduct(id string) (*models.Product, error) {
	var p models.Product
	err := s.db.QueryRow(`
		SELECT id, name, category, brand, COALESCE(image_url, ''), created_at, updated_at
		FROM products WHERE id = $1`, id).
		Scan(&p.ID, &p.Name, &p.Category, &p.Brand, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}

	listings, err := s.GetListingsForProduct(id)
	if err == nil {
		p.Listings = listings
	}
	return &p, nil
}

func (s *ProductService) GetListingsForProduct(productID string) ([]models.PlatformListing, error) {
	rows, err := s.db.Query(`
		SELECT pl.id, pl.product_id, pl.platform, pl.url, COALESCE(pl.platform_pid, ''),
			   COALESCE(pl.seller, ''), COALESCE(pl.affiliate_url, ''), pl.is_available,
			   pl.last_scraped, pl.created_at,
			   (SELECT price FROM price_history WHERE listing_id = pl.id ORDER BY recorded_at DESC LIMIT 1) as current_price
		FROM platform_listings pl WHERE pl.product_id = $1
		ORDER BY pl.platform`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listings []models.PlatformListing
	for rows.Next() {
		var l models.PlatformListing
		var currentPrice sql.NullFloat64
		err := rows.Scan(&l.ID, &l.ProductID, &l.Platform, &l.URL, &l.PlatformPID,
			&l.Seller, &l.AffiliateURL, &l.IsAvailable, &l.LastScraped, &l.CreatedAt, &currentPrice)
		if err != nil {
			return nil, err
		}
		if currentPrice.Valid {
			l.CurrentPrice = &currentPrice.Float64
		}
		listings = append(listings, l)
	}
	return listings, nil
}

func (s *ProductService) CreateListing(productID string, scraped *models.ScrapedProduct) (*models.PlatformListing, error) {
	var l models.PlatformListing
	err := s.db.QueryRow(`
		INSERT INTO platform_listings (product_id, platform, url, platform_pid, seller)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (url) DO UPDATE SET last_scraped = NOW()
		RETURNING id, product_id, platform, url, COALESCE(platform_pid, ''), COALESCE(seller, ''),
				  COALESCE(affiliate_url, ''), is_available, last_scraped, created_at`,
		productID, scraped.Platform, scraped.URL, scraped.PlatformPID, scraped.Seller).
		Scan(&l.ID, &l.ProductID, &l.Platform, &l.URL, &l.PlatformPID,
			&l.Seller, &l.AffiliateURL, &l.IsAvailable, &l.LastScraped, &l.CreatedAt)
	return &l, err
}

func (s *ProductService) SavePriceSnapshot(listingID string, scraped *models.ScrapedProduct) error {
	_, err := s.db.Exec(`
		INSERT INTO price_history (listing_id, price, mrp, discount_pct, in_stock)
		VALUES ($1, $2, $3, $4, $5)`,
		listingID, scraped.Price, scraped.MRP, scraped.DiscountPct, scraped.InStock)
	return err
}

func (s *ProductService) FindListingByURL(url string) (*models.PlatformListing, error) {
	var l models.PlatformListing
	err := s.db.QueryRow(`
		SELECT id, product_id, platform, url, COALESCE(platform_pid, ''), COALESCE(seller, ''),
			   COALESCE(affiliate_url, ''), is_available, last_scraped, created_at
		FROM platform_listings WHERE url = $1`, url).
		Scan(&l.ID, &l.ProductID, &l.Platform, &l.URL, &l.PlatformPID,
			&l.Seller, &l.AffiliateURL, &l.IsAvailable, &l.LastScraped, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *ProductService) SearchProducts(query string, limit, offset int) ([]models.Product, int, error) {
	var total int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM products
		WHERE to_tsvector('english', name) @@ plainto_tsquery('english', $1)
		   OR LOWER(name) LIKE LOWER('%' || $1 || '%')`, query).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.db.Query(`
		SELECT id, name, category, brand, COALESCE(image_url, ''), created_at, updated_at
		FROM products
		WHERE to_tsvector('english', name) @@ plainto_tsquery('english', $1)
		   OR LOWER(name) LIKE LOWER('%' || $1 || '%')
		ORDER BY created_at DESC LIMIT $2 OFFSET $3`, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		rows.Scan(&p.ID, &p.Name, &p.Category, &p.Brand, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
		products = append(products, p)
	}
	return products, total, nil
}

func (s *ProductService) TrackProduct(userID, productID string) error {
	_, err := s.db.Exec(`
		INSERT INTO user_tracked_products (user_id, product_id)
		VALUES ($1, $2) ON CONFLICT DO NOTHING`, userID, productID)
	return err
}

func (s *ProductService) UntrackProduct(userID, productID string) error {
	result, err := s.db.Exec(`
		DELETE FROM user_tracked_products
		WHERE user_id = $1 AND product_id = $2`, userID, productID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("not tracking this product")
	}
	return nil
}

func (s *ProductService) GetTrackedProducts(userID string) ([]models.Product, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.category, p.brand, COALESCE(p.image_url, ''), p.created_at, p.updated_at
		FROM products p
		JOIN user_tracked_products utp ON utp.product_id = p.id
		WHERE utp.user_id = $1
		ORDER BY utp.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		rows.Scan(&p.ID, &p.Name, &p.Category, &p.Brand, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
		products = append(products, p)
	}
	return products, nil
}

func (s *ProductService) GetTrendingProducts(limit int) ([]models.Product, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.category, p.brand, COALESCE(p.image_url, ''), p.created_at, p.updated_at
		FROM products p
		JOIN user_tracked_products utp ON utp.product_id = p.id
		GROUP BY p.id, p.name, p.category, p.brand, p.image_url, p.created_at, p.updated_at
		ORDER BY COUNT(utp.user_id) DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		rows.Scan(&p.ID, &p.Name, &p.Category, &p.Brand, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
		products = append(products, p)
	}
	return products, nil
}

func (s *ProductService) GetAllListings() ([]models.PlatformListing, error) {
	rows, err := s.db.Query(`
		SELECT id, product_id, platform, url, COALESCE(platform_pid, ''), COALESCE(seller, ''),
			   COALESCE(affiliate_url, ''), is_available, last_scraped, created_at
		FROM platform_listings WHERE is_available = true
		ORDER BY last_scraped ASC NULLS FIRST`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var listings []models.PlatformListing
	for rows.Next() {
		var l models.PlatformListing
		rows.Scan(&l.ID, &l.ProductID, &l.Platform, &l.URL, &l.PlatformPID,
			&l.Seller, &l.AffiliateURL, &l.IsAvailable, &l.LastScraped, &l.CreatedAt)
		listings = append(listings, l)
	}
	return listings, nil
}

func (s *ProductService) UpdateListingScraped(listingID string) error {
	_, err := s.db.Exec(`UPDATE platform_listings SET last_scraped = NOW() WHERE id = $1`, listingID)
	return err
}
