package models

import "time"

type Alert struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	ProductID   string     `json:"product_id"`
	TargetPrice float64    `json:"target_price"`
	IsActive    bool       `json:"is_active"`
	TriggeredAt *time.Time `json:"triggered_at,omitempty"`
	NotifyEmail bool       `json:"notify_email"`
	NotifyPush  bool       `json:"notify_push"`
	CreatedAt   time.Time  `json:"created_at"`
	ProductName string     `json:"product_name,omitempty"`
}

type CreateAlertRequest struct {
	ProductID   string  `json:"product_id" validate:"required,uuid"`
	TargetPrice float64 `json:"target_price" validate:"required,gt=0"`
	NotifyEmail bool    `json:"notify_email"`
	NotifyPush  bool    `json:"notify_push"`
}

type UpdateAlertRequest struct {
	TargetPrice *float64 `json:"target_price,omitempty" validate:"omitempty,gt=0"`
	IsActive    *bool    `json:"is_active,omitempty"`
	NotifyEmail *bool    `json:"notify_email,omitempty"`
	NotifyPush  *bool    `json:"notify_push,omitempty"`
}
