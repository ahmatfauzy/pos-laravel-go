package purchases

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ItemInput struct {
	ProductID int64           `json:"product_id"`
	Quantity  numeric.Decimal `json:"quantity"`
	UnitCost  int64           `json:"unit_cost"`
}

type Form struct {
	SupplierID int64       `json:"supplier_id"`
	Items      []ItemInput `json:"items"`
	Note       *string     `json:"note"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SupplierID, rule.Required, rule.Min(1)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

type ReceiptItem struct {
	PurchaseOrderItemID int64           `json:"purchase_order_item_id"`
	QuantityReceived    numeric.Decimal `json:"quantity_received"`
	BatchNumber         string          `json:"batch_number"`
	ExpiresOn           string          `json:"expires_on"`
}

type ReceiptForm struct {
	Items []ReceiptItem `json:"items"`
	Note  *string       `json:"note"`
}

func (f *ReceiptForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)), rule.Field(&f.Note, rule.Max(1000)))
}

type PaymentForm struct {
	Amount    int64   `json:"amount"`
	Reference *string `json:"reference"`
	Note      *string `json:"note"`
}

type PurchaseReturnLineInput struct {
	PurchaseOrderItemID int64           `json:"purchase_order_item_id"`
	Quantity            numeric.Decimal `json:"quantity"`
}

type PurchaseReturnForm struct {
	Items  []PurchaseReturnLineInput `json:"items"`
	Reason string                    `json:"reason"`
}

func (f *PurchaseReturnForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Reason, rule.Required, rule.Min(3), rule.Max(500)),
	)
}

type PurchaseItemView struct {
	ID               int64           `json:"id"`
	PurchaseOrderID  int64           `json:"purchase_order_id"`
	ProductID        int64           `json:"product_id"`
	ProductName      string          `json:"product_name"`
	TracksExpiry     bool            `json:"tracks_expiry"`
	QuantityOrdered  numeric.Decimal `json:"quantity_ordered"`
	QuantityReceived numeric.Decimal `json:"quantity_received"`
	QuantityReturned numeric.Decimal `json:"quantity_returned"`
	UnitCost         int64           `json:"unit_cost"`
	LineTotal        int64           `json:"line_total"`
}

func (f *PaymentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Amount, rule.Required, rule.Min(1)), rule.Field(&f.Reference, rule.Max(255)), rule.Field(&f.Note, rule.Max(1000)))
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "purchasing.view")
	if denied != nil {
		return denied
	}
	orders, err := db.Table("purchase_orders").WhereEq("outlet_id", outlet.ID).OrderByDesc("id").Paginate[models.PurchaseOrder](r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	suppliers, err := db.Table("suppliers").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).OrderBy("name").Get[models.Supplier](r)
	if err != nil {
		return web.Fail(err)
	}
	products, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).WhereNull("deleted_at").OrderBy("name").Get[models.Product](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Purchases/Index", inertia.Props{"orders": orders, "suppliers": suppliers, "products": products, "canManage": permitted(r, user.ID, outlet.ID, "purchasing.manage"), "canReceive": permitted(r, user.ID, outlet.ID, "purchasing.receive")})
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "purchasing.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Items) == 0 {
		return web.Invalid("items", "Purchase order harus memiliki produk.")
	}
	if ok, err := db.Table("suppliers").WhereEq("business_id", outlet.BusinessID).WhereEq("id", form.SupplierID).WhereEq("is_active", true).Exists(r); err != nil {
		return web.Fail(err)
	} else if !ok {
		return web.Invalid("supplier_id", "Supplier tidak tersedia.")
	}
	seen := map[int64]bool{}
	for _, item := range form.Items {
		if item.ProductID < 1 || item.Quantity.Sign() <= 0 || item.Quantity.Scale() > 3 || item.UnitCost < 0 || seen[item.ProductID] {
			return web.Invalid("items", "Produk harus unik, kuantitas positif, dan harga beli tidak negatif.")
		}
		seen[item.ProductID] = true
	}
	var subtotal int64
	for _, item := range form.Items {
		valid, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("id", item.ProductID).WhereEq("is_active", true).WhereNull("deleted_at").Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if !valid {
			return web.Invalid("items", "Salah satu produk tidak tersedia.")
		}
		lineTotal, err := amountForQuantity(item.UnitCost, item.Quantity)
		if err != nil || subtotal > math.MaxInt64-lineTotal {
			return web.Invalid("items", "Total purchase order melebihi batas perhitungan.")
		}
		subtotal += lineTotal
	}
	random, err := randomHex(5)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	order := models.PurchaseOrder{BusinessID: outlet.BusinessID, OutletID: outlet.ID, SupplierID: form.SupplierID, CreatedBy: user.ID,
		Number: "PO-" + now.Format("20060102") + "-" + strings.ToUpper(random), ReceivingStatus: "ordered", PaymentStatus: "unpaid", Subtotal: subtotal, Total: subtotal,
		Note: trim(form.Note), OrderedAt: &now}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &order); err != nil {
			return err
		}
		for _, item := range form.Items {
			lineTotal, err := amountForQuantity(item.UnitCost, item.Quantity)
			if err != nil {
				return err
			}
			line := models.PurchaseOrderItem{PurchaseOrderID: order.ID, ProductID: item.ProductID, QuantityOrdered: item.Quantity, UnitCost: item.UnitCost, LineTotal: lineTotal}
			if err := model.Create(ctx, &line); err != nil {
				return err
			}
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "purchase_order.ordered", SubjectType: stringPtr("purchase_order"), SubjectID: &order.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/purchases/" + strconv.FormatInt(order.ID, 10))
}

func Show(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "purchasing.view")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("order")
	if err != nil {
		return web.Abort(404)
	}
	order, err := model.Query[models.PurchaseOrder]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	items, err := db.Table("purchase_order_items as poi").Join("products as p", "p.id", "=", "poi.product_id").WhereEq("poi.purchase_order_id", order.ID).
		Select("poi.id as id", "poi.purchase_order_id as purchase_order_id", "poi.product_id as product_id", "p.name as product_name", "p.tracks_expiry as tracks_expiry", "poi.quantity_ordered as quantity_ordered", "poi.quantity_received as quantity_received", "poi.quantity_returned as quantity_returned", "poi.unit_cost as unit_cost", "poi.line_total as line_total").OrderBy("p.name").Get[PurchaseItemView](r)
	if err != nil {
		return web.Fail(err)
	}
	receipts, err := db.Table("goods_receipts").WhereEq("purchase_order_id", order.ID).OrderByDesc("received_at").Get[models.GoodsReceipt](r)
	if err != nil {
		return web.Fail(err)
	}
	returns, err := db.Table("purchase_returns").WhereEq("purchase_order_id", order.ID).OrderByDesc("returned_at").Get[models.PurchaseReturn](r)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := db.Table("purchase_payments").WhereEq("purchase_order_id", order.ID).OrderByDesc("paid_at").Get[models.PurchasePayment](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Purchases/Show", inertia.Props{"order": order, "items": items, "receipts": receipts, "returns": returns,
		"netDue": max(order.Total-order.PaidTotal-order.ReturnedTotal, 0), "supplierCredit": max(order.PaidTotal+order.ReturnedTotal-order.Total, 0),
		"payments": payments, "canManage": permitted(r, user.ID, outlet.ID, "purchasing.manage"), "canReceive": permitted(r, user.ID, outlet.ID, "purchasing.receive")})
}

func Return(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "purchasing.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("order")
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[PurchaseReturnForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Items) == 0 {
		return web.Invalid("items", "Pilih jumlah barang yang akan diretur.")
	}
	form.Reason = strings.TrimSpace(form.Reason)
	var order models.PurchaseOrder
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		order, err = model.Query[models.PurchaseOrder]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if order.ReceivingStatus == "cancelled" || order.ReceivingStatus == "draft" || order.ReceivingStatus == "ordered" {
			return purchaseError{"items", "Barang hanya dapat diretur setelah ada penerimaan."}
		}
		seen := map[int64]bool{}
		type preparedLine struct {
			item    models.PurchaseOrderItem
			product models.Product
			stock   models.Inventory
			qty     numeric.Decimal
			amount  int64
		}
		prepared := make([]preparedLine, 0, len(form.Items))
		var returnAmount int64
		for _, input := range form.Items {
			if input.PurchaseOrderItemID < 1 || input.Quantity.Sign() <= 0 || input.Quantity.Scale() > 3 || seen[input.PurchaseOrderItemID] {
				return purchaseError{"items", "Kuantitas retur harus positif dan item tidak boleh duplikat."}
			}
			seen[input.PurchaseOrderItemID] = true
			item, err := model.Query[models.PurchaseOrderItem]().WhereEq("purchase_order_id", order.ID).LockForUpdate().Find(ctx, input.PurchaseOrderItemID)
			if err != nil {
				return purchaseError{"items", "Item purchase order tidak ditemukan."}
			}
			remaining := item.QuantityReceived.Sub(item.QuantityReturned)
			if input.Quantity.Cmp(remaining) > 0 {
				return purchaseError{"items", "Kuantitas retur melebihi barang yang sudah diterima dan belum diretur."}
			}
			product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).LockForUpdate().Find(ctx, item.ProductID)
			if err != nil {
				return err
			}
			var stock models.Inventory
			if product.StockTracked {
				stock, err = db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Inventory](ctx)
				if err != nil {
					if db.IsNotFound(err) {
						return purchaseError{"items", "Stok tersedia tidak cukup untuk meretur jumlah tersebut."}
					}
					return err
				}
				if stock.Quantity.Cmp(input.Quantity) < 0 {
					return purchaseError{"items", "Stok tersedia tidak cukup untuk meretur jumlah tersebut."}
				}
			}
			amount, err := amountForQuantity(item.UnitCost, input.Quantity)
			if err != nil || returnAmount > math.MaxInt64-amount {
				return purchaseError{"items", "Nilai retur melebihi batas perhitungan."}
			}
			returnAmount += amount
			prepared = append(prepared, preparedLine{item: item, product: product, stock: stock, qty: input.Quantity, amount: amount})
		}
		if returnAmount > order.Total-order.ReturnedTotal {
			return purchaseError{"items", "Nilai retur melebihi sisa nilai purchase order."}
		}
		random, err := randomHex(5)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		purchaseReturn := models.PurchaseReturn{PurchaseOrderID: order.ID, ProcessedBy: user.ID,
			Number: "PR-" + now.Format("20060102") + "-" + strings.ToUpper(random), Reason: form.Reason, Amount: returnAmount, ReturnedAt: now}
		if err := model.Create(ctx, &purchaseReturn); err != nil {
			return err
		}
		for _, line := range prepared {
			line.item.QuantityReturned = line.item.QuantityReturned.Add(line.qty)
			if err := model.Save(ctx, &line.item); err != nil {
				return err
			}
			returnLine := models.PurchaseReturnItem{PurchaseReturnID: purchaseReturn.ID, PurchaseOrderItemID: line.item.ID, Quantity: line.qty, Amount: line.amount}
			if err := model.Create(ctx, &returnLine); err != nil {
				return err
			}
			if line.product.StockTracked {
				if line.product.TracksExpiry {
					if err := actions.ConsumePurchaseExpiryBatches(ctx, line.item.ID, line.product.ID, outlet.ID, line.qty); err != nil {
						return purchaseError{"items", err.Error()}
					}
				}
				before := line.stock.Quantity
				movementCost := line.stock.AverageUnitCost
				line.stock.Quantity = line.stock.Quantity.Sub(line.qty)
				if line.stock.Quantity.IsZero() {
					line.stock.AverageUnitCost = numeric.FromInt(0)
				}
				if err := model.Save(ctx, &line.stock); err != nil {
					return err
				}
				refType := "purchase_return"
				reason := "Retur " + purchaseReturn.Number + ": " + form.Reason
				movement := models.InventoryMovement{ProductID: line.product.ID, OutletID: outlet.ID, UserID: &user.ID,
					Kind: "purchase_return", QuantityBefore: before, QuantityChange: line.qty.Neg(), QuantityAfter: line.stock.Quantity,
					UnitCost: movementCost, ReferenceType: &refType, ReferenceID: &purchaseReturn.ID, Reason: &reason}
				if err := model.Create(ctx, &movement); err != nil {
					return err
				}
			}
		}
		order.ReturnedTotal += returnAmount
		if order.PaidTotal+order.ReturnedTotal >= order.Total {
			order.PaymentStatus = "paid"
		} else if order.PaidTotal > 0 {
			order.PaymentStatus = "partial"
		} else {
			order.PaymentStatus = "unpaid"
		}
		if err := model.Save(ctx, &order); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "purchase_order.returned", SubjectType: stringPtr("purchase_return"), SubjectID: &purchaseReturn.ID,
			Details: map[string]any{"purchase_order_id": order.ID, "amount": returnAmount, "reason": form.Reason}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(purchaseError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.Redirect("/purchases/" + strconv.FormatInt(order.ID, 10))
}

func Receive(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "purchasing.receive")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("order")
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[ReceiptForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Items) == 0 {
		return web.Invalid("items", "Masukkan jumlah barang yang diterima.")
	}
	var order models.PurchaseOrder
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		var err error
		order, err = model.Query[models.PurchaseOrder]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if order.ReceivingStatus == "cancelled" || order.ReceivingStatus == "draft" || order.ReceivingStatus == "received" {
			return purchaseError{"items", "Purchase order ini tidak dapat menerima barang lagi."}
		}
		seen := map[int64]bool{}
		for _, input := range form.Items {
			if input.PurchaseOrderItemID < 1 || input.QuantityReceived.Sign() <= 0 || input.QuantityReceived.Scale() > 3 || seen[input.PurchaseOrderItemID] {
				return purchaseError{"items", "Kuantitas penerimaan harus positif dan item tidak boleh duplikat."}
			}
			seen[input.PurchaseOrderItemID] = true
		}
		random, err := randomHex(5)
		if err != nil {
			return err
		}
		now := time.Now()
		receipt := models.GoodsReceipt{PurchaseOrderID: order.ID, ReceivedBy: user.ID, Number: "GR-" + now.Format("20060102") + "-" + strings.ToUpper(random), Note: trim(form.Note), ReceivedAt: now}
		if err := model.Create(ctx, &receipt); err != nil {
			return err
		}
		for _, input := range form.Items {
			item, err := model.Query[models.PurchaseOrderItem]().WhereEq("purchase_order_id", order.ID).LockForUpdate().Find(ctx, input.PurchaseOrderItemID)
			if err != nil {
				return purchaseError{"items", "Item purchase order tidak ditemukan."}
			}
			remaining := item.QuantityOrdered.Sub(item.QuantityReceived)
			if input.QuantityReceived.Cmp(remaining) > 0 {
				return purchaseError{"items", "Jumlah yang diterima melebihi sisa pesanan."}
			}
			product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).LockForUpdate().Find(ctx, item.ProductID)
			if err != nil {
				return err
			}
			batchNumber := strings.TrimSpace(input.BatchNumber)
			var expiresOn *time.Time
			if product.TracksExpiry {
				if strings.TrimSpace(input.ExpiresOn) == "" {
					return purchaseError{"items", "Tanggal kedaluwarsa wajib diisi untuk produk yang melacak batch."}
				}
				parsedDate, err := time.Parse("2006-01-02", strings.TrimSpace(input.ExpiresOn))
				if err != nil {
					return purchaseError{"items", "Tanggal kedaluwarsa harus menggunakan format tanggal yang valid."}
				}
				expiresOn = &parsedDate
			} else if batchNumber != "" || strings.TrimSpace(input.ExpiresOn) != "" {
				return purchaseError{"items", "Aktifkan pelacakan batch pada produk sebelum mencatat nomor batch atau kedaluwarsa."}
			}
			if product.StockTracked {
				now := time.Now()
				_, err = db.Table("inventories").InsertOrIgnore(ctx, db.Values{"product_id": product.ID, "outlet_id": outlet.ID, "quantity": numeric.FromInt(0), "average_unit_cost": numeric.FromInt(0), "created_at": now, "updated_at": now})
				if err != nil {
					return err
				}
				stock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Inventory](ctx)
				if err != nil {
					return err
				}
				before := stock.Quantity
				value := before.Mul(stock.AverageUnitCost).Add(input.QuantityReceived.Mul(numeric.FromInt(item.UnitCost)))
				stock.Quantity = before.Add(input.QuantityReceived)
				if stock.Quantity.Sign() > 0 {
					stock.AverageUnitCost = value.Div(stock.Quantity, 4)
				}
				if err := model.Save(ctx, &stock); err != nil {
					return err
				}
				movement := models.InventoryMovement{ProductID: product.ID, OutletID: outlet.ID, UserID: &user.ID, Kind: "purchase_receipt", QuantityBefore: before, QuantityChange: input.QuantityReceived, QuantityAfter: stock.Quantity, UnitCost: numeric.FromInt(item.UnitCost), ReferenceType: stringPtr("goods_receipt"), ReferenceID: &receipt.ID}
				if err := model.Create(ctx, &movement); err != nil {
					return err
				}
			}
			item.QuantityReceived = item.QuantityReceived.Add(input.QuantityReceived)
			if err := model.Save(ctx, &item); err != nil {
				return err
			}
			receiptItem := models.GoodsReceiptItem{GoodsReceiptID: receipt.ID, PurchaseOrderItemID: item.ID, QuantityReceived: input.QuantityReceived}
			if err := model.Create(ctx, &receiptItem); err != nil {
				return err
			}
			if product.TracksExpiry && product.StockTracked {
				var batchNumberPointer *string
				if batchNumber != "" {
					batchNumberPointer = &batchNumber
				}
				if err := actions.AddExpiryBatch(ctx, product.ID, outlet.ID, &item.ID, &receiptItem.ID, batchNumberPointer, expiresOn,
					input.QuantityReceived, numeric.FromInt(item.UnitCost)); err != nil {
					return err
				}
			}
		}
		remaining, err := db.Table("purchase_order_items").WhereEq("purchase_order_id", order.ID).WhereColumn("quantity_received", "<", "quantity_ordered").Exists(ctx)
		if err != nil {
			return err
		}
		if remaining {
			order.ReceivingStatus = "partially_received"
		} else {
			order.ReceivingStatus = "received"
		}
		if err := model.Save(ctx, &order); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "purchase_order.received", SubjectType: stringPtr("purchase_order"), SubjectID: &order.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(purchaseError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/purchases/" + strconv.FormatInt(order.ID, 10))
}

func Pay(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "purchasing.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("order")
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[PaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	var order models.PurchaseOrder
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		order, err = model.Query[models.PurchaseOrder]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		netDue := order.Total - order.ReturnedTotal - order.PaidTotal
		if order.ReceivingStatus == "cancelled" || netDue <= 0 || form.Amount > netDue {
			return purchaseError{"amount", "Pembayaran melebihi sisa utang purchase order."}
		}
		payment := models.PurchasePayment{PurchaseOrderID: order.ID, RecordedBy: user.ID, Amount: form.Amount, Reference: trim(form.Reference), Note: trim(form.Note)}
		if err := model.Create(ctx, &payment); err != nil {
			return err
		}
		order.PaidTotal += form.Amount
		if order.PaidTotal+order.ReturnedTotal >= order.Total {
			order.PaymentStatus = "paid"
		} else {
			order.PaymentStatus = "partial"
		}
		if err := model.Save(ctx, &order); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "purchase_order.payment_recorded", SubjectType: stringPtr("purchase_order"), SubjectID: &order.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(purchaseError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/purchases/" + strconv.FormatInt(order.ID, 10))
}

func Cancel(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "purchasing.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("order")
	if err != nil {
		return web.Abort(404)
	}
	var order models.PurchaseOrder
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		order, err = model.Query[models.PurchaseOrder]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if order.ReceivingStatus != "ordered" || order.PaidTotal > 0 {
			return purchaseError{"order", "Pesanan yang sudah dibayar atau diterima tidak dapat dibatalkan."}
		}
		order.ReceivingStatus = "cancelled"
		if err := model.Save(ctx, &order); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "purchase_order.cancelled", SubjectType: stringPtr("purchase_order"), SubjectID: &order.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(purchaseError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/purchases/" + strconv.FormatInt(order.ID, 10))
}

func authorize(r *web.Request, permission string) (*models.User, models.Outlet, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, models.Outlet{}, web.Abort(401)
	}
	selected, _ := r.Session().Value[int64]("active_outlet_id")
	outlet, err := models.OutletForUser(r, user.ID, selected)
	if err != nil {
		return nil, models.Outlet{}, web.Abort(403)
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, permission)
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

func permitted(r *web.Request, userID, outletID int64, permission string) bool {
	allowed, err := models.HasPermissionAtOutlet(r, userID, outletID, permission)
	return err == nil && allowed
}

func amountForQuantity(unitCost int64, quantity numeric.Decimal) (int64, error) {
	return strconv.ParseInt(numeric.FromInt(unitCost).Mul(quantity).Round(0).String(), 10, 64)
}

func randomHex(bytes int) (string, error) {
	value := make([]byte, bytes)
	if _, err := rand.Read(value); err != nil {
		return "", err
	}
	return hex.EncodeToString(value), nil
}
func trim(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return nil
	}
	return &text
}
func stringPtr(value string) *string { return &value }

type purchaseError struct{ field, message string }

func (e purchaseError) Error() string { return e.message }
