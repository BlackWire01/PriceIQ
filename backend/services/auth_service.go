package services

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"priceiq-backend/models"
)

type AuthService struct {
	db         *sql.DB
	projectURL string
	anonKey    string
}

func NewAuthService(db *sql.DB, projectURL, anonKey string) *AuthService {
	return &AuthService{db: db, projectURL: projectURL, anonKey: anonKey}
}

func (s *AuthService) Signup(req *models.SignupRequest) (*models.AuthResponse, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"email":    req.Email,
		"password": req.Password,
		"data":     map[string]string{"name": req.Name},
	})

	resp, err := s.supabaseAuthRequest("POST", "/auth/v1/signup", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, parseSupabaseError(resp)
	}

	return s.parseAuthResponse(resp)
}

func (s *AuthService) Login(req *models.LoginRequest) (*models.AuthResponse, error) {
	body, _ := json.Marshal(map[string]string{
		"email":    req.Email,
		"password": req.Password,
	})

	resp, err := s.supabaseAuthRequest("POST", "/auth/v1/token?grant_type=password", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, parseSupabaseError(resp)
	}

	return s.parseAuthResponse(resp)
}

func (s *AuthService) RefreshToken(refreshToken string) (*models.AuthResponse, error) {
	body, _ := json.Marshal(map[string]string{
		"refresh_token": refreshToken,
	})

	resp, err := s.supabaseAuthRequest("POST", "/auth/v1/token?grant_type=refresh_token", body)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, parseSupabaseError(resp)
	}

	return s.parseAuthResponse(resp)
}

func (s *AuthService) Logout(accessToken string) error {
	req, _ := http.NewRequest("POST", s.projectURL+"/auth/v1/logout", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("apikey", s.anonKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func (s *AuthService) GetProfile(userID string) (*models.Profile, error) {
	var p models.Profile
	err := s.db.QueryRow(`
		SELECT id, email, name, COALESCE(avatar_url, ''), COALESCE(fcm_token, ''), created_at, updated_at
		FROM profiles WHERE id = $1`, userID).
		Scan(&p.ID, &p.Email, &p.Name, &p.AvatarURL, &p.FCMToken, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *AuthService) UpdateProfile(userID string, req *models.UpdateProfileRequest) (*models.Profile, error) {
	query := `UPDATE profiles SET `
	args := []interface{}{}
	argIdx := 1
	setClauses := []string{}

	if req.Name != "" {
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, req.Name)
		argIdx++
	}
	if req.AvatarURL != "" {
		setClauses = append(setClauses, fmt.Sprintf("avatar_url = $%d", argIdx))
		args = append(args, req.AvatarURL)
		argIdx++
	}
	if req.FCMToken != "" {
		setClauses = append(setClauses, fmt.Sprintf("fcm_token = $%d", argIdx))
		args = append(args, req.FCMToken)
		argIdx++
	}

	if len(setClauses) == 0 {
		return s.GetProfile(userID)
	}

	query += joinStrings(setClauses, ", ")
	query += fmt.Sprintf(" WHERE id = $%d RETURNING id, email, name, COALESCE(avatar_url, ''), created_at, updated_at", argIdx)
	args = append(args, userID)

	var p models.Profile
	err := s.db.QueryRow(query, args...).
		Scan(&p.ID, &p.Email, &p.Name, &p.AvatarURL, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *AuthService) supabaseAuthRequest(method, path string, body []byte) (*http.Response, error) {
	req, err := http.NewRequest(method, s.projectURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("apikey", s.anonKey)

	client := &http.Client{Timeout: 10 * time.Second}
	return client.Do(req)
}

func (s *AuthService) parseAuthResponse(resp *http.Response) (*models.AuthResponse, error) {
	var data struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		User         struct {
			ID    string `json:"id"`
			Email string `json:"email"`
		} `json:"user"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to parse auth response: %w", err)
	}

	profile, _ := s.GetProfile(data.User.ID)

	return &models.AuthResponse{
		AccessToken:  data.AccessToken,
		RefreshToken: data.RefreshToken,
		ExpiresIn:    data.ExpiresIn,
		User:         profile,
	}, nil
}

func parseSupabaseError(resp *http.Response) error {
	body, _ := io.ReadAll(resp.Body)
	var errData struct {
		Message string `json:"msg"`
		Error   string `json:"error"`
	}
	json.Unmarshal(body, &errData)
	msg := errData.Message
	if msg == "" {
		msg = errData.Error
	}
	if msg == "" {
		msg = string(body)
	}
	return fmt.Errorf("%s", msg)
}

func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
