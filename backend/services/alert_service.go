package services

import (
	"database/sql"
	"fmt"
	"time"

	"priceiq-backend/models"
)

type AlertService struct {
	db *sql.DB
}

func NewAlertService(db *sql.DB) *AlertService {
	return &AlertService{db: db}
}

func (s *AlertService) DB() *sql.DB {
	return s.db
}

func (s *AlertService) CreateAlert(userID string, req *models.CreateAlertRequest) (*models.Alert, error) {
	var a models.Alert
	err := s.db.QueryRow(`
		INSERT INTO alerts (user_id, product_id, target_price, notify_email, notify_push)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, product_id, target_price, is_active, triggered_at,
				  notify_email, notify_push, created_at`,
		userID, req.ProductID, req.TargetPrice, req.NotifyEmail, req.NotifyPush).
		Scan(&a.ID, &a.UserID, &a.ProductID, &a.TargetPrice, &a.IsActive,
			&a.TriggeredAt, &a.NotifyEmail, &a.NotifyPush, &a.CreatedAt)
	return &a, err
}

func (s *AlertService) GetUserAlerts(userID string) ([]models.Alert, error) {
	rows, err := s.db.Query(`
		SELECT a.id, a.user_id, a.product_id, a.target_price, a.is_active,
			   a.triggered_at, a.notify_email, a.notify_push, a.created_at,
			   COALESCE(p.name, '') as product_name
		FROM alerts a
		LEFT JOIN products p ON p.id = a.product_id
		WHERE a.user_id = $1
		ORDER BY a.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var a models.Alert
		rows.Scan(&a.ID, &a.UserID, &a.ProductID, &a.TargetPrice, &a.IsActive,
			&a.TriggeredAt, &a.NotifyEmail, &a.NotifyPush, &a.CreatedAt, &a.ProductName)
		alerts = append(alerts, a)
	}
	return alerts, nil
}

func (s *AlertService) UpdateAlert(userID, alertID string, req *models.UpdateAlertRequest) (*models.Alert, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if req.TargetPrice != nil {
		setClauses = append(setClauses, fmt.Sprintf("target_price = $%d", argIdx))
		args = append(args, *req.TargetPrice)
		argIdx++
	}
	if req.IsActive != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *req.IsActive)
		argIdx++
	}
	if req.NotifyEmail != nil {
		setClauses = append(setClauses, fmt.Sprintf("notify_email = $%d", argIdx))
		args = append(args, *req.NotifyEmail)
		argIdx++
	}
	if req.NotifyPush != nil {
		setClauses = append(setClauses, fmt.Sprintf("notify_push = $%d", argIdx))
		args = append(args, *req.NotifyPush)
		argIdx++
	}

	if len(setClauses) == 0 {
		return nil, fmt.Errorf("no fields to update")
	}

	query := "UPDATE alerts SET " + joinStrings(setClauses, ", ")
	query += fmt.Sprintf(" WHERE id = $%d AND user_id = $%d", argIdx, argIdx+1)
	query += " RETURNING id, user_id, product_id, target_price, is_active, triggered_at, notify_email, notify_push, created_at"
	args = append(args, alertID, userID)

	var a models.Alert
	err := s.db.QueryRow(query, args...).
		Scan(&a.ID, &a.UserID, &a.ProductID, &a.TargetPrice, &a.IsActive,
			&a.TriggeredAt, &a.NotifyEmail, &a.NotifyPush, &a.CreatedAt)
	return &a, err
}

func (s *AlertService) DeleteAlert(userID, alertID string) error {
	result, err := s.db.Exec(`DELETE FROM alerts WHERE id = $1 AND user_id = $2`, alertID, userID)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("alert not found")
	}
	return nil
}

func (s *AlertService) GetActiveAlertsForProduct(productID string) ([]models.Alert, error) {
	rows, err := s.db.Query(`
		SELECT a.id, a.user_id, a.product_id, a.target_price, a.is_active,
			   a.triggered_at, a.notify_email, a.notify_push, a.created_at,
			   COALESCE(p.name, '') as product_name
		FROM alerts a
		LEFT JOIN products p ON p.id = a.product_id
		WHERE a.product_id = $1 AND a.is_active = true AND a.triggered_at IS NULL`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var a models.Alert
		rows.Scan(&a.ID, &a.UserID, &a.ProductID, &a.TargetPrice, &a.IsActive,
			&a.TriggeredAt, &a.NotifyEmail, &a.NotifyPush, &a.CreatedAt, &a.ProductName)
		alerts = append(alerts, a)
	}
	return alerts, nil
}

func (s *AlertService) TriggerAlert(alertID string) error {
	now := time.Now()
	_, err := s.db.Exec(`
		UPDATE alerts SET triggered_at = $1, is_active = false
		WHERE id = $2`, now, alertID)
	return err
}
