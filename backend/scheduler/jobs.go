package scheduler

import (
	"context"
	"fmt"
	"time"

	"priceiq-backend/models"
	"priceiq-backend/scraper"
	"priceiq-backend/services"
	"priceiq-backend/utils"
)

type Jobs struct {
	productService      *services.ProductService
	alertService        *services.AlertService
	reviewService       *services.ReviewService
	notificationService *services.NotificationService
	mlClient            *services.MLClient
	scraperRegistry     *scraper.Registry
	logger              *utils.Logger
}

func NewJobs(
	ps *services.ProductService,
	as *services.AlertService,
	rs *services.ReviewService,
	ns *services.NotificationService,
	ml *services.MLClient,
	sr *scraper.Registry,
	logger *utils.Logger,
) *Jobs {
	return &Jobs{
		productService:      ps,
		alertService:        as,
		reviewService:       rs,
		notificationService: ns,
		mlClient:            ml,
		scraperRegistry:     sr,
		logger:              logger,
	}
}

func (j *Jobs) DailyScrape() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	listings, err := j.productService.GetAllListings()
	if err != nil {
		j.logger.Error("Failed to get listings for scrape", err)
		return
	}

	j.logger.Info("Starting daily scrape", "listings", len(listings))
	scraped := 0
	failed := 0

	for _, listing := range listings {
		s := j.scraperRegistry.GetScraper(listing.Platform)
		if s == nil {
			continue
		}

		product, err := s.ScrapeProduct(ctx, listing.URL)
		if err != nil {
			j.logger.Warn("Scrape failed", "url", listing.URL, "error", err.Error())
			failed++
			continue
		}

		if err := j.productService.SavePriceSnapshot(listing.ID, product); err != nil {
			j.logger.Error("Failed to save price", err, "listing", listing.ID)
			failed++
			continue
		}

		j.productService.UpdateListingScraped(listing.ID)
		scraped++
	}

	j.logger.Info("Daily scrape completed", "scraped", scraped, "failed", failed)
}

func (j *Jobs) CheckAlerts() {
	j.logger.Info("Starting alert check")

	// Get all active alerts with their current best price
	rows, err := j.alertService.DB().Query(`
		SELECT a.id, a.user_id, a.product_id, a.target_price, a.notify_email, a.notify_push,
			   COALESCE(p.name, '') as product_name,
			   COALESCE(
				   (SELECT MIN(ph.price) FROM price_history ph
					JOIN platform_listings pl ON pl.id = ph.listing_id
					WHERE pl.product_id = a.product_id
					AND ph.recorded_at > NOW() - INTERVAL '24 hours'), 0
			   ) as current_best_price
		FROM alerts a
		LEFT JOIN products p ON p.id = a.product_id
		WHERE a.is_active = true AND a.triggered_at IS NULL`)
	if err != nil {
		j.logger.Error("Failed to query alerts", err)
		return
	}
	defer rows.Close()

	triggered := 0
	for rows.Next() {
		var alertID, userID, productID, productName string
		var targetPrice, currentBestPrice float64
		var notifyEmail, notifyPush bool

		rows.Scan(&alertID, &userID, &productID, &targetPrice, &notifyEmail, &notifyPush,
			&productName, &currentBestPrice)

		if currentBestPrice > 0 && currentBestPrice <= targetPrice {
			// Trigger alert
			j.alertService.TriggerAlert(alertID)

			email, fcmToken, err := j.notificationService.GetUserEmailAndFCM(userID)
			if err != nil {
				j.logger.Error("Failed to get user contact", err, "user", userID)
				continue
			}

			if notifyEmail && email != "" {
				j.notificationService.SendPriceDropEmail(
					email, productName, "multiple platforms",
					currentBestPrice, targetPrice, "")
			}

			if notifyPush && fcmToken != "" {
				j.notificationService.SendPushNotification(
					fcmToken,
					"Price Drop Alert!",
					fmt.Sprintf("%s is now ₹%.0f (target: ₹%.0f)", productName, currentBestPrice, targetPrice),
				)
			}

			triggered++
		}
	}

	j.logger.Info("Alert check completed", "triggered", triggered)
}

func (j *Jobs) ClassifyReviews() {
	j.logger.Info("Starting review classification")

	reviews, err := j.reviewService.GetUnclassifiedReviews(500)
	if err != nil {
		j.logger.Error("Failed to get unclassified reviews", err)
		return
	}

	if len(reviews) == 0 {
		j.logger.Info("No reviews to classify")
		return
	}

	// Prepare for ML
	var toClassify []models.ReviewForClassification
	for _, r := range reviews {
		toClassify = append(toClassify, models.ReviewForClassification{
			ID:               r.ID,
			Text:             r.Text,
			Rating:           r.Rating,
			VerifiedPurchase: r.VerifiedPurchase,
			HelpfulVotes:     r.HelpfulVotes,
		})
	}

	// Send to ML service in batches of 50
	batchSize := 50
	classified := 0
	for i := 0; i < len(toClassify); i += batchSize {
		end := i + batchSize
		if end > len(toClassify) {
			end = len(toClassify)
		}

		results, err := j.mlClient.ClassifyReviews(toClassify[i:end])
		if err != nil {
			j.logger.Error("ML classification failed", err)
			continue
		}

		for _, result := range results {
			j.reviewService.UpdateClassification(result.ReviewID, result.IsFake, result.FakeConfidence)
			classified++
		}
	}

	j.logger.Info("Review classification completed", "classified", classified)
}
