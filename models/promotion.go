package models

import "time"

type Promotion struct {
	ID              int64      `json:"id"`
	BusinessID      int64      `json:"business_id"`
	OutletID        *int64     `json:"outlet_id"`
	CreatedBy       int64      `json:"created_by"`
	Code            string     `json:"code"`
	Name            string     `json:"name"`
	DiscountType    string     `json:"discount_type"`
	Kind            string     `json:"kind" db:",default"`
	DiscountValue   int64      `json:"discount_value"`
	MinimumSubtotal int64      `json:"minimum_subtotal"`
	CategoryID      *int64     `json:"category_id"`
	CustomerOnly    bool       `json:"customer_only" db:",default"`
	BuyQuantity     int64      `json:"buy_quantity" db:",default"`
	FreeQuantity    int64      `json:"free_quantity" db:",default"`
	MaximumUses     *int64     `json:"maximum_uses"`
	UsageCount      int64      `json:"usage_count" db:",default"`
	StartsAt        *time.Time `json:"starts_at"`
	EndsAt          *time.Time `json:"ends_at"`
	IsActive        bool       `json:"is_active" db:",default"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type PromotionUsage struct {
	ID             int64     `json:"id"`
	PromotionID    int64     `json:"promotion_id"`
	SaleID         int64     `json:"sale_id"`
	CustomerID     *int64    `json:"customer_id"`
	UsedBy         int64     `json:"used_by"`
	DiscountAmount int64     `json:"discount_amount"`
	UsedAt         time.Time `json:"used_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
