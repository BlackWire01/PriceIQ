package config

import "time"

const (
	// API
	APIPrefix = "/api"

	// Platforms
	PlatformAmazon   = "amazon"
	PlatformFlipkart = "flipkart"
	PlatformMeesho   = "meesho"
	PlatformMyntra   = "myntra"
	PlatformSnapdeal = "snapdeal"

	// Cache TTL
	PriceCacheTTL  = 2 * time.Hour
	SearchCacheTTL = 30 * time.Minute

	// Scraping
	MaxRetries       = 3
	DefaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

	// Rate Limiting
	RequestsPerSecond = 10
	BurstSize         = 20

	// Pagination
	DefaultPageSize = 20
	MaxPageSize     = 100

	// ML
	FakeReviewThreshold = 0.6
	MatchConfidence     = 0.75

	// Error Codes
	ErrorValidation     = "VALIDATION_ERROR"
	ErrorAuthentication = "AUTHENTICATION_ERROR"
	ErrorAuthorization  = "AUTHORIZATION_ERROR"
	ErrorNotFound       = "NOT_FOUND"
	ErrorInternal       = "INTERNAL_ERROR"
	ErrorRateLimit      = "RATE_LIMIT_EXCEEDED"
	ErrorScraping       = "SCRAPING_ERROR"
)
