package models

import "time"

type Outlet struct {
	ID         int64     `json:"id"`
	BusinessID int64     `json:"business_id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Phone      *string   `json:"phone"`
	Address    *string   `json:"address"`
	IsActive   bool      `json:"is_active" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
