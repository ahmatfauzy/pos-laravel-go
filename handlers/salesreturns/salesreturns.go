package salesreturns

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"math"
	"strconv"
	"strings"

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
	SaleItemID int64           `json:"sale_item_id"`
	Quantity   numeric.Decimal `json:"quantity"`
	Restock    bool            `json:"restock"`
}

type Form struct {
	Reason          string      `json:"reason"`
	PaymentMethodID int64       `json:"payment_method_id"`
	Reference       *string     `json:"reference"`
	Items           []ItemInput `json:"items"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)),
		rule.Field(&f.PaymentMethodID, rule.Required, rule.Min(1)),
		rule.Field(&f.Reference, rule.Max(255)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)),
	)
}

type ItemView struct {
	ID          int64           `json:"id"`
	ProductID   *int64          `json:"product_id"`
	ProductName string          `json:"product_name"`
	SKU         string          `json:"sku"`
	Quantity    numeric.Decimal `json:"quantity"`
	UnitPrice   int64           `json:"unit_price"`
	LineTotal   int64           `json:"line_total"`
	Returned    numeric.Decimal `json:"returned"`
	Remaining   numeric.Decimal `json:"remaining"`
}

type ReturnItemView struct {
	SaleReturnID int64           `json:"sale_return_id"`
	SaleItemID   int64           `json:"sale_item_id"`
	Quantity     numeric.Decimal `json:"quantity"`
	LineSubtotal int64           `json:"line_subtotal"`
}

func Create(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "sales.refund")
	if denied != nil {
		return denied
	}
	saleID, err := r.PathInt("sale")
	if err != nil {
		return web.Abort(404)
	}
	sale, err := model.Query[models.Sale]().WhereEq("outlet_id", outlet.ID).WhereEq("business_id", outlet.BusinessID).Find(r, saleID)
	if err != nil || (sale.Status != "completed" && sale.Status != "partially_returned") {
		return web.Abort(404)
	}
	items, err := db.Table("sale_items").WhereEq("sale_id", sale.ID).OrderBy("id").Get[models.SaleItem](r)
	if err != nil {
		return web.Fail(err)
	}
	previous, err := db.Table("sale_return_items as sri").Join("sale_returns as sr", "sr.id", "=", "sri.sale_return_id").
		WhereEq("sr.sale_id", sale.ID).Select("sri.sale_return_id as sale_return_id", "sri.sale_item_id as sale_item_id", "sri.quantity as quantity", "sri.line_subtotal as line_subtotal").Get[ReturnItemView](r)
	if err != nil {
		return web.Fail(err)
	}
	returned := make(map[int64]numeric.Decimal, len(items))
	for _, item := range previous {
		returned[item.SaleItemID] = returned[item.SaleItemID].Add(item.Quantity)
	}
	lines := make([]ItemView, 0, len(items))
	for _, item := range items {
		qty := returned[item.ID]
		lines = append(lines, ItemView{ID: item.ID, ProductID: item.ProductID, ProductName: item.ProductName, SKU: item.SKU,
			Quantity: item.Quantity, UnitPrice: item.UnitPrice, LineTotal: item.LineTotal, Returned: qty, Remaining: item.Quantity.Sub(qty)})
	}
	methods, err := db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).OrderBy("name").Get[models.PaymentMethod](r)
	if err != nil {
		return web.Fail(err)
	}
	if !permitted(r, user.ID, outlet.ID, "sales.refund") {
		return web.Abort(403)
	}
	return inertia.Render("Sales/Return", inertia.Props{"sale": sale, "items": lines, "paymentMethods": methods})
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "sales.refund")
	if denied != nil {
		return denied
	}
	saleID, err := r.PathInt("sale")
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Reason = strings.TrimSpace(form.Reason)
	if form.Reason == "" || len(form.Items) == 0 {
		return web.Invalid("items", "Pilih barang yang dikembalikan dan isi alasan retur.")
	}
	var sale models.Sale
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		var err error
		sale, err = model.Query[models.Sale]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).LockForUpdate().Find(ctx, saleID)
		if err != nil {
			return err
		}
		if sale.Status != "completed" && sale.Status != "partially_returned" {
			return returnError{"items", "Transaksi ini tidak dapat diretur lagi."}
		}
		method, err := db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).WhereEq("id", form.PaymentMethodID).WhereEq("is_active", true).First[models.PaymentMethod](ctx)
		if err != nil {
			return returnError{"payment_method_id", "Metode refund tidak tersedia."}
		}
		lines, err := db.Table("sale_items").WhereEq("sale_id", sale.ID).OrderBy("id").LockForUpdate().Get[models.SaleItem](ctx)
		if err != nil {
			return err
		}
		lineByID := make(map[int64]models.SaleItem, len(lines))
		for _, line := range lines {
			lineByID[line.ID] = line
		}
		previous, err := db.Table("sale_return_items as sri").Join("sale_returns as sr", "sr.id", "=", "sri.sale_return_id").
			WhereEq("sr.sale_id", sale.ID).Select("sri.sale_return_id as sale_return_id", "sri.sale_item_id as sale_item_id", "sri.quantity as quantity", "sri.line_subtotal as line_subtotal").Get[ReturnItemView](ctx)
		if err != nil {
			return err
		}
		returnedQty := make(map[int64]numeric.Decimal, len(lines))
		var previouslyReturnedSubtotal int64
		for _, item := range previous {
			returnedQty[item.SaleItemID] = returnedQty[item.SaleItemID].Add(item.Quantity)
			if previouslyReturnedSubtotal > math.MaxInt64-item.LineSubtotal {
				return returnError{"items", "Nilai retur melebihi batas perhitungan."}
			}
			previouslyReturnedSubtotal += item.LineSubtotal
		}
		previousReturns, err := db.Table("sale_returns").WhereEq("sale_id", sale.ID).Get[models.SaleReturn](ctx)
		if err != nil {
			return err
		}
		var previousRefund int64
		for _, previousReturn := range previousReturns {
			if previousRefund > math.MaxInt64-previousReturn.Amount {
				return returnError{"items", "Nilai refund melebihi batas perhitungan."}
			}
			previousRefund += previousReturn.Amount
		}

		seen := make(map[int64]bool, len(form.Items))
		var returnSubtotal int64
		for _, input := range form.Items {
			line, ok := lineByID[input.SaleItemID]
			if !ok || seen[input.SaleItemID] || input.Quantity.Sign() <= 0 || input.Quantity.Scale() > 3 {
				return returnError{"items", "Item retur tidak valid atau duplikat."}
			}
			seen[input.SaleItemID] = true
			if input.Quantity.Cmp(line.Quantity.Sub(returnedQty[line.ID])) > 0 {
				return returnError{"items", "Jumlah retur melebihi sisa kuantitas yang dapat dikembalikan."}
			}
			if line.ProductID == nil && input.Restock {
				return returnError{"items", "Produk yang sudah diarsipkan tidak dapat dikembalikan ke stok."}
			}
			lineSubtotal, err := amountForQuantity(line.LineTotal, input.Quantity.Div(line.Quantity, 8))
			if err != nil || returnSubtotal > math.MaxInt64-lineSubtotal {
				return returnError{"items", "Nilai barang retur melebihi batas perhitungan."}
			}
			returnSubtotal += lineSubtotal
		}
		netSubtotal := sale.Subtotal - sale.DiscountTotal
		if returnSubtotal <= 0 || netSubtotal <= 0 || previousRefund >= sale.Total {
			return returnError{"items", "Tidak ada nilai transaksi tersisa untuk direfund."}
		}
		if previouslyReturnedSubtotal > math.MaxInt64-returnSubtotal {
			return returnError{"items", "Nilai retur melebihi batas perhitungan."}
		}
		cumulativeSubtotal := previouslyReturnedSubtotal + returnSubtotal
		targetRefund, err := amountForQuantity(sale.Total, numeric.FromInt(cumulativeSubtotal).Div(numeric.FromInt(netSubtotal), 8))
		if err != nil {
			return err
		}
		if targetRefund > sale.Total {
			targetRefund = sale.Total
		}
		refundAmount := targetRefund - previousRefund
		if refundAmount <= 0 || refundAmount > sale.Total-previousRefund {
			return returnError{"items", "Nilai refund tidak valid."}
		}

		random, err := randomHex(6)
		if err != nil {
			return err
		}
		now := date.Now(ctx)
		ret := models.SaleReturn{SaleID: sale.ID, ProcessedBy: user.ID, Number: "RET-" + now.Format("20060102") + "-" + strings.ToUpper(random), Reason: form.Reason, Amount: refundAmount, ReturnedAt: now}
		if err := model.Create(ctx, &ret); err != nil {
			return err
		}
		if sale.CustomerID != nil && (sale.LoyaltyPointsEarned > 0 || sale.LoyaltyPointsRedeemed > 0) {
			transactions, err := db.Table("loyalty_transactions").WhereEq("sale_id", sale.ID).Get[models.LoyaltyTransaction](ctx)
			if err != nil {
				return err
			}
			var reversedEarned, restoredRedeemed, restoredAmount int64
			for _, transaction := range transactions {
				switch transaction.Kind {
				case "earned_reversed":
					reversedEarned -= transaction.PointsChange
				case "redeemed_restored":
					restoredRedeemed += transaction.PointsChange
					restoredAmount += transaction.Amount
				}
			}
			ratio := numeric.FromInt(cumulativeSubtotal).Div(numeric.FromInt(netSubtotal), 8)
			targetReversed, err := amountForQuantity(sale.LoyaltyPointsEarned, ratio)
			if err != nil {
				return err
			}
			targetRestored, err := amountForQuantity(sale.LoyaltyPointsRedeemed, ratio)
			if err != nil {
				return err
			}
			targetRestoredAmount, err := amountForQuantity(sale.LoyaltyDiscountTotal, ratio)
			if err != nil {
				return err
			}
			reverseDelta := targetReversed - reversedEarned
			restoreDelta := targetRestored - restoredRedeemed
			restoreAmount := targetRestoredAmount - restoredAmount
			if reverseDelta < 0 {
				reverseDelta = 0
			}
			if restoreDelta < 0 {
				restoreDelta = 0
			}
			if restoreAmount < 0 {
				restoreAmount = 0
			}
			if err := models.ApplyLoyaltyReversal(ctx, outlet.BusinessID, *sale.CustomerID, user.ID, sale.ID, ret.ID,
				restoreDelta, reverseDelta, restoreAmount); err != nil {
				if err == models.ErrLoyaltyReversalBalance {
					return returnError{"items", "Saldo poin pelanggan tidak cukup untuk membalik poin transaksi ini."}
				}
				return err
			}
		}
		for _, input := range form.Items {
			line := lineByID[input.SaleItemID]
			lineSubtotal, err := amountForQuantity(line.LineTotal, input.Quantity.Div(line.Quantity, 8))
			if err != nil {
				return err
			}
			item := models.SaleReturnItem{SaleReturnID: ret.ID, SaleItemID: line.ID, Quantity: input.Quantity, LineSubtotal: lineSubtotal, Restock: input.Restock}
			if err := model.Create(ctx, &item); err != nil {
				return err
			}
			if !input.Restock {
				continue
			}
			product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereEq("id", *line.ProductID).LockForUpdate().Find(ctx, *line.ProductID)
			if err != nil {
				return returnError{"items", "Produk tidak tersedia untuk dikembalikan ke stok."}
			}
			if !product.StockTracked {
				return returnError{"items", "Produk ini tidak menggunakan pelacakan stok."}
			}
			if product.TracksExpiry {
				if err := actions.RestoreExpiryBatches(ctx, item); err != nil {
					return returnError{"items", err.Error()}
				}
			}
			_, err = db.Table("inventories").InsertOrIgnore(ctx, db.Values{"product_id": product.ID, "outlet_id": outlet.ID, "quantity": numeric.FromInt(0), "average_unit_cost": numeric.FromInt(0), "created_at": now, "updated_at": now})
			if err != nil {
				return err
			}
			stock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Inventory](ctx)
			if err != nil {
				return err
			}
			before := stock.Quantity
			nextQty := before.Add(input.Quantity)
			oldValue := before.Mul(stock.AverageUnitCost)
			returnValue := input.Quantity.Mul(numeric.FromInt(line.UnitCost))
			stock.Quantity = nextQty
			stock.AverageUnitCost = oldValue.Add(returnValue).Div(nextQty, 6).Round(0)
			stock.UpdatedAt = now
			if err := model.Save(ctx, &stock); err != nil {
				return err
			}
			movement := models.InventoryMovement{ProductID: product.ID, OutletID: outlet.ID, UserID: &user.ID, Kind: "sale_return",
				QuantityBefore: before, QuantityChange: input.Quantity, QuantityAfter: nextQty, UnitCost: numeric.FromInt(line.UnitCost),
				ReferenceType: stringPtr("sale_return"), ReferenceID: &ret.ID, Reason: stringPtr(form.Reason)}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		if method.Kind == "cash" {
			shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").LockForUpdate().First[models.CashierShift](ctx)
			if err != nil || shift.ExpectedCash < refundAmount {
				return returnError{"payment_method_id", "Refund tunai membutuhkan shift aktif dengan saldo kas yang cukup."}
			}
			shift.ExpectedCash -= refundAmount
			if err := model.Save(ctx, &shift); err != nil {
				return err
			}
			movement := models.CashMovement{ShiftID: shift.ID, UserID: user.ID, Kind: "out", Amount: refundAmount, Reason: "Refund " + ret.Number}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		refund := models.Refund{SaleReturnID: ret.ID, PaymentMethodID: method.ID, RecordedBy: user.ID, Amount: refundAmount, Reference: trim(form.Reference), RecordedAs: method.Kind, RefundedAt: now}
		if err := model.Create(ctx, &refund); err != nil {
			return err
		}
		allReturned := true
		for _, line := range lines {
			qty := returnedQty[line.ID]
			for _, input := range form.Items {
				if input.SaleItemID == line.ID {
					qty = qty.Add(input.Quantity)
				}
			}
			if qty.Cmp(line.Quantity) < 0 {
				allReturned = false
				break
			}
		}
		if allReturned {
			sale.Status = "returned"
		} else {
			sale.Status = "partially_returned"
		}
		if err := model.Save(ctx, &sale); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "sale.returned", SubjectType: stringPtr("sale_return"), SubjectID: &ret.ID,
			Details: map[string]any{"sale_id": sale.ID, "number": ret.Number, "amount": refundAmount, "reason": form.Reason}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(returnError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/sales/" + strconv.FormatInt(sale.ID, 10) + "/receipt")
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

func amountForQuantity(unitAmount int64, quantity numeric.Decimal) (int64, error) {
	return strconv.ParseInt(numeric.FromInt(unitAmount).Mul(quantity).Round(0).String(), 10, 64)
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

type returnError struct{ field, message string }

func (e returnError) Error() string { return e.message }
