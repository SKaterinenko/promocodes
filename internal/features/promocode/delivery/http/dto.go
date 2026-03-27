package promocode_http

import "time"

type createDTO struct {
	Code            string    `json:"code" validate:"required,min=3"`
	DiscountPercent int       `json:"discount_percent" validate:"required,numeric,min=1"`
	ActivationLimit int       `json:"activation_limit" validate:"required,numeric,min=1"`
	ExpiresAt       time.Time `json:"expires_at" validate:"required"`
}

type activateDTO struct {
	Code  string `json:"code" validate:"required,min=3"`
	Email string `json:"email" validate:"required,email"`
}
