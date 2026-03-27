package domain

import "time"

type Promocode struct {
	ID              int       `json:"id" db:"id"`
	Code            string    `json:"code" db:"code"`
	DiscountPercent int       `json:"discount_percent" db:"discount_percent"`
	ActivationLimit int       `json:"activation_limit" db:"activation_limit"`
	ActivationCount int       `json:"activation_count" db:"activation_count"`
	ExpiresAt       time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`
}

type CreateInput struct {
	Code            string
	DiscountPercent int
	ActivationLimit int
	ExpiresAt       time.Time
}

type ActivateInput struct {
	Code  string
	Email string
}
