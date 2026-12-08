package feature_test

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestPromotionDiscountIsRevalidatedAndUsageIsIdempotent(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "promotion-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Utama", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir 1", IsActive: true}
	if err := model.Create(client.Context(), &register); err != nil {
		t.Fatal(err)
	}
	shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID, OpeningCash: 10000, ExpectedCash: 10000, Status: "open"}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}
	cash := models.PaymentMethod{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(client.Context(), &cash); err != nil {
		t.Fatal(err)
	}
	category := models.Category{BusinessID: business.ID, Name: "Minuman", IsActive: true}
	if err := model.Create(client.Context(), &category); err != nil {
		t.Fatal(err)
	}
	categoryID := category.ID
	product := models.Product{BusinessID: business.ID, CategoryID: &categoryID, Name: "Teh", SKU: "TEH-01", SellingPrice: 1000, StockTracked: false, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	maxUses := int64(1)
	promotion := models.Promotion{BusinessID: business.ID, CreatedBy: user.ID, Code: "TENOFF", Name: "Diskon sepuluh persen", DiscountType: "percent", DiscountValue: 10,
		MinimumSubtotal: 1000, MaximumUses: &maxUses, IsActive: true}
	if err := model.Create(client.Context(), &promotion); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	endpoint := "/pos/checkout"
	payload := map[string]any{
		"idempotency_key": "promotion-checkout-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 900}},
		"promotion_code":  "tenoff",
		"discount_amount": 0,
	}
	response := client.PostJSON(endpoint, payload)
	sale, err := model.Query[models.Sale]().WhereEq("idempotency_key", "promotion-checkout-0001").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirect(fmt.Sprintf("/sales/%d/receipt", sale.ID))
	if sale.DiscountTotal != 100 || sale.Total != 900 || sale.PromotionID == nil || *sale.PromotionID != promotion.ID || sale.PromotionCode == nil || *sale.PromotionCode != "TENOFF" {
		t.Fatalf("unexpected promotional sale snapshot: %+v", sale)
	}
	client.PostJSON(endpoint, payload).AssertRedirect(fmt.Sprintf("/sales/%d/receipt", sale.ID))
	client.AssertDatabaseCount("promotion_usages", 1)
	client.AssertDatabaseHas("promotions", db.Values{"id": promotion.ID, "usage_count": 1})

	second := map[string]any{
		"idempotency_key": "promotion-checkout-0002",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 1000}},
		"promotion_code":  "TENOFF",
		"discount_amount": 0,
	}
	client.PostJSON(endpoint, second).AssertStatus(422)
	client.AssertDatabaseCount("sales", 1)

	bogo := models.Promotion{BusinessID: business.ID, CreatedBy: user.ID, Code: "BUY2GET1", Name: "Beli dua gratis satu",
		Kind: "bogo", DiscountType: "fixed", DiscountValue: 1, CategoryID: &categoryID, CustomerOnly: true,
		BuyQuantity: 2, FreeQuantity: 1, IsActive: true}
	if err := model.Create(client.Context(), &bogo); err != nil {
		t.Fatal(err)
	}
	otherProduct := models.Product{BusinessID: business.ID, Name: "Kantong", SKU: "BAG-01", SellingPrice: 500, StockTracked: false, IsActive: true}
	if err := model.Create(client.Context(), &otherProduct); err != nil {
		t.Fatal(err)
	}
	bogoPayload := map[string]any{
		"idempotency_key": "bogo-promotion-checkout-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "3"}, {"product_id": otherProduct.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 2500}},
		"promotion_code":  "BUY2GET1",
		"discount_amount": 0,
	}
	client.PostJSON(endpoint, bogoPayload).AssertStatus(422)
	customer := models.Customer{BusinessID: business.ID, Name: "Pelanggan BOGO", IsActive: true}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}
	bogoPayload["customer_id"] = customer.ID
	bogoResponse := client.PostJSON(endpoint, bogoPayload)
	bogoSale, err := model.Query[models.Sale]().WhereEq("idempotency_key", "bogo-promotion-checkout-0001").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	bogoResponse.AssertRedirect(fmt.Sprintf("/sales/%d/receipt", bogoSale.ID))
	if bogoSale.DiscountTotal != 1000 || bogoSale.Total != 2500 || bogoSale.CustomerID == nil || *bogoSale.CustomerID != customer.ID {
		t.Fatalf("buy-two-get-one sale is %+v, want category-targeted discount 1000 and customer association", bogoSale)
	}
	bogoLine, err := model.Query[models.SaleItem]().WhereEq("sale_id", bogoSale.ID).First(client.Context())
	if err != nil || bogoLine.DiscountAmount != 1000 || bogoLine.LineTotal != 2000 || bogoLine.ProductID == nil || *bogoLine.ProductID != product.ID {
		t.Fatalf("buy-two-get-one eligible line is %+v (error: %v), want free unit allocation of 1000", bogoLine, err)
	}
	otherLine, err := model.Query[models.SaleItem]().WhereEq("sale_id", bogoSale.ID).WhereEq("product_id", otherProduct.ID).First(client.Context())
	if err != nil || otherLine.DiscountAmount != 0 {
		t.Fatalf("category-excluded line is %+v (error: %v), want no discount", otherLine, err)
	}

	edit := map[string]any{"code": "TENOFF", "name": "Diskon sepuluh persen", "discount_type": "percent", "discount_value": 10,
		"kind": "discount", "minimum_subtotal": 1000, "maximum_uses": 1, "outlet_id": nil, "starts_at": nil, "ends_at": nil,
		"category_id": nil, "customer_only": false, "buy_quantity": 0, "free_quantity": 0, "is_active": false}
	client.PutJSON(fmt.Sprintf("/promotions/%d", promotion.ID), edit).AssertRedirect("/promotions")
	client.AssertDatabaseHas("promotions", db.Values{"id": promotion.ID, "is_active": false})
	edit["is_active"] = true
	client.PutJSON(fmt.Sprintf("/promotions/%d", promotion.ID), edit).AssertRedirect("/promotions")
	client.AssertDatabaseHas("promotions", db.Values{"id": promotion.ID, "is_active": true})
}

func TestOutletScopedPromotionManagerCannotTargetUnassignedOutlets(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Promotions Manager", Email: "scoped-promotion@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Promosi"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	assigned := models.Outlet{BusinessID: business.ID, Code: "PROMO-A", Name: "Outlet A", IsActive: true}
	unassigned := models.Outlet{BusinessID: business.ID, Code: "PROMO-B", Name: "Outlet B", IsActive: true}
	for _, outlet := range []*models.Outlet{&assigned, &unassigned} {
		if err := model.Create(client.Context(), outlet); err != nil {
			t.Fatal(err)
		}
	}
	role := models.Role{Name: "Promotion Manager", Slug: "promotion-manager", IsSystem: false}
	if err := model.Create(client.Context(), &role); err != nil {
		t.Fatal(err)
	}
	permission, err := model.Query[models.Permission]().WhereEq("key", "promotions.manage").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.RolePermission{RoleID: role.ID, PermissionID: permission.ID}); err != nil {
		t.Fatal(err)
	}
	scopedOutletID := assigned.ID
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID, OutletID: &scopedOutletID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: assigned.ID}); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	form := map[string]any{"code": "OUTLET-PROMO", "name": "Promo Outlet", "kind": "discount", "discount_type": "fixed",
		"discount_value": 1000, "minimum_subtotal": 0, "is_active": true, "outlet_id": unassigned.ID}
	client.PostJSON("/promotions", form).AssertStatus(http.StatusUnprocessableEntity)
	client.AssertDatabaseCount("promotions", 0)

	form["outlet_id"] = nil
	client.PostJSON("/promotions", form).AssertStatus(http.StatusUnprocessableEntity)
	client.AssertDatabaseCount("promotions", 0)

	form["outlet_id"] = assigned.ID
	client.PostJSON("/promotions", form).AssertRedirect("/promotions")
	client.AssertDatabaseCount("promotions", 1)
}
