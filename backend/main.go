package main

import (
	"log"
	"net/http"
	"time"

	"priceiq-backend/config"
	"priceiq-backend/db"
	"priceiq-backend/handlers"
	"priceiq-backend/middleware"
	"priceiq-backend/scheduler"
	"priceiq-backend/scraper"
	"priceiq-backend/services"
	"priceiq-backend/utils"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	// Load config
	godotenv.Load()
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Logger
	logger := utils.NewLogger(cfg.LogLevel)
	logger.Info("Starting PriceIQ Backend", "port", cfg.Port)

	// Database
	supabaseClient, err := db.NewSupabaseClient(cfg.SupabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to Supabase: %v", err)
	}
	defer supabaseClient.Close()
	dbConn := supabaseClient.DB()

	// Core dependencies
	validator := utils.NewValidator()
	mlClient := services.NewMLClient(cfg.MLServiceURL)
	httpClient := scraper.NewHTTPClient(cfg.ProxyURL, cfg.ScrapeDelay)
	scraperRegistry := scraper.NewRegistry(httpClient)

	// Services
	authService := services.NewAuthService(dbConn, cfg.SupabaseProjectURL, cfg.SupabaseAnonKey)
	productService := services.NewProductService(dbConn)
	comparisonService := services.NewComparisonService(dbConn)
	priceService := services.NewPriceService(dbConn)
	alertService := services.NewAlertService(dbConn)
	reviewService := services.NewReviewService(dbConn)
	notificationService := services.NewNotificationService(dbConn, cfg.ResendAPIKey, cfg.FCMServiceAccountFile, cfg.FCMServiceAccountJSON, logger)
	affiliateService := services.NewAffiliateService(cfg.AmazonAssociateTag, cfg.FlipkartAffiliateID)

	// Handlers
	healthHandler := handlers.NewHealthHandler(supabaseClient, mlClient)
	authHandler := handlers.NewAuthHandler(authService, validator)
	productHandler := handlers.NewProductHandler(productService, scraperRegistry, affiliateService, validator)
	comparisonHandler := handlers.NewComparisonHandler(comparisonService, productService, scraperRegistry)
	priceHandler := handlers.NewPriceHandler(priceService)
	alertHandler := handlers.NewAlertHandler(alertService, validator)
	reviewHandler := handlers.NewReviewHandler(reviewService, mlClient)
	adminHandler := handlers.NewAdminHandler(productService, scraperRegistry, logger)

	// Router
	router := mux.NewRouter()
	router.HandleFunc("/health", healthHandler.HealthCheck).Methods("GET", "OPTIONS")

	// Rate limiter
	rateLimiter := middleware.NewRateLimiter(
		float64(config.RequestsPerSecond),
		config.BurstSize,
	)
	go rateLimiter.CleanupLoop(10 * time.Minute)

	// ---- Public Auth Routes ----
	authRouter := router.PathPrefix("/api/auth").Subrouter()
	authRouter.HandleFunc("/signup", authHandler.Signup).Methods("POST", "OPTIONS")
	authRouter.HandleFunc("/login", authHandler.Login).Methods("POST", "OPTIONS")
	authRouter.HandleFunc("/refresh", authHandler.RefreshToken).Methods("POST", "OPTIONS")

	// ---- Protected Auth Routes ----
	authProtected := router.PathPrefix("/api/auth").Subrouter()
	authProtected.Use(middleware.Auth(cfg.SupabaseJWTSecret, cfg.SupabaseProjectURL))
	authProtected.HandleFunc("/logout", authHandler.Logout).Methods("POST", "OPTIONS")
	authProtected.HandleFunc("/me", authHandler.GetMe).Methods("GET", "OPTIONS")
	authProtected.HandleFunc("/me", authHandler.UpdateMe).Methods("PUT", "OPTIONS")

	// ---- Protected API Routes (registered BEFORE public to avoid wildcard conflicts) ----
	protectedAPI := router.PathPrefix("/api").Subrouter()
	protectedAPI.Use(middleware.Auth(cfg.SupabaseJWTSecret, cfg.SupabaseProjectURL))
	protectedAPI.Use(rateLimiter.Limit)

	// Products - specific routes first, wildcard last
	protectedAPI.HandleFunc("/products/track", productHandler.TrackProduct).Methods("POST", "OPTIONS")
	protectedAPI.HandleFunc("/products/me", productHandler.GetTrackedProducts).Methods("GET", "OPTIONS")
	protectedAPI.HandleFunc("/products/me/{id}", productHandler.UntrackProduct).Methods("DELETE", "OPTIONS")

	// Comparison - URL paste (specific before wildcard)
	protectedAPI.HandleFunc("/compare/url", comparisonHandler.CompareByURL).Methods("POST", "OPTIONS")

	// Alerts
	protectedAPI.HandleFunc("/alerts", alertHandler.CreateAlert).Methods("POST", "OPTIONS")
	protectedAPI.HandleFunc("/alerts", alertHandler.GetAlerts).Methods("GET", "OPTIONS")
	protectedAPI.HandleFunc("/alerts/{id}", alertHandler.UpdateAlert).Methods("PUT", "OPTIONS")
	protectedAPI.HandleFunc("/alerts/{id}", alertHandler.DeleteAlert).Methods("DELETE", "OPTIONS")

	// ---- Public API Routes ----
	publicAPI := router.PathPrefix("/api").Subrouter()
	publicAPI.Use(rateLimiter.Limit)

	// Products - specific routes BEFORE wildcard {id}
	publicAPI.HandleFunc("/products/search", productHandler.SearchProducts).Methods("GET", "OPTIONS")
	publicAPI.HandleFunc("/products/trending", productHandler.GetTrending).Methods("GET", "OPTIONS")
	publicAPI.HandleFunc("/products/{id}", productHandler.GetProduct).Methods("GET", "OPTIONS")
	publicAPI.HandleFunc("/products/{id}/listings", productHandler.GetListings).Methods("GET", "OPTIONS")

	// Comparison - specific before wildcard
	publicAPI.HandleFunc("/compare/{product_id}", comparisonHandler.CompareProduct).Methods("GET", "OPTIONS")

	// Price history
	publicAPI.HandleFunc("/prices/{listing_id}/history", priceHandler.GetPriceHistory).Methods("GET", "OPTIONS")
	publicAPI.HandleFunc("/prices/{listing_id}/predict", priceHandler.GetPredictions).Methods("GET", "OPTIONS")

	// Reviews
	publicAPI.HandleFunc("/reviews/{listing_id}", reviewHandler.GetReviews).Methods("GET", "OPTIONS")
	publicAPI.HandleFunc("/reviews/{listing_id}/analysis", reviewHandler.GetAnalysis).Methods("GET", "OPTIONS")

	// ---- Admin Routes ----
	adminAPI := router.PathPrefix("/api/admin").Subrouter()
	adminAPI.Use(middleware.Auth(cfg.SupabaseJWTSecret, cfg.SupabaseProjectURL))
	adminAPI.HandleFunc("/stats", adminHandler.GetStats).Methods("GET", "OPTIONS")
	adminAPI.HandleFunc("/scrape/all", adminHandler.ForceScrapeAll).Methods("POST", "OPTIONS")
	adminAPI.HandleFunc("/scrape/{product_id}", adminHandler.ForceScrape).Methods("POST", "OPTIONS")
	adminAPI.HandleFunc("/reviews/{listing_id}/classify", reviewHandler.ClassifyReviews).Methods("POST", "OPTIONS")

	// ---- Scheduler ----
	sched := scheduler.NewScheduler(logger)
	jobs := scheduler.NewJobs(productService, alertService, reviewService, notificationService, mlClient, scraperRegistry, logger)

	sched.AddJob("0 30 20 * * *", "daily-scrape", jobs.DailyScrape)
	sched.AddJob("0 0 21 * * *", "alert-check", jobs.CheckAlerts)
	sched.AddJob("0 30 22 * * 6", "review-classify", jobs.ClassifyReviews)

	sched.Start()
	defer sched.Stop()

	// Wrap with middleware
	handler := middleware.CORS(
		middleware.Logger(router, logger),
	)

	logger.Info("Server listening", "port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, handler); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}