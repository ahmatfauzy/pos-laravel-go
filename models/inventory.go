package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Inventory struct {
	ID              int64           `json:"id"`
	ProductID       int64           `json:"product_id"`
	OutletID        int64           `json:"outlet_id"`
	Quantity        numeric.Decimal `json:"quantity" db:",default"`
	AverageUnitCost numeric.Decimal `json:"average_unit_cost" db:",default"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type InventoryMovement struct {
	ID             int64           `json:"id"`
	ProductID      int64           `json:"product_id"`
	OutletID       int64           `json:"outlet_id"`
	UserID         *int64          `json:"user_id"`
	Kind           string          `json:"kind"`
	QuantityBefore numeric.Decimal `json:"quantity_before"`
	QuantityChange numeric.Decimal `json:"quantity_change"`
	QuantityAfter  numeric.Decimal `json:"quantity_after"`
	UnitCost       numeric.Decimal `json:"unit_cost" db:",default"`
	ReferenceType  *string         `json:"reference_type"`
	ReferenceID    *int64          `json:"reference_id"`
	Reason         *string         `json:"reason"`
	CreatedAt      time.Time       `json:"created_at"`
}

type InventoryBatch struct {
	ID                  int64           `json:"id"`
	ProductID           int64           `json:"product_id"`
	OutletID            int64           `json:"outlet_id"`
	PurchaseOrderItemID *int64          `json:"purchase_order_item_id"`
	GoodsReceiptItemID  *int64          `json:"goods_receipt_item_id"`
	BatchNumber         *string         `json:"batch_number"`
	ExpiresOn           *time.Time      `json:"expires_on"`
	Quantity            numeric.Decimal `json:"quantity" db:",default"`
	UnitCost            numeric.Decimal `json:"unit_cost" db:",default"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}
