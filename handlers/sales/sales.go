package sales

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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

type Search struct {
	Q string `json:"q"`
}

type ReturnReceipt struct {
	ID            int64     `json:"id"`
	Number        string    `json:"number"`
	Reason        string    `json:"reason"`
	Amount        int64     `json:"amount"`
	ReturnedAt    time.Time `json:"returned_at"`
	PaymentMethod string    `json:"payment_method"`
	RecordedAs    string    `json:"recorded_as"`
	Reference     *string   `json:"reference"`
}

type ReturnLineReceipt struct {
	SaleReturnID int64           `json:"sale_return_id"`
	ProductName  string          `json:"product_name"`
	Quantity     numeric.Decimal `json:"quantity"`
	Restock      bool            `json:"restock"`
}

type VoidForm struct {
	Reason          string  `json:"reason"`
	PaymentMethodID int64   `json:"payment_method_id"`
	Reference       *string `json:"reference"`
}

func (f *VoidForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Min(5), rule.Max(500)),
		rule.Field(&f.PaymentMethodID, rule.Required, rule.Min(1)),
		rule.Field(&f.Reference, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	filters, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	query := db.Table("sales").WhereEq("outlet_id", outlet.ID)
	if q := strings.TrimSpace(filters.Q); q != "" {
		query = query.WhereLike("number", "%"+q+"%", false)
	}
	page, err := query.OrderByDesc("sold_at").Paginate[models.Sale](r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	canVoid := hasPermission(r, user.ID, outlet.ID, "sales.void")
	var paymentMethods []models.PaymentMethod
	if canVoid {
		paymentMethods, err = db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).OrderBy("name").Get[models.PaymentMethod](r)
		if err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("Sales/Index", inertia.Props{"sales": page, "search": filters.Q,
		"canRefund": hasPermission(r, user.ID, outlet.ID, "sales.refund"), "canVoid": canVoid, "paymentMethods": paymentMethods})
}

func Void(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "sales.void")
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(403)
	}
	saleID, err := r.PathInt("sale")
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[VoidForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Reason = strings.TrimSpace(form.Reason)
	if form.Reason == "" {
		return web.Invalid("reason", "Alasan pembatalan wajib diisi.")
	}
	var sale models.Sale
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		sale, err = model.Query[models.Sale]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).LockForUpdate().Find(ctx, saleID)
		if err != nil {
			return err
		}
		if sale.Status != "completed" {
			return voidError{"sale", "Hanya transaksi selesai yang belum pernah diretur dapat dibatalkan."}
		}
		returnCount, err := db.Table("sale_returns").WhereEq("sale_id", sale.ID).Count(ctx)
		if err != nil {
			return err
		}
		if returnCount > 0 {
			return voidError{"sale", "Transaksi yang memiliki riwayat retur tidak dapat dibatalkan sekaligus."}
		}
		method, err := db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).WhereEq("id", form.PaymentMethodID).WhereEq("is_active", true).First[models.PaymentMethod](ctx)
		if err != nil {
			return voidError{"payment_method_id", "Metode refund tidak tersedia."}
		}
		lines, err := db.Table("sale_items").WhereEq("sale_id", sale.ID).OrderBy("id").LockForUpdate().Get[models.SaleItem](ctx)
		if err != nil {
			return err
		}
		if len(lines) == 0 || sale.Total <= 0 {
			return voidError{"sale", "Transaksi ini tidak memiliki nilai yang dapat dibalik."}
		}
		now := date.Now(ctx)
		token := make([]byte, 6)
		if _, err := rand.Read(token); err != nil {
			return err
		}
		ret := models.SaleReturn{SaleID: sale.ID, ProcessedBy: user.ID,
			Number: "VOID-" + now.Format("20060102") + "-" + strings.ToUpper(hex.EncodeToString(token)),
			Reason: form.Reason, Amount: sale.Total, ReturnedAt: now}
		if err := model.Create(ctx, &ret); err != nil {
			return err
		}
		for _, line := range lines {
			restock := false
			if line.ProductID != nil {
				product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereEq("id", *line.ProductID).LockForUpdate().Find(ctx, *line.ProductID)
				if err != nil {
					if db.IsNotFound(err) {
						return voidError{"sale", "Produk transaksi tidak tersedia sehingga stok tidak dapat direkonsiliasi."}
					}
					return err
				}
				restock = product.StockTracked
			}
			returnItem := models.SaleReturnItem{SaleReturnID: ret.ID, SaleItemID: line.ID, Quantity: line.Quantity, LineSubtotal: line.LineTotal, Restock: restock}
			if err := model.Create(ctx, &returnItem); err != nil {
				return err
			}
			if !restock || line.ProductID == nil {
				continue
			}
			product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereEq("id", *line.ProductID).LockForUpdate().Find(ctx, *line.ProductID)
			if err != nil {
				return err
			}
			if product.TracksExpiry {
				if err := actions.RestoreAllExpiryBatches(ctx, line.ID); err != nil {
					return voidError{"sale", err.Error()}
				}
			}
			_, err = db.Table("inventories").InsertOrIgnore(ctx, db.Values{"product_id": *line.ProductID, "outlet_id": outlet.ID,
				"quantity": numeric.FromInt(0), "average_unit_cost": numeric.FromInt(0), "created_at": now, "updated_at": now})
			if err != nil {
				return err
			}
			stock, err := db.Table("inventories").WhereEq("product_id", *line.ProductID).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Inventory](ctx)
			if err != nil {
				return err
			}
			before := stock.Quantity
			next := before.Add(line.Quantity)
			value := before.Mul(stock.AverageUnitCost).Add(line.Quantity.Mul(numeric.FromInt(line.UnitCost)))
			stock.Quantity = next
			stock.AverageUnitCost = value.Div(next, 4)
			stock.UpdatedAt = now
			if err := model.Save(ctx, &stock); err != nil {
				return err
			}
			movement := models.InventoryMovement{ProductID: *line.ProductID, OutletID: outlet.ID, UserID: &user.ID, Kind: "sale_void",
				QuantityBefore: before, QuantityChange: line.Quantity, QuantityAfter: next, UnitCost: numeric.FromInt(line.UnitCost),
				ReferenceType: stringPointer("sale_return"), ReferenceID: &ret.ID, Reason: stringPointer(form.Reason)}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		if sale.CustomerID != nil && (sale.LoyaltyPointsEarned > 0 || sale.LoyaltyPointsRedeemed > 0) {
			if err := models.ApplyLoyaltyReversal(ctx, outlet.BusinessID, *sale.CustomerID, user.ID, sale.ID, ret.ID,
				sale.LoyaltyPointsRedeemed, sale.LoyaltyPointsEarned, sale.LoyaltyDiscountTotal); err != nil {
				if err == models.ErrLoyaltyReversalBalance {
					return voidError{"sale", "Poin yang sudah digunakan pelanggan harus dipulihkan sebelum transaksi dibatalkan."}
				}
				return err
			}
		}
		if method.Kind == "cash" {
			shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").LockForUpdate().First[models.CashierShift](ctx)
			if err != nil || shift.ExpectedCash < sale.Total {
				return voidError{"payment_method_id", "Refund tunai membutuhkan shift aktif dengan saldo kas yang cukup."}
			}
			shift.ExpectedCash -= sale.Total
			if err := model.Save(ctx, &shift); err != nil {
				return err
			}
			movement := models.CashMovement{ShiftID: shift.ID, UserID: user.ID, Kind: "out", Amount: sale.Total, Reason: "Pembatalan " + sale.Number}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		refund := models.Refund{SaleReturnID: ret.ID, PaymentMethodID: method.ID, RecordedBy: user.ID, Amount: sale.Total,
			Reference: form.Reference, RecordedAs: method.Kind, RefundedAt: now}
		if err := model.Create(ctx, &refund); err != nil {
			return err
		}
		sale.Status = "voided"
		if err := model.Save(ctx, &sale); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "sale.voided", SubjectType: stringPointer("sale"), SubjectID: &sale.ID,
			Details: map[string]any{"number": sale.Number, "refund": sale.Total, "reason": form.Reason, "sale_return_id": ret.ID}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(voidError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.Redirect("/sales/" + strconv.FormatInt(sale.ID, 10) + "/receipt")
}

func Receipt(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("sale")
	if err != nil {
		return web.Abort(404)
	}
	sale, err := model.Query[models.Sale]().WhereEq("outlet_id", outlet.ID).Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	if sale.CashierID != user.ID {
		allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "sales.view")
		if err != nil {
			return web.Fail(err)
		}
		if !allowed {
			return web.Abort(404)
		}
	}
	items, err := db.Table("sale_items").WhereEq("sale_id", sale.ID).OrderBy("id").Get[models.SaleItem](r)
	if err != nil {
		return web.Fail(err)
	}
	type receiptPayment struct {
		Name       string `json:"name"`
		Amount     int64  `json:"amount"`
		RecordedAs string `json:"recorded_as"`
	}
	payments, err := db.Table("sale_payments as sp").Join("payment_methods as pm", "pm.id", "=", "sp.payment_method_id").WhereEq("sp.sale_id", sale.ID).
		Select("pm.name as name", "sp.amount as amount", "sp.recorded_as as recorded_as").Get[receiptPayment](r)
	if err != nil {
		return web.Fail(err)
	}
	returns, err := db.Table("sale_returns as sr").Join("refunds as f", "f.sale_return_id", "=", "sr.id").
		Join("payment_methods as pm", "pm.id", "=", "f.payment_method_id").WhereEq("sr.sale_id", sale.ID).
		Select("sr.id as id", "sr.number as number", "sr.reason as reason", "sr.amount as amount", "sr.returned_at as returned_at", "pm.name as payment_method", "f.recorded_as as recorded_as", "f.reference as reference").OrderBy("sr.id").Get[ReturnReceipt](r)
	if err != nil {
		return web.Fail(err)
	}
	returnLines, err := db.Table("sale_return_items as sri").Join("sale_returns as sr", "sr.id", "=", "sri.sale_return_id").
		Join("sale_items as si", "si.id", "=", "sri.sale_item_id").WhereEq("sr.sale_id", sale.ID).
		Select("sri.sale_return_id as sale_return_id", "si.product_name as product_name", "sri.quantity as quantity", "sri.restock as restock").OrderBy("sri.id").Get[ReturnLineReceipt](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Sales/Receipt", inertia.Props{"sale": sale, "items": items, "payments": payments, "outlet": outlet, "returns": returns, "returnItems": returnLines})
}

func authorize(r *web.Request) (*models.User, models.Outlet, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, models.Outlet{}, web.Abort(401)
	}
	selected, _ := r.Session().Value[int64]("active_outlet_id")
	outlet, err := models.OutletForUser(r, user.ID, selected)
	if err != nil {
		return nil, models.Outlet{}, web.Abort(403)
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "sales.view")
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

func hasPermission(r *web.Request, userID, outletID int64, permission string) bool {
	allowed, err := models.HasPermissionAtOutlet(r, userID, outletID, permission)
	return err == nil && allowed
}

type voidError struct{ field, message string }

func (e voidError) Error() string { return e.message }

func stringPointer(value string) *string { return &value }
