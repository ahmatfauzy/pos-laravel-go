package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

var ErrLoyaltyReversalBalance error = loyaltyReversalBalanceError{}

type loyaltyReversalBalanceError struct{}

func (loyaltyReversalBalanceError) Error() string {
	return "loyalty points cannot be reversed without a negative balance"
}

type Supplier struct {
	ID           int64     `json:"id"`
	BusinessID   int64     `json:"business_id"`
	Name         string    `json:"name"`
	ContactName  *string   `json:"contact_name"`
	Email        *string   `json:"email"`
	Phone        *string   `json:"phone"`
	Address      *string   `json:"address"`
	PaymentTerms *string   `json:"payment_terms"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Customer struct {
	ID               int64     `json:"id"`
	BusinessID       int64     `json:"business_id"`
	Name             string    `json:"name"`
	Email            *string   `json:"email"`
	Phone            *string   `json:"phone"`
	MembershipNumber *string   `json:"membership_number"`
	LoyaltyPoints    int64     `json:"loyalty_points"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type LoyaltySettings struct {
	ID         int64     `json:"id"`
	BusinessID int64     `json:"business_id"`
	IsEnabled  bool      `json:"is_enabled"`
	EarnAmount int64     `json:"earn_amount"`
	PointValue int64     `json:"point_value"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type LoyaltyTransaction struct {
	ID           int64     `json:"id"`
	BusinessID   int64     `json:"business_id"`
	CustomerID   int64     `json:"customer_id"`
	SaleID       *int64    `json:"sale_id"`
	SaleReturnID *int64    `json:"sale_return_id"`
	UserID       *int64    `json:"user_id"`
	Kind         string    `json:"kind"`
	PointsChange int64     `json:"points_change"`
	BalanceAfter int64     `json:"balance_after"`
	Amount       int64     `json:"amount"`
	Note         *string   `json:"note"`
	CreatedAt    time.Time `json:"created_at"`
}

func EnsureLoyaltySettings(ctx context.Context, businessID int64) (LoyaltySettings, error) {
	now := date.Now(ctx)
	if _, err := db.Table("loyalty_settings").InsertOrIgnore(ctx, db.Values{
		"business_id": businessID, "is_enabled": true, "earn_amount": 10000, "point_value": 100,
		"created_at": now, "updated_at": now,
	}); err != nil {
		return LoyaltySettings{}, err
	}
	return db.Table("loyalty_settings").WhereEq("business_id", businessID).First[LoyaltySettings](ctx)
}

func operationsStringPointer(value string) *string { return &value }

func ApplyLoyaltyReversal(ctx context.Context, businessID, customerID, userID, saleID, saleReturnID, restorePoints, reversePoints, restoreAmount int64) error {
	if restorePoints == 0 && reversePoints == 0 {
		return nil
	}
	customer, err := db.Table("customers").WhereEq("business_id", businessID).WhereEq("id", customerID).LockForUpdate().First[Customer](ctx)
	if err != nil {
		return err
	}
	if restorePoints < 0 || reversePoints < 0 || customer.LoyaltyPoints > int64(^uint64(0)>>1)-restorePoints || customer.LoyaltyPoints+restorePoints < reversePoints {
		return ErrLoyaltyReversalBalance
	}
	balance := customer.LoyaltyPoints
	if restorePoints > 0 {
		balance += restorePoints
		row := LoyaltyTransaction{BusinessID: businessID, CustomerID: customerID, SaleID: &saleID, SaleReturnID: &saleReturnID, UserID: &userID,
			Kind: "redeemed_restored", PointsChange: restorePoints, BalanceAfter: balance, Amount: restoreAmount, Note: operationsStringPointer("Poin dipulihkan dari retur")}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	if reversePoints > 0 {
		balance -= reversePoints
		row := LoyaltyTransaction{BusinessID: businessID, CustomerID: customerID, SaleID: &saleID, SaleReturnID: &saleReturnID, UserID: &userID,
			Kind: "earned_reversed", PointsChange: -reversePoints, BalanceAfter: balance, Note: operationsStringPointer("Poin dibalik dari retur")}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
	}
	customer.LoyaltyPoints = balance
	return model.Save(ctx, &customer)
}

type PaymentMethod struct {
	ID         int64     `json:"id"`
	BusinessID int64     `json:"business_id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CashRegister struct {
	ID        int64     `json:"id"`
	OutletID  int64     `json:"outlet_id"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CashierShift struct {
	ID              int64      `json:"id"`
	CashRegisterID  int64      `json:"cash_register_id"`
	OutletID        int64      `json:"outlet_id"`
	CashierID       int64      `json:"cashier_id"`
	OpeningCash     int64      `json:"opening_cash"`
	ExpectedCash    int64      `json:"expected_cash" db:",default"`
	ActualCash      *int64     `json:"actual_cash"`
	CashDiscrepancy *int64     `json:"cash_discrepancy"`
	Status          string     `json:"status"`
	OpeningNote     *string    `json:"opening_note"`
	ClosingNote     *string    `json:"closing_note"`
	OpenedAt        time.Time  `json:"opened_at"`
	ClosedAt        *time.Time `json:"closed_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type CashMovement struct {
	ID        int64     `json:"id"`
	ShiftID   int64     `json:"shift_id"`
	UserID    int64     `json:"user_id"`
	Kind      string    `json:"kind"`
	Amount    int64     `json:"amount"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type Sale struct {
	ID                    int64     `json:"id"`
	BusinessID            int64     `json:"business_id"`
	OutletID              int64     `json:"outlet_id"`
	CashierID             int64     `json:"cashier_id"`
	ShiftID               int64     `json:"shift_id"`
	CustomerID            *int64    `json:"customer_id"`
	PromotionID           *int64    `json:"promotion_id"`
	PromotionCode         *string   `json:"promotion_code"`
	Number                string    `json:"number"`
	IdempotencyKey        string    `json:"idempotency_key"`
	Status                string    `json:"status"`
	Subtotal              int64     `json:"subtotal"`
	DiscountTotal         int64     `json:"discount_total" db:",default"`
	TaxTotal              int64     `json:"tax_total" db:",default"`
	Total                 int64     `json:"total"`
	PaidTotal             int64     `json:"paid_total"`
	ChangeTotal           int64     `json:"change_total" db:",default"`
	CostTotal             int64     `json:"cost_total" db:",default"`
	LoyaltyPointsEarned   int64     `json:"loyalty_points_earned" db:",default"`
	LoyaltyPointsRedeemed int64     `json:"loyalty_points_redeemed" db:",default"`
	LoyaltyDiscountTotal  int64     `json:"loyalty_discount_total" db:",default"`
	Note                  *string   `json:"note"`
	SoldAt                time.Time `json:"sold_at"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type SaleItem struct {
	ID             int64           `json:"id"`
	SaleID         int64           `json:"sale_id"`
	ProductID      *int64          `json:"product_id"`
	ProductName    string          `json:"product_name"`
	SKU            string          `json:"sku"`
	Quantity       numeric.Decimal `json:"quantity"`
	UnitPrice      int64           `json:"unit_price"`
	UnitCost       int64           `json:"unit_cost"`
	DiscountAmount int64           `json:"discount_amount" db:",default"`
	LineTotal      int64           `json:"line_total"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type SaleItemBatch struct {
	ID               int64           `json:"id"`
	SaleItemID       int64           `json:"sale_item_id"`
	InventoryBatchID int64           `json:"inventory_batch_id"`
	Quantity         numeric.Decimal `json:"quantity"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type SaleReturnItemBatch struct {
	ID               int64           `json:"id"`
	SaleReturnItemID int64           `json:"sale_return_item_id"`
	SaleItemBatchID  int64           `json:"sale_item_batch_id"`
	Quantity         numeric.Decimal `json:"quantity"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type SalePayment struct {
	ID              int64     `json:"id"`
	SaleID          int64     `json:"sale_id"`
	PaymentMethodID int64     `json:"payment_method_id"`
	Amount          int64     `json:"amount"`
	Reference       *string   `json:"reference"`
	RecordedAs      string    `json:"recorded_as"`
	PaidAt          time.Time `json:"paid_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type POSHold struct {
	ID                    int64     `json:"id"`
	BusinessID            int64     `json:"business_id"`
	OutletID              int64     `json:"outlet_id"`
	CashierID             int64     `json:"cashier_id"`
	CustomerID            *int64    `json:"customer_id"`
	DiscountAmount        int64     `json:"discount_amount"`
	LoyaltyPointsRedeemed int64     `json:"loyalty_points_redeemed" db:",default"`
	Note                  *string   `json:"note"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type POSHoldItem struct {
	ID        int64           `json:"id"`
	HoldID    int64           `json:"hold_id"`
	ProductID int64           `json:"product_id"`
	Quantity  numeric.Decimal `json:"quantity"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type SaleReturn struct {
	ID          int64     `json:"id"`
	SaleID      int64     `json:"sale_id"`
	ProcessedBy int64     `json:"processed_by"`
	Number      string    `json:"number"`
	Reason      string    `json:"reason"`
	Amount      int64     `json:"amount"`
	ReturnedAt  time.Time `json:"returned_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type SaleReturnItem struct {
	ID           int64           `json:"id"`
	SaleReturnID int64           `json:"sale_return_id"`
	SaleItemID   int64           `json:"sale_item_id"`
	Quantity     numeric.Decimal `json:"quantity"`
	LineSubtotal int64           `json:"line_subtotal"`
	Restock      bool            `json:"restock"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type Refund struct {
	ID              int64     `json:"id"`
	SaleReturnID    int64     `json:"sale_return_id"`
	PaymentMethodID int64     `json:"payment_method_id"`
	RecordedBy      int64     `json:"recorded_by"`
	Amount          int64     `json:"amount"`
	Reference       *string   `json:"reference"`
	RecordedAs      string    `json:"recorded_as"`
	RefundedAt      time.Time `json:"refunded_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type StockTransfer struct {
	ID                  int64     `json:"id"`
	Number              string    `json:"number"`
	BusinessID          int64     `json:"business_id"`
	SourceOutletID      int64     `json:"source_outlet_id"`
	DestinationOutletID int64     `json:"destination_outlet_id"`
	CreatedBy           int64     `json:"created_by"`
	Status              string    `json:"status"`
	Reason              string    `json:"reason"`
	TransferredAt       time.Time `json:"transferred_at"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type StockTransferItem struct {
	ID              int64           `json:"id"`
	StockTransferID int64           `json:"stock_transfer_id"`
	ProductID       int64           `json:"product_id"`
	Quantity        numeric.Decimal `json:"quantity"`
	UnitCost        numeric.Decimal `json:"unit_cost"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type StockOpname struct {
	ID         int64     `json:"id"`
	Number     string    `json:"number"`
	BusinessID int64     `json:"business_id"`
	OutletID   int64     `json:"outlet_id"`
	CountedBy  int64     `json:"counted_by"`
	Status     string    `json:"status"`
	Reason     string    `json:"reason"`
	CountedAt  time.Time `json:"counted_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type StockOpnameItem struct {
	ID               int64           `json:"id"`
	StockOpnameID    int64           `json:"stock_opname_id"`
	ProductID        int64           `json:"product_id"`
	ExpectedQuantity numeric.Decimal `json:"expected_quantity"`
	CountedQuantity  numeric.Decimal `json:"counted_quantity"`
	Difference       numeric.Decimal `json:"difference"`
	UnitCost         numeric.Decimal `json:"unit_cost"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type PurchaseOrder struct {
	ID              int64      `json:"id"`
	BusinessID      int64      `json:"business_id"`
	OutletID        int64      `json:"outlet_id"`
	SupplierID      int64      `json:"supplier_id"`
	CreatedBy       int64      `json:"created_by"`
	Number          string     `json:"number"`
	ReceivingStatus string     `json:"receiving_status"`
	PaymentStatus   string     `json:"payment_status"`
	Subtotal        int64      `json:"subtotal"`
	DiscountTotal   int64      `json:"discount_total" db:",default"`
	TaxTotal        int64      `json:"tax_total" db:",default"`
	Total           int64      `json:"total"`
	PaidTotal       int64      `json:"paid_total" db:",default"`
	ReturnedTotal   int64      `json:"returned_total" db:",default"`
	Note            *string    `json:"note"`
	OrderedAt       *time.Time `json:"ordered_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type PurchaseOrderItem struct {
	ID               int64           `json:"id"`
	PurchaseOrderID  int64           `json:"purchase_order_id"`
	ProductID        int64           `json:"product_id"`
	QuantityOrdered  numeric.Decimal `json:"quantity_ordered"`
	QuantityReceived numeric.Decimal `json:"quantity_received" db:",default"`
	QuantityReturned numeric.Decimal `json:"quantity_returned" db:",default"`
	UnitCost         int64           `json:"unit_cost"`
	DiscountAmount   int64           `json:"discount_amount" db:",default"`
	LineTotal        int64           `json:"line_total"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type GoodsReceipt struct {
	ID              int64     `json:"id"`
	PurchaseOrderID int64     `json:"purchase_order_id"`
	ReceivedBy      int64     `json:"received_by"`
	Number          string    `json:"number"`
	Note            *string   `json:"note"`
	ReceivedAt      time.Time `json:"received_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type GoodsReceiptItem struct {
	ID                  int64           `json:"id"`
	GoodsReceiptID      int64           `json:"goods_receipt_id"`
	PurchaseOrderItemID int64           `json:"purchase_order_item_id"`
	QuantityReceived    numeric.Decimal `json:"quantity_received"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

type PurchasePayment struct {
	ID              int64     `json:"id"`
	PurchaseOrderID int64     `json:"purchase_order_id"`
	RecordedBy      int64     `json:"recorded_by"`
	Amount          int64     `json:"amount"`
	Reference       *string   `json:"reference"`
	Note            *string   `json:"note"`
	PaidAt          time.Time `json:"paid_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PurchaseReturn struct {
	ID              int64     `json:"id"`
	PurchaseOrderID int64     `json:"purchase_order_id"`
	ProcessedBy     int64     `json:"processed_by"`
	Number          string    `json:"number"`
	Reason          string    `json:"reason"`
	Amount          int64     `json:"amount"`
	ReturnedAt      time.Time `json:"returned_at"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type PurchaseReturnItem struct {
	ID                  int64           `json:"id"`
	PurchaseReturnID    int64           `json:"purchase_return_id"`
	PurchaseOrderItemID int64           `json:"purchase_order_item_id"`
	Quantity            numeric.Decimal `json:"quantity"`
	Amount              int64           `json:"amount"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

type AuditLog struct {
	ID          int64          `json:"id"`
	UserID      *int64         `json:"user_id"`
	OutletID    *int64         `json:"outlet_id"`
	Event       string         `json:"event"`
	SubjectType *string        `json:"subject_type"`
	SubjectID   *int64         `json:"subject_id"`
	Details     map[string]any `json:"details"`
	IPAddress   *string        `json:"ip_address"`
	UserAgent   *string        `json:"user_agent"`
	CreatedAt   time.Time      `json:"created_at"`
}
