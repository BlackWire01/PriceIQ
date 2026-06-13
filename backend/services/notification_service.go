package services

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"

	"priceiq-backend/utils"

	"github.com/golang-jwt/jwt/v4"
)

// ─── Service Account types ───────────────────────────────────────────────────

type serviceAccount struct {
	Type         string `json:"type"`
	ProjectID    string `json:"project_id"`
	PrivateKeyID string `json:"private_key_id"`
	PrivateKey   string `json:"private_key"`
	ClientEmail  string `json:"client_email"`
	TokenURI     string `json:"token_uri"`
}

type cachedToken struct {
	token     string
	expiresAt time.Time
}

// ─── NotificationService ─────────────────────────────────────────────────────

type NotificationService struct {
	db             *sql.DB
	resendAPIKey   string
	sa             *serviceAccount
	logger         *utils.Logger
	tokenCache     *cachedToken
	tokenMu        sync.Mutex
}

func NewNotificationService(db *sql.DB, resendAPIKey, fcmAccountFile, fcmAccountJSON string, logger *utils.Logger) *NotificationService {
	ns := &NotificationService{
		db:           db,
		resendAPIKey: resendAPIKey,
		logger:       logger,
	}

	// Load service account: prefer JSON string, fall back to file
	sa, err := loadServiceAccount(fcmAccountJSON, fcmAccountFile)
	if err != nil {
		logger.Warn("FCM service account not loaded, push notifications disabled", "error", err.Error())
	} else {
		ns.sa = sa
		logger.Info("FCM service account loaded", "project", sa.ProjectID)
	}

	return ns
}

func loadServiceAccount(jsonStr, filePath string) (*serviceAccount, error) {
	var data []byte

	if jsonStr != "" {
		data = []byte(jsonStr)
	} else if filePath != "" {
		var err error
		data, err = os.ReadFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read service account file: %w", err)
		}
	} else {
		return nil, fmt.Errorf("no FCM_SERVICE_ACCOUNT_FILE or FCM_SERVICE_ACCOUNT_JSON provided")
	}

	var sa serviceAccount
	if err := json.Unmarshal(data, &sa); err != nil {
		return nil, fmt.Errorf("failed to parse service account JSON: %w", err)
	}

	if sa.PrivateKey == "" || sa.ClientEmail == "" {
		return nil, fmt.Errorf("service account missing private_key or client_email")
	}

	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}

	return &sa, nil
}

// ─── OAuth2 Access Token ─────────────────────────────────────────────────────

func (s *NotificationService) getAccessToken() (string, error) {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()

	// Return cached token if still valid (with 5 min buffer)
	if s.tokenCache != nil && time.Now().Add(5*time.Minute).Before(s.tokenCache.expiresAt) {
		return s.tokenCache.token, nil
	}

	// Create a signed JWT to exchange for an access token
	now := time.Now()
	claims := jwt.MapClaims{
		"iss":   s.sa.ClientEmail,
		"sub":   s.sa.ClientEmail,
		"aud":   s.sa.TokenURI,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
		"scope": "https://www.googleapis.com/auth/firebase.messaging",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)

	// Parse the private key
	key, err := parsePrivateKey(s.sa.PrivateKey)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key: %w", err)
	}

	signedJWT, err := token.SignedString(key)
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	// Exchange JWT for access token
	body := fmt.Sprintf("grant_type=urn%%3Aietf%%3Aparams%%3Aoauth%%3Agrant-type%%3Ajwt-bearer&assertion=%s", signedJWT)
	resp, err := http.Post(s.sa.TokenURI, "application/x-www-form-urlencoded", bytes.NewBufferString(body))
	if err != nil {
		return "", fmt.Errorf("token exchange failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token exchange returned %d: %s", resp.StatusCode, string(respBody))
	}

	var tokenResp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	s.tokenCache = &cachedToken{
		token:     tokenResp.AccessToken,
		expiresAt: now.Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}

	return tokenResp.AccessToken, nil
}

func parsePrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, fmt.Errorf("failed to decode PEM block")
	}

	// Try PKCS8 first (Google service accounts use this)
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err == nil {
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("private key is not RSA")
		}
		return rsaKey, nil
	}

	// Fall back to PKCS1
	return x509.ParsePKCS1PrivateKey(block.Bytes)
}

// ─── Push Notification (FCM v1 HTTP API) ─────────────────────────────────────

func (s *NotificationService) SendPushNotification(fcmToken, title, body string) error {
	if s.sa == nil || fcmToken == "" {
		return nil
	}

	accessToken, err := s.getAccessToken()
	if err != nil {
		return fmt.Errorf("failed to get FCM access token: %w", err)
	}

	// FCM v1 API endpoint
	url := fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", s.sa.ProjectID)

	payload, _ := json.Marshal(map[string]interface{}{
		"message": map[string]interface{}{
			"token": fcmToken,
			"notification": map[string]string{
				"title": title,
				"body":  body,
			},
		},
	})

	req, _ := http.NewRequestWithContext(context.Background(), "POST", url, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("FCM request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("FCM API error (%d): %s", resp.StatusCode, string(respBody))
	}

	tokenPreview := fcmToken
	if len(tokenPreview) > 20 {
		tokenPreview = tokenPreview[:20] + "..."
	}
	s.logger.Info("Push notification sent", "token", tokenPreview)
	return nil
}

// ─── Email (Resend) ──────────────────────────────────────────────────────────

func (s *NotificationService) SendPriceDropEmail(email, productName, platform string, currentPrice, targetPrice float64, productURL string) error {
	if s.resendAPIKey == "" {
		s.logger.Warn("Resend API key not configured, skipping email")
		return nil
	}

	body, _ := json.Marshal(map[string]interface{}{
		"from":    "PriceIQ <alerts@priceiq.app>",
		"to":      []string{email},
		"subject": fmt.Sprintf("Price Drop Alert: %s is now ₹%.0f!", productName, currentPrice),
		"html": fmt.Sprintf(`
			<h2>Price Drop Alert!</h2>
			<p><strong>%s</strong> on %s has dropped to <strong>₹%.2f</strong></p>
			<p>Your target price was ₹%.2f</p>
			<p><a href="%s">View Product</a></p>
			<p>— PriceIQ</p>
		`, productName, platform, currentPrice, targetPrice, productURL),
	})

	req, _ := http.NewRequest("POST", "https://api.resend.com/emails", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.resendAPIKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("email API error: status %d", resp.StatusCode)
	}

	s.logger.Info("Price drop email sent", "to", email, "product", productName)
	return nil
}

// ─── Helper ──────────────────────────────────────────────────────────────────

func (s *NotificationService) GetUserEmailAndFCM(userID string) (email, fcmToken string, err error) {
	err = s.db.QueryRow(`
		SELECT email, COALESCE(fcm_token, '') FROM profiles WHERE id = $1`, userID).
		Scan(&email, &fcmToken)
	return
}
