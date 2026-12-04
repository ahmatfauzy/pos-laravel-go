package models

import "time"

type Expense struct {
	ID           int64      `json:"id"`
	BusinessID   int64      `json:"business_id"`
	OutletID     int64      `json:"outlet_id"`
	CreatedBy    int64      `json:"created_by"`
	ApprovedBy   *int64     `json:"approved_by"`
	ShiftID      *int64     `json:"shift_id"`
	Category     string     `json:"category"`
	Description  string     `json:"description"`
	Amount       int64      `json:"amount"`
	PaymentKind  string     `json:"payment_kind"`
	Status       string     `json:"status"`
	DecisionNote *string    `json:"decision_note"`
	ApprovedAt   *time.Time `json:"approved_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
