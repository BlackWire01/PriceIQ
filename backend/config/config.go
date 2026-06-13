package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	// Supabase
	SupabaseURL        string
	SupabaseServiceKey string
	SupabaseAnonKey    string
	SupabaseJWTSecret  string
	SupabaseProjectURL string

	// Server
	Port     string
	LogLevel string

	// ML Service
	MLServiceURL string

	// Notifications
	ResendAPIKey          string
	FCMServiceAccountFile string
	FCMServiceAccountJSON string

	// Scraping
	ProxyURL     string
	ScrapeDelay  int // milliseconds

	// Affiliate
	AmazonAssociateTag string
	FlipkartAffiliateID string
}

func Load() (*Config, error) {
	godotenv.Load()

	cfg := &Config{
		SupabaseURL:         getEnv("SUPABASE_URL", ""),
		SupabaseServiceKey:  getEnv("SUPABASE_SERVICE_KEY", ""),
		SupabaseAnonKey:     getEnv("SUPABASE_ANON_KEY", ""),
		SupabaseJWTSecret:   getEnv("SUPABASE_JWT_SECRET", ""),
		SupabaseProjectURL:  getEnv("SUPABASE_PROJECT_URL", ""),
		Port:                getEnv("API_PORT", "8080"),
		LogLevel:            getEnv("LOG_LEVEL", "info"),
		MLServiceURL:        getEnv("ML_SERVICE_URL", "http://localhost:5002"),
		ResendAPIKey:        getEnv("RESEND_API_KEY", ""),
		FCMServiceAccountFile: getEnv("FCM_SERVICE_ACCOUNT_FILE", ""),
		FCMServiceAccountJSON: getEnv("FCM_SERVICE_ACCOUNT_JSON", ""),
		ProxyURL:            getEnv("PROXY_URL", ""),
		ScrapeDelay:         getEnvAsInt("SCRAPE_DELAY_MS", 3000),
		AmazonAssociateTag:  getEnv("AMAZON_ASSOCIATE_TAG", ""),
		FlipkartAffiliateID: getEnv("FLIPKART_AFFILIATE_ID", ""),
	}

	if cfg.SupabaseURL == "" {
		return nil, fmt.Errorf("SUPABASE_URL is required")
	}
	if cfg.SupabaseServiceKey == "" {
		return nil, fmt.Errorf("SUPABASE_SERVICE_KEY is required")
	}
	if cfg.SupabaseJWTSecret == "" {
		return nil, fmt.Errorf("SUPABASE_JWT_SECRET is required")
	}
	if cfg.SupabaseProjectURL == "" {
		return nil, fmt.Errorf("SUPABASE_PROJECT_URL is required")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
