package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"priceiq-backend/models"
)

type MLClient struct {
	baseURL string
	client  *http.Client
}

func NewMLClient(baseURL string) *MLClient {
	return &MLClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 30 * time.Second},
	}
}

func (m *MLClient) ClassifyReviews(reviews []models.ReviewForClassification) ([]models.ClassificationResult, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"reviews": reviews,
	})

	resp, err := m.client.Post(m.baseURL+"/classify-reviews", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ML service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ML service error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Results []models.ClassificationResult `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse ML response: %w", err)
	}

	return result.Results, nil
}

type PricePredictionRequest struct {
	ListingID string               `json:"listing_id"`
	History   []PriceHistoryPoint  `json:"history"`
}

type PriceHistoryPoint struct {
	Date  string  `json:"date"`
	Price float64 `json:"price"`
}

type PricePredictionResult struct {
	Date           string  `json:"date"`
	PredictedPrice float64 `json:"predicted_price"`
	ConfidenceLow  float64 `json:"confidence_low"`
	ConfidenceHigh float64 `json:"confidence_high"`
}

func (m *MLClient) PredictPrices(req *PricePredictionRequest) ([]PricePredictionResult, error) {
	body, _ := json.Marshal(req)

	resp, err := m.client.Post(m.baseURL+"/predict-price", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ML service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ML service error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Predictions []PricePredictionResult `json:"predictions"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse ML response: %w", err)
	}

	return result.Predictions, nil
}

type MatchRequest struct {
	ProductName string   `json:"product_name"`
	Candidates  []string `json:"candidates"`
}

type MatchResult struct {
	Index      int     `json:"index"`
	Name       string  `json:"name"`
	Similarity float64 `json:"similarity"`
}

func (m *MLClient) MatchProducts(req *MatchRequest) ([]MatchResult, error) {
	body, _ := json.Marshal(req)

	resp, err := m.client.Post(m.baseURL+"/match-products", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("ML service unavailable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ML service error (%d): %s", resp.StatusCode, string(respBody))
	}

	var result struct {
		Matches []MatchResult `json:"matches"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to parse ML response: %w", err)
	}

	return result.Matches, nil
}

func (m *MLClient) Health() error {
	resp, err := m.client.Get(m.baseURL + "/health")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ML service unhealthy: %d", resp.StatusCode)
	}
	return nil
}
