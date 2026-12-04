package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Category struct {
	ID         int64     `json:"id"`
	BusinessID int64     `json:"business_id"`
	ParentID   *int64    `json:"parent_id"`
	Name       string    `json:"name"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Brand struct {
	ID         int64     `json:"id"`
	BusinessID int64     `json:"business_id"`
	Name       string    `json:"name"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Unit struct {
	ID           int64     `json:"id"`
	BusinessID   int64     `json:"business_id"`
	Name         string    `json:"name"`
	Abbreviation string    `json:"abbreviation"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Product struct {
	ID              int64           `json:"id"`
	BusinessID      int64           `json:"business_id"`
	CategoryID      *int64          `json:"category_id"`
	BrandID         *int64          `json:"brand_id"`
	UnitID          *int64          `json:"unit_id"`
	ParentProductID *int64          `json:"parent_product_id"`
	VariantLabel    *string         `json:"variant_label"`
	Name            string          `json:"name"`
	SKU             string          `json:"sku"`
	Barcode         *string         `json:"barcode"`
	ImagePath       *string         `json:"image_path"`
	Description     *string         `json:"description"`
	CostPrice       int64           `json:"cost_price" db:",default"`
	SellingPrice    int64           `json:"selling_price" db:",default"`
	WholesalePrice  *int64          `json:"wholesale_price"`
	MinimumStock    numeric.Decimal `json:"minimum_stock" db:",default"`
	StockTracked    bool            `json:"stock_tracked"`
	TracksExpiry    bool            `json:"tracks_expiry" db:",default"`
	IsActive        bool            `json:"is_active"`
	DeletedAt       *time.Time      `json:"deleted_at"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type ProductPriceHistory struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	UserID    *int64    `json:"user_id"`
	PriceType string    `json:"price_type"`
	OldPrice  *int64    `json:"old_price"`
	NewPrice  int64     `json:"new_price"`
	ChangedAt time.Time `json:"changed_at"`
}
