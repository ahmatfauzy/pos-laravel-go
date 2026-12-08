package pos

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type CatalogProduct struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	SKU             string          `json:"sku"`
	Barcode         *string         `json:"barcode"`
	ImageURL        *string         `json:"image_url"`
	CategoryID      *int64          `json:"category_id"`
	ParentProductID *int64          `json:"parent_product_id"`
	VariantLabel    *string         `json:"variant_label"`
	SellingPrice    int64           `json:"selling_price"`
	MinimumStock    numeric.Decimal `json:"minimum_stock"`
	StockTracked    bool            `json:"stock_tracked"`
	IsActive        bool            `json:"is_active"`
	Quantity        numeric.Decimal `json:"quantity"`
}

type HeldLine struct {
	Product  CatalogProduct  `json:"product"`
	Quantity numeric.Decimal `json:"quantity"`
}

type HeldTransaction struct {
	ID                    int64      `json:"id"`
	CustomerID            *int64     `json:"customer_id"`
	DiscountAmount        int64      `json:"discount_amount"`
	LoyaltyPointsRedeemed int64      `json:"loyalty_points_redeemed"`
	Note                  *string    `json:"note"`
	UpdatedAt             time.Time  `json:"updated_at"`
	Items                 []HeldLine `json:"items"`
}

type CatalogSearch struct {
	Q          string `json:"q"`
	CategoryID *int64 `json:"category_id"`
}

type CustomerOption struct {
	ID               int64   `json:"id"`
	Name             string  `json:"name"`
	MembershipNumber *string `json:"membership_number"`
	LoyaltyPoints    int64   `json:"loyalty_points"`
}

type PromotionOption struct {
	Code            string `json:"code"`
	Name            string `json:"name"`
	Kind            string `json:"kind"`
	CategoryID      *int64 `json:"category_id"`
	CustomerOnly    bool   `json:"customer_only"`
	DiscountType    string `json:"discount_type"`
	DiscountValue   int64  `json:"discount_value"`
	MinimumSubtotal int64  `json:"minimum_subtotal"`
	MaximumUses     *int64 `json:"maximum_uses"`
	UsageCount      int64  `json:"usage_count"`
}

type checkoutLine struct {
	product  models.Product
	stock    models.Inventory
	qty      numeric.Decimal
	total    int64
	discount int64
	cost     int64
}

type CartItem struct {
	ProductID int64           `json:"product_id"`
	Quantity  numeric.Decimal `json:"quantity"`
}

type PaymentInput struct {
	PaymentMethodID int64   `json:"payment_method_id"`
	Amount          int64   `json:"amount"`
	Reference       *string `json:"reference"`
}

type CheckoutForm struct {
	IdempotencyKey        string         `json:"idempotency_key"`
	Items                 []CartItem     `json:"items"`
	Payments              []PaymentInput `json:"payments"`
	CustomerID            *int64         `json:"customer_id"`
	LoyaltyPointsRedeemed int64          `json:"loyalty_points_redeemed"`
	DiscountAmount        int64          `json:"discount_amount"`
	PromotionCode         *string        `json:"promotion_code"`
	Note                  *string        `json:"note"`
}

type HoldForm struct {
	Items                 []CartItem `json:"items"`
	CustomerID            *int64     `json:"customer_id"`
	DiscountAmount        int64      `json:"discount_amount"`
	LoyaltyPointsRedeemed int64      `json:"loyalty_points_redeemed"`
	Note                  *string    `json:"note"`
}

func (f *HoldForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func (f *CheckoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(80)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(100)),
		rule.Field(&f.Payments, rule.Required, rule.Min(1), rule.Max(10)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func Show(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	filters, err := r.Query[CatalogSearch]()
	if err != nil {
		return web.Fail(err)
	}
	canDiscount, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "sales.discount")
	if err != nil {
		return web.Fail(err)
	}
	search := strings.TrimSpace(filters.Q)
	productQuery := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).WhereNull("deleted_at")
	if search != "" {
		pattern := "%" + search + "%"
		productQuery = productQuery.WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereLike("name", pattern, false).OrWhereLike("sku", pattern, false).
				OrWhereLike("barcode", pattern, false).OrWhereLike("variant_label", pattern, false)
		})
	}
	if filters.CategoryID != nil && *filters.CategoryID > 0 {
		productQuery = productQuery.WhereEq("category_id", *filters.CategoryID)
	}
	productPage, err := productQuery.OrderBy("name").Paginate[models.Product](r, r.Page(40))
	if err != nil {
		return web.Fail(err)
	}
	pageItems := productPage.Items()
	productIDs := make([]int64, 0, len(pageItems))
	for _, product := range pageItems {
		productIDs = append(productIDs, product.ID)
	}
	stock := make(map[int64]numeric.Decimal, len(productIDs))
	if len(productIDs) > 0 {
		stockRows, err := db.Table("inventories").WhereEq("outlet_id", outlet.ID).WhereIn("product_id", productIDs).Get[models.Inventory](r)
		if err != nil {
			return web.Fail(err)
		}
		for _, row := range stockRows {
			stock[row.ProductID] = row.Quantity
		}
	}
	catalog := make([]CatalogProduct, 0, len(pageItems))
	for _, product := range pageItems {
		var imageURL *string
		if product.ImagePath != nil {
			url, err := storage.Use("product-images").URL(r, *product.ImagePath)
			if err != nil {
				return web.Fail(err)
			}
			imageURL = &url
		}
		catalog = append(catalog, CatalogProduct{
			ID: product.ID, Name: product.Name, SKU: product.SKU, Barcode: product.Barcode, ImageURL: imageURL,
			CategoryID: product.CategoryID, ParentProductID: product.ParentProductID, VariantLabel: product.VariantLabel, SellingPrice: product.SellingPrice,
			MinimumStock: product.MinimumStock, StockTracked: product.StockTracked, IsActive: product.IsActive, Quantity: stock[product.ID],
		})
	}
	categories, err := db.Table("categories").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).OrderBy("name").Get[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}
	methods, err := db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).OrderBy("id").Get[models.PaymentMethod](r)
	if err != nil {
		return web.Fail(err)
	}
	customers, err := db.Table("customers").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).OrderBy("name").Limit(250).
		Select("id", "name", "membership_number", "loyalty_points").Get[CustomerOption](r)
	if err != nil {
		return web.Fail(err)
	}
	business, err := model.Find[models.Business](r, outlet.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	loyalty, err := models.EnsureLoyaltySettings(r, outlet.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").First[models.CashierShift](r)
	hasShift := err == nil
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	holds, err := heldTransactions(r, user.ID, outlet)
	if err != nil {
		return web.Fail(err)
	}
	activeHoldID, _ := r.Session().Value[int64]("pos_hold_id")
	var resumedHold *HeldTransaction
	if activeHoldID > 0 {
		for i := range holds {
			if holds[i].ID == activeHoldID {
				resumedHold = &holds[i]
				break
			}
		}
		if resumedHold == nil {
			r.Session().Forget("pos_hold_id")
		}
	}
	availablePromotions, err := db.Table("promotions").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).
		OrderBy("code").Limit(100).Get[models.Promotion](r)
	if err != nil {
		return web.Fail(err)
	}
	now := date.Now(r)
	promotionOptions := make([]PromotionOption, 0, len(availablePromotions))
	for _, promotion := range availablePromotions {
		if promotion.OutletID != nil && *promotion.OutletID != outlet.ID {
			continue
		}
		if promotion.StartsAt != nil && now.Before(*promotion.StartsAt) || promotion.EndsAt != nil && now.After(*promotion.EndsAt) {
			continue
		}
		if promotion.MaximumUses != nil && promotion.UsageCount >= *promotion.MaximumUses {
			continue
		}
		promotionOptions = append(promotionOptions, PromotionOption{Code: promotion.Code, Name: promotion.Name,
			Kind: promotion.Kind, CategoryID: promotion.CategoryID, CustomerOnly: promotion.CustomerOnly,
			DiscountType: promotion.DiscountType, DiscountValue: promotion.DiscountValue, MinimumSubtotal: promotion.MinimumSubtotal,
			MaximumUses: promotion.MaximumUses, UsageCount: promotion.UsageCount})
	}
	return inertia.Render("POS/Index", inertia.Props{
		"products": map[string]any{"data": catalog, "links": productPage.Links(), "total": productPage.Total()}, "categories": categories, "paymentMethods": methods, "customers": customers,
		"search": search, "selectedCategory": filters.CategoryID, "canDiscount": canDiscount,
		"taxEnabled": business.TaxEnabled, "taxRate": business.TaxRate.String(), "loyalty": loyalty,
		"shift": shift, "hasShift": hasShift, "heldTransactions": holds, "resumedHold": resumedHold, "promotions": promotionOptions,
	})
}

func heldTransactions(ctx context.Context, cashierID int64, outlet models.Outlet) ([]HeldTransaction, error) {
	holds, err := db.Table("pos_holds").WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).
		WhereEq("cashier_id", cashierID).OrderByDesc("updated_at").Limit(25).Get[models.POSHold](ctx)
	if err != nil {
		return nil, err
	}
	if len(holds) == 0 {
		return []HeldTransaction{}, nil
	}
	holdIDs := make([]int64, 0, len(holds))
	for _, hold := range holds {
		holdIDs = append(holdIDs, hold.ID)
	}
	lines, err := db.Table("pos_hold_items").WhereIn("hold_id", holdIDs).Get[models.POSHoldItem](ctx)
	if err != nil {
		return nil, err
	}
	productIDs := make([]int64, 0, len(lines))
	seen := make(map[int64]bool, len(lines))
	for _, line := range lines {
		if !seen[line.ProductID] {
			seen[line.ProductID] = true
			productIDs = append(productIDs, line.ProductID)
		}
	}
	products := make(map[int64]models.Product, len(productIDs))
	stock := make(map[int64]numeric.Decimal, len(productIDs))
	if len(productIDs) > 0 {
		productRows, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereIn("id", productIDs).Get[models.Product](ctx)
		if err != nil {
			return nil, err
		}
		for _, product := range productRows {
			products[product.ID] = product
		}
		inventoryRows, err := db.Table("inventories").WhereEq("outlet_id", outlet.ID).WhereIn("product_id", productIDs).Get[models.Inventory](ctx)
		if err != nil {
			return nil, err
		}
		for _, inventory := range inventoryRows {
			stock[inventory.ProductID] = inventory.Quantity
		}
	}
	linesByHold := make(map[int64][]HeldLine, len(holds))
	for _, line := range lines {
		product, ok := products[line.ProductID]
		if !ok {
			continue
		}
		linesByHold[line.HoldID] = append(linesByHold[line.HoldID], HeldLine{
			Product: CatalogProduct{ID: product.ID, Name: product.Name, SKU: product.SKU, Barcode: product.Barcode,
				CategoryID: product.CategoryID, ParentProductID: product.ParentProductID, VariantLabel: product.VariantLabel,
				SellingPrice: product.SellingPrice, MinimumStock: product.MinimumStock,
				StockTracked: product.StockTracked, IsActive: product.IsActive, Quantity: stock[product.ID]},
			Quantity: line.Quantity,
		})
	}
	result := make([]HeldTransaction, 0, len(holds))
	for _, hold := range holds {
		result = append(result, HeldTransaction{ID: hold.ID, CustomerID: hold.CustomerID, DiscountAmount: hold.DiscountAmount,
			LoyaltyPointsRedeemed: hold.LoyaltyPointsRedeemed,
			Note:                  hold.Note, UpdatedAt: hold.UpdatedAt, Items: linesByHold[hold.ID]})
	}
	return result, nil
}

func Hold(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[HoldForm]()
	if err != nil {
		return web.Fail(err)
	}
	if len(form.Items) == 0 || form.DiscountAmount < 0 || form.LoyaltyPointsRedeemed < 0 {
		return web.Invalid("items", "Keranjang transaksi tidak valid.")
	}
	if form.LoyaltyPointsRedeemed > 0 && form.CustomerID == nil {
		return web.Invalid("loyalty_points_redeemed", "Pilih pelanggan sebelum menggunakan poin.")
	}
	if form.DiscountAmount > 0 {
		allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "sales.discount")
		if err != nil {
			return web.Fail(err)
		}
		if !allowed {
			return web.Abort(403)
		}
	}
	seen := make(map[int64]bool, len(form.Items))
	for _, item := range form.Items {
		if item.ProductID < 1 || item.Quantity.Sign() <= 0 || item.Quantity.Scale() > 3 || seen[item.ProductID] {
			return web.Invalid("items", "Produk harus unik dan kuantitas harus lebih besar dari 0.")
		}
		seen[item.ProductID] = true
	}
	form.Note = trim(form.Note)
	activeHoldID, _ := r.Session().Value[int64]("pos_hold_id")
	var hold models.POSHold
	err = db.Transaction(r, func(ctx context.Context) error {
		if form.CustomerID != nil {
			customer, err := db.Table("customers").WhereEq("business_id", outlet.BusinessID).WhereEq("id", *form.CustomerID).WhereEq("is_active", true).First[models.Customer](ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return checkoutError{"customer_id", "Pelanggan tidak tersedia."}
				}
				return err
			}
			if form.LoyaltyPointsRedeemed > customer.LoyaltyPoints {
				return checkoutError{"loyalty_points_redeemed", "Saldo poin pelanggan tidak mencukupi."}
			}
			if form.LoyaltyPointsRedeemed > 0 {
				loyalty, err := models.EnsureLoyaltySettings(ctx, outlet.BusinessID)
				if err != nil {
					return err
				}
				if !loyalty.IsEnabled {
					return checkoutError{"loyalty_points_redeemed", "Program poin sedang tidak aktif."}
				}
			}
		}
		for _, item := range form.Items {
			valid, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("id", item.ProductID).
				WhereEq("is_active", true).WhereNull("deleted_at").Exists(ctx)
			if err != nil {
				return err
			}
			if !valid {
				return checkoutError{"items", "Produk sudah tidak tersedia. Muat ulang katalog."}
			}
		}
		if activeHoldID > 0 {
			var err error
			hold, err = model.Query[models.POSHold]().WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).Find(ctx, activeHoldID)
			if err != nil && !db.IsNotFound(err) {
				return err
			}
		}
		if hold.ID == 0 {
			hold = models.POSHold{BusinessID: outlet.BusinessID, OutletID: outlet.ID, CashierID: user.ID}
		}
		hold.CustomerID, hold.DiscountAmount, hold.LoyaltyPointsRedeemed, hold.Note = form.CustomerID, form.DiscountAmount, form.LoyaltyPointsRedeemed, form.Note
		if hold.ID == 0 {
			if err := model.Create(ctx, &hold); err != nil {
				return err
			}
		} else if err := model.Save(ctx, &hold); err != nil {
			return err
		}
		if _, err := db.Table("pos_hold_items").WhereEq("hold_id", hold.ID).Delete(ctx); err != nil {
			return err
		}
		for _, item := range form.Items {
			line := models.POSHoldItem{HoldID: hold.ID, ProductID: item.ProductID, Quantity: item.Quantity}
			if err := model.Create(ctx, &line); err != nil {
				return err
			}
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "pos.transaction_held", SubjectType: stringPtr("pos_hold"), SubjectID: &hold.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(checkoutError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	r.Session().Forget("pos_hold_id")
	return web.Redirect("/pos")
}

func Resume(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("hold")
	if err != nil {
		return web.Abort(404)
	}
	_, err = model.Query[models.POSHold]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).
		WhereEq("cashier_id", user.ID).Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	r.Session().Put("pos_hold_id", id)
	return web.Redirect("/pos")
}

func Discard(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("hold")
	if err != nil {
		return web.Abort(404)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		hold, err := model.Query[models.POSHold]().WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).
			WhereEq("cashier_id", user.ID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, &hold); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "pos.transaction_discarded", SubjectType: stringPtr("pos_hold"), SubjectID: &hold.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	if activeID, ok := r.Session().Value[int64]("pos_hold_id"); ok && activeID == id {
		r.Session().Forget("pos_hold_id")
	}
	return web.Redirect("/pos")
}

func Checkout(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[CheckoutForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.IdempotencyKey = strings.TrimSpace(form.IdempotencyKey)
	if form.PromotionCode != nil {
		code := strings.ToUpper(strings.TrimSpace(*form.PromotionCode))
		if code == "" {
			form.PromotionCode = nil
		} else {
			form.PromotionCode = &code
		}
	}
	if len(form.IdempotencyKey) < 16 || len(form.Items) == 0 || len(form.Payments) == 0 {
		return web.Invalid("items", "Keranjang dan pembayaran harus diisi dengan benar.")
	}
	if form.DiscountAmount < 0 {
		return web.Invalid("discount_amount", "Diskon tidak boleh bernilai negatif.")
	}
	if form.LoyaltyPointsRedeemed < 0 || (form.LoyaltyPointsRedeemed > 0 && form.CustomerID == nil) {
		return web.Invalid("loyalty_points_redeemed", "Poin hanya dapat ditukar oleh pelanggan terpilih.")
	}
	if form.PromotionCode != nil && form.DiscountAmount != 0 {
		return web.Invalid("promotion_code", "Kode promo tidak dapat digabung dengan diskon manual.")
	}
	if form.DiscountAmount > 0 {
		allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "sales.discount")
		if err != nil {
			return web.Fail(err)
		}
		if !allowed {
			return web.Abort(403)
		}
	}
	seen := map[int64]bool{}
	for _, item := range form.Items {
		if item.ProductID < 1 || item.Quantity.Sign() <= 0 || item.Quantity.Scale() > 3 || seen[item.ProductID] {
			return web.Invalid("items", "Produk harus unik dan kuantitas harus lebih besar dari 0 (maksimal 3 angka desimal).")
		}
		seen[item.ProductID] = true
	}
	sort.Slice(form.Items, func(i, j int) bool { return form.Items[i].ProductID < form.Items[j].ProductID })

	methodIDs := make(map[int64]models.PaymentMethod, len(form.Payments))
	var paidTotal, cashPaid int64
	for _, payment := range form.Payments {
		if payment.Amount <= 0 || payment.PaymentMethodID < 1 || paidTotal > math.MaxInt64-payment.Amount {
			return web.Invalid("payments", "Nominal pembayaran tidak valid.")
		}
		method, ok := methodIDs[payment.PaymentMethodID]
		if !ok {
			method, err = db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).WhereEq("id", payment.PaymentMethodID).WhereEq("is_active", true).First[models.PaymentMethod](r)
			if err != nil {
				return web.Invalid("payments", "Metode pembayaran tidak tersedia.")
			}
			methodIDs[method.ID] = method
		}
		paidTotal += payment.Amount
		if method.Kind == "cash" {
			cashPaid += payment.Amount
		}
	}

	var completed models.Sale
	var repeated bool
	activeHoldID, _ := r.Session().Value[int64]("pos_hold_id")
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.User]().WhereEq("is_active", true).LockForUpdate().Find(ctx, user.ID); err != nil {
			return err
		}
		previous, lookupErr := db.Table("sales").WhereEq("cashier_id", user.ID).WhereEq("idempotency_key", form.IdempotencyKey).First[models.Sale](ctx)
		if lookupErr == nil {
			completed, repeated = previous, true
			return deleteActiveHold(ctx, activeHoldID, user.ID, outlet.ID)
		}
		if !db.IsNotFound(lookupErr) {
			return lookupErr
		}
		shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").LockForUpdate().First[models.CashierShift](ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return checkoutError{"shift", "Buka shift kasir sebelum menyelesaikan transaksi."}
			}
			return err
		}
		business, err := model.Find[models.Business](ctx, strconv.FormatInt(outlet.BusinessID, 10))
		if err != nil {
			return err
		}

		prepared := make([]checkoutLine, 0, len(form.Items))
		var subtotal, costTotal int64
		for _, item := range form.Items {
			product, err := model.Query[models.Product]().WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).WhereNull("deleted_at").LockForUpdate().Find(ctx, item.ProductID)
			if err != nil {
				return checkoutError{"items", "Produk sudah tidak tersedia. Muat ulang katalog."}
			}
			lineTotal, err := moneyForQuantity(product.SellingPrice, item.Quantity)
			if err != nil || subtotal > math.MaxInt64-lineTotal {
				return checkoutError{"items", "Total produk melebihi batas perhitungan."}
			}
			unitCost := product.CostPrice
			var inventory models.Inventory
			if product.StockTracked {
				inventory, err = db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Inventory](ctx)
				if err != nil || inventory.Quantity.Cmp(item.Quantity) < 0 {
					return checkoutError{"items", "Stok tidak mencukupi untuk " + product.Name + "."}
				}
				if inventory.AverageUnitCost.Sign() > 0 {
					unitCost, err = decimalToInt(inventory.AverageUnitCost)
					if err != nil {
						return err
					}
				}
			}
			itemCost, err := moneyForQuantity(unitCost, item.Quantity)
			if err != nil || costTotal > math.MaxInt64-itemCost {
				return checkoutError{"items", "Total harga pokok melebihi batas perhitungan."}
			}
			prepared = append(prepared, checkoutLine{product: product, stock: inventory, qty: item.Quantity, total: lineTotal, cost: unitCost})
			subtotal += lineTotal
			costTotal += itemCost
		}

		now := date.Now(ctx)
		var appliedPromotion *models.Promotion
		var appliedDiscount int64
		discountTotal := form.DiscountAmount
		if form.PromotionCode != nil {
			promotion, err := db.Table("promotions").WhereEq("business_id", outlet.BusinessID).WhereEq("code", *form.PromotionCode).
				WhereEq("is_active", true).LockForUpdate().First[models.Promotion](ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return checkoutError{"promotion_code", "Kode promo tidak tersedia untuk outlet ini."}
				}
				return err
			}
			if promotion.OutletID != nil && *promotion.OutletID != outlet.ID {
				return checkoutError{"promotion_code", "Kode promo tidak tersedia untuk outlet ini."}
			}
			if promotion.StartsAt != nil && now.Before(*promotion.StartsAt) || promotion.EndsAt != nil && now.After(*promotion.EndsAt) {
				return checkoutError{"promotion_code", "Kode promo belum berlaku atau sudah kedaluwarsa."}
			}
			if promotion.MaximumUses != nil && promotion.UsageCount >= *promotion.MaximumUses {
				return checkoutError{"promotion_code", "Batas penggunaan kode promo sudah tercapai."}
			}
			if subtotal < promotion.MinimumSubtotal {
				return checkoutError{"promotion_code", "Subtotal belum memenuhi minimum belanja promo."}
			}
			if promotion.CustomerOnly && form.CustomerID == nil {
				return checkoutError{"customer_id", "Pilih pelanggan untuk menggunakan promo khusus pelanggan."}
			}
			promotionDiscount, err := applyPromotionDiscount(prepared, promotion)
			if err != nil {
				return checkoutError{"promotion_code", err.Error()}
			}
			if promotionDiscount <= 0 || promotionDiscount >= subtotal || discountTotal > math.MaxInt64-promotionDiscount {
				return checkoutError{"promotion_code", "Nilai promo tidak dapat diterapkan pada keranjang ini."}
			}
			discountTotal += promotionDiscount
			appliedDiscount = promotionDiscount
			appliedPromotion = &promotion
		}
		if discountTotal >= subtotal && discountTotal > 0 {
			return checkoutError{"discount_amount", "Diskon harus lebih kecil dari subtotal."}
		}
		var loyaltyCustomer *models.Customer
		loyalty, err := models.EnsureLoyaltySettings(ctx, outlet.BusinessID)
		if err != nil {
			return err
		}
		if form.CustomerID != nil {
			customer, err := db.Table("customers").WhereEq("business_id", outlet.BusinessID).WhereEq("id", *form.CustomerID).
				WhereEq("is_active", true).LockForUpdate().First[models.Customer](ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return checkoutError{"customer_id", "Pelanggan tidak tersedia."}
				}
				return err
			}
			loyaltyCustomer = &customer
		}
		if form.LoyaltyPointsRedeemed > 0 {
			if loyaltyCustomer == nil || !loyalty.IsEnabled {
				return checkoutError{"loyalty_points_redeemed", "Program poin atau pelanggan tidak tersedia."}
			}
			if form.LoyaltyPointsRedeemed > loyaltyCustomer.LoyaltyPoints {
				return checkoutError{"loyalty_points_redeemed", "Saldo poin pelanggan tidak mencukupi."}
			}
			if loyalty.PointValue <= 0 || form.LoyaltyPointsRedeemed > math.MaxInt64/loyalty.PointValue {
				return checkoutError{"loyalty_points_redeemed", "Nilai penukaran poin tidak valid."}
			}
			loyaltyDiscount := form.LoyaltyPointsRedeemed * loyalty.PointValue
			if loyaltyDiscount <= 0 || loyaltyDiscount >= subtotal-discountTotal {
				return checkoutError{"loyalty_points_redeemed", "Nilai penukaran poin harus lebih kecil dari sisa subtotal."}
			}
			discountTotal += loyaltyDiscount
		}
		if err := distributeAdditionalDiscount(prepared, discountTotal); err != nil {
			return err
		}
		taxTotal := int64(0)
		if business.TaxEnabled {
			taxableSubtotal := subtotal - discountTotal
			taxTotal, err = decimalToInt(numeric.FromInt(taxableSubtotal).Mul(business.TaxRate).Div(numeric.FromInt(100), 0).Round(0))
			if err != nil {
				return err
			}
		}
		if subtotal > math.MaxInt64-taxTotal {
			return checkoutError{"payments", "Total transaksi melebihi batas perhitungan."}
		}
		total := subtotal - discountTotal + taxTotal
		if paidTotal < total {
			return checkoutError{"payments", "Jumlah pembayaran belum mencukupi."}
		}
		change := paidTotal - total
		if cashPaid < change {
			return checkoutError{"payments", "Uang kembalian hanya dapat diambil dari pembayaran tunai."}
		}
		netCash := cashPaid - change
		if netCash > 0 && shift.ExpectedCash > math.MaxInt64-netCash {
			return checkoutError{"payments", "Saldo kas shift melebihi batas perhitungan yang didukung."}
		}
		random, err := randomHex(8)
		if err != nil {
			return err
		}
		location, _ := time.LoadLocation("Asia/Jakarta")
		now = now.In(location)
		completed = models.Sale{BusinessID: outlet.BusinessID, OutletID: outlet.ID, CashierID: user.ID, ShiftID: shift.ID,
			CustomerID: form.CustomerID, Number: "POS-" + now.Format("20060102") + "-" + strings.ToUpper(random),
			IdempotencyKey: form.IdempotencyKey, Status: "completed", Subtotal: subtotal, DiscountTotal: discountTotal,
			LoyaltyPointsRedeemed: form.LoyaltyPointsRedeemed, LoyaltyDiscountTotal: form.LoyaltyPointsRedeemed * loyalty.PointValue,
			TaxTotal: taxTotal, Total: total, PaidTotal: paidTotal, ChangeTotal: change, CostTotal: costTotal,
			Note: trim(form.Note), SoldAt: now,
		}
		if loyalty.IsEnabled && loyaltyCustomer != nil {
			completed.LoyaltyPointsEarned = (subtotal - discountTotal) / loyalty.EarnAmount
			if completed.LoyaltyPointsEarned < 0 || loyaltyCustomer.LoyaltyPoints-form.LoyaltyPointsRedeemed > math.MaxInt64-completed.LoyaltyPointsEarned {
				return checkoutError{"loyalty_points_redeemed", "Saldo poin melebihi batas yang didukung."}
			}
		}
		if appliedPromotion != nil {
			completed.PromotionID = &appliedPromotion.ID
			completed.PromotionCode = &appliedPromotion.Code
		}
		if err := model.Create(ctx, &completed); err != nil {
			return err
		}
		if loyaltyCustomer != nil && loyalty.IsEnabled {
			balance := loyaltyCustomer.LoyaltyPoints - form.LoyaltyPointsRedeemed
			if form.LoyaltyPointsRedeemed > 0 {
				row := models.LoyaltyTransaction{BusinessID: outlet.BusinessID, CustomerID: loyaltyCustomer.ID, SaleID: &completed.ID,
					UserID: &user.ID, Kind: "redeemed", PointsChange: -form.LoyaltyPointsRedeemed, BalanceAfter: balance,
					Amount: completed.LoyaltyDiscountTotal, Note: stringPtr("Penukaran poin saat transaksi")}
				if err := model.Create(ctx, &row); err != nil {
					return err
				}
			}
			if completed.LoyaltyPointsEarned > 0 {
				balance += completed.LoyaltyPointsEarned
				row := models.LoyaltyTransaction{BusinessID: outlet.BusinessID, CustomerID: loyaltyCustomer.ID, SaleID: &completed.ID,
					UserID: &user.ID, Kind: "earned", PointsChange: completed.LoyaltyPointsEarned, BalanceAfter: balance,
					Amount: subtotal - discountTotal, Note: stringPtr("Poin dari transaksi")}
				if err := model.Create(ctx, &row); err != nil {
					return err
				}
			}
			loyaltyCustomer.LoyaltyPoints = balance
			if err := model.Save(ctx, loyaltyCustomer); err != nil {
				return err
			}
		}
		for _, item := range prepared {
			productID := item.product.ID
			line := models.SaleItem{SaleID: completed.ID, ProductID: &productID, ProductName: receiptProductName(item.product), SKU: item.product.SKU,
				Quantity: item.qty, UnitPrice: item.product.SellingPrice, UnitCost: item.cost, DiscountAmount: item.discount, LineTotal: item.total - item.discount}
			if err := model.Create(ctx, &line); err != nil {
				return err
			}
			if item.product.StockTracked {
				if item.product.TracksExpiry {
					allocations, err := actions.ConsumeExpiryBatches(ctx, productID, outlet.ID, item.qty)
					if err != nil {
						return checkoutError{"items", err.Error()}
					}
					for _, allocation := range allocations {
						batchLine := models.SaleItemBatch{SaleItemID: line.ID, InventoryBatchID: allocation.Batch.ID, Quantity: allocation.Quantity}
						if err := model.Create(ctx, &batchLine); err != nil {
							return err
						}
					}
				}
				before := item.stock.Quantity
				item.stock.Quantity = item.stock.Quantity.Sub(item.qty)
				if err := model.Save(ctx, &item.stock); err != nil {
					return err
				}
				movement := models.InventoryMovement{ProductID: productID, OutletID: outlet.ID, UserID: &user.ID,
					Kind: "sale", QuantityBefore: before, QuantityChange: item.qty.Neg(), QuantityAfter: item.stock.Quantity,
					UnitCost: numeric.FromInt(item.cost), ReferenceType: stringPtr("sale"), ReferenceID: &completed.ID}
				if err := model.Create(ctx, &movement); err != nil {
					return err
				}
			}
		}
		for _, payment := range form.Payments {
			method := methodIDs[payment.PaymentMethodID]
			recordedAs := method.Kind
			paymentRow := models.SalePayment{SaleID: completed.ID, PaymentMethodID: method.ID, Amount: payment.Amount,
				Reference: trim(payment.Reference), RecordedAs: recordedAs}
			if err := model.Create(ctx, &paymentRow); err != nil {
				return err
			}
		}
		if appliedPromotion != nil {
			appliedPromotion.UsageCount++
			if err := model.Save(ctx, appliedPromotion); err != nil {
				return err
			}
			usage := models.PromotionUsage{PromotionID: appliedPromotion.ID, SaleID: completed.ID, CustomerID: form.CustomerID,
				UsedBy: user.ID, DiscountAmount: appliedDiscount, UsedAt: now}
			if err := model.Create(ctx, &usage); err != nil {
				return err
			}
		}
		if netCash > 0 {
			shift.ExpectedCash += netCash
			if err := model.Save(ctx, &shift); err != nil {
				return err
			}
			cashMovement := models.CashMovement{ShiftID: shift.ID, UserID: user.ID, Kind: "in", Amount: netCash, Reason: "Penjualan " + completed.Number}
			if err := model.Create(ctx, &cashMovement); err != nil {
				return err
			}
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "sale.completed", SubjectType: stringPtr("sale"), SubjectID: &completed.ID}
		if err := model.Create(ctx, &log); err != nil {
			return err
		}
		return deleteActiveHold(ctx, activeHoldID, user.ID, outlet.ID)
	})
	if err != nil {
		if domain, ok := err.(checkoutError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	if activeHoldID > 0 {
		r.Session().Forget("pos_hold_id")
	}
	_ = repeated
	return web.Redirect("/sales/" + strconv.FormatInt(completed.ID, 10) + "/receipt")
}

func deleteActiveHold(ctx context.Context, holdID, cashierID, outletID int64) error {
	if holdID == 0 {
		return nil
	}
	_, err := db.Table("pos_holds").WhereEq("id", holdID).WhereEq("cashier_id", cashierID).WhereEq("outlet_id", outletID).Delete(ctx)
	return err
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
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "pos.sell")
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

func applyPromotionDiscount(lines []checkoutLine, promotion models.Promotion) (int64, error) {
	eligible := make([]int, 0, len(lines))
	var eligibleTotal int64
	for index, line := range lines {
		if promotion.CategoryID != nil && (line.product.CategoryID == nil || *line.product.CategoryID != *promotion.CategoryID) {
			continue
		}
		if line.total <= 0 || eligibleTotal > math.MaxInt64-line.total {
			return 0, errors.New("Nilai produk promo tidak valid.")
		}
		eligible = append(eligible, index)
		eligibleTotal += line.total
	}
	if len(eligible) == 0 || eligibleTotal <= 0 {
		return 0, errors.New("Keranjang tidak memiliki produk yang memenuhi promo.")
	}
	if promotion.Kind == "bogo" {
		return applyBuyXGetY(lines, eligible, promotion)
	}
	discount := promotion.DiscountValue
	if promotion.DiscountType == "percent" {
		var err error
		discount, err = decimalToInt(numeric.FromInt(eligibleTotal).Mul(numeric.FromInt(promotion.DiscountValue)).Div(numeric.FromInt(100), 0).Round(0))
		if err != nil {
			return 0, err
		}
	}
	if discount >= eligibleTotal {
		discount = eligibleTotal - 1
	}
	if discount <= 0 {
		return 0, errors.New("Nilai promo terlalu kecil untuk produk yang memenuhi syarat.")
	}
	remaining := discount
	for position, index := range eligible {
		lineDiscount := remaining
		if position < len(eligible)-1 {
			var err error
			lineDiscount, err = decimalToInt(numeric.FromInt(discount).Mul(numeric.FromInt(lines[index].total)).Div(numeric.FromInt(eligibleTotal), 0).Round(0))
			if err != nil {
				return 0, err
			}
			if lineDiscount > remaining {
				lineDiscount = remaining
			}
			if lineDiscount > lines[index].total {
				lineDiscount = lines[index].total
			}
		}
		lines[index].discount += lineDiscount
		remaining -= lineDiscount
	}
	return discount, nil
}

func applyBuyXGetY(lines []checkoutLine, eligible []int, promotion models.Promotion) (int64, error) {
	if promotion.BuyQuantity <= 0 || promotion.FreeQuantity <= 0 || promotion.BuyQuantity > math.MaxInt64-promotion.FreeQuantity {
		return 0, errors.New("Aturan beli X gratis Y tidak valid.")
	}
	var eligibleUnits int64
	for _, index := range eligible {
		quantity := lines[index].qty
		if !quantity.Round(0).Equal(quantity) {
			return 0, errors.New("Promo beli X gratis Y hanya berlaku untuk kuantitas bilangan bulat.")
		}
		units, err := strconv.ParseInt(quantity.Round(0).String(), 10, 64)
		if err != nil || units < 0 || eligibleUnits > math.MaxInt64-units {
			return 0, errors.New("Jumlah produk promo melebihi batas perhitungan.")
		}
		eligibleUnits += units
	}
	groupSize := promotion.BuyQuantity + promotion.FreeQuantity
	freeUnits := (eligibleUnits / groupSize) * promotion.FreeQuantity
	if freeUnits <= 0 {
		return 0, errors.New("Tambahkan produk yang memenuhi jumlah beli promo.")
	}
	sort.Slice(eligible, func(i, j int) bool {
		left, right := lines[eligible[i]], lines[eligible[j]]
		if left.product.SellingPrice == right.product.SellingPrice {
			return left.product.ID < right.product.ID
		}
		return left.product.SellingPrice < right.product.SellingPrice
	})
	remaining := freeUnits
	var discount int64
	for _, index := range eligible {
		if remaining == 0 {
			break
		}
		units, _ := strconv.ParseInt(lines[index].qty.Round(0).String(), 10, 64)
		freeOnLine := min(units, remaining)
		if freeOnLine > 0 && lines[index].product.SellingPrice > math.MaxInt64/freeOnLine {
			return 0, errors.New("Nilai promo melebihi batas perhitungan.")
		}
		lineDiscount := lines[index].product.SellingPrice * freeOnLine
		if discount > math.MaxInt64-lineDiscount {
			return 0, errors.New("Nilai promo melebihi batas perhitungan.")
		}
		lines[index].discount += lineDiscount
		discount += lineDiscount
		remaining -= freeOnLine
	}
	if remaining != 0 || discount <= 0 {
		return 0, errors.New("Nilai promo tidak dapat diterapkan pada keranjang ini.")
	}
	return discount, nil
}

func distributeAdditionalDiscount(lines []checkoutLine, discountTotal int64) error {
	var allocated, remainingBase int64
	for _, line := range lines {
		if line.discount < 0 || line.discount > line.total || allocated > math.MaxInt64-line.discount || remainingBase > math.MaxInt64-(line.total-line.discount) {
			return errors.New("Alokasi diskon tidak valid.")
		}
		allocated += line.discount
		remainingBase += line.total - line.discount
	}
	additional := discountTotal - allocated
	if additional < 0 || additional > remainingBase {
		return errors.New("Total diskon melebihi nilai keranjang.")
	}
	remaining := additional
	for index := range lines {
		lineBase := lines[index].total - lines[index].discount
		share := remaining
		if index < len(lines)-1 && remainingBase > 0 {
			var err error
			share, err = decimalToInt(numeric.FromInt(additional).Mul(numeric.FromInt(lineBase)).Div(numeric.FromInt(remainingBase), 0).Round(0))
			if err != nil {
				return err
			}
			if share > remaining {
				share = remaining
			}
			if share > lineBase {
				share = lineBase
			}
		}
		lines[index].discount += share
		remaining -= share
		remainingBase -= lineBase
	}
	return nil
}

func moneyForQuantity(unitPrice int64, quantity numeric.Decimal) (int64, error) {
	amount := numeric.FromInt(unitPrice).Mul(quantity).Round(0).String()
	return strconv.ParseInt(amount, 10, 64)
}

func receiptProductName(product models.Product) string {
	if product.VariantLabel == nil || strings.TrimSpace(*product.VariantLabel) == "" {
		return product.Name
	}
	return product.Name + " · " + *product.VariantLabel
}

func decimalToInt(amount numeric.Decimal) (int64, error) {
	return strconv.ParseInt(amount.Round(0).String(), 10, 64)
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

type checkoutError struct{ field, message string }

func (e checkoutError) Error() string { return e.message }
