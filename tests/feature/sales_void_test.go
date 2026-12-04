package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/tests"
)

func TestAuthorizedSaleVoidRestocksRefundsAndAuditsAtomically(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "void-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Void"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "VOID", Name: "Toko", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir", IsActive: true}
	if err := model.Create(client.Context(), &register); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID,
		OpeningCash: 200, ExpectedCash: 200, Status: "open", OpenedAt: now}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}
	method := models.PaymentMethod{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(client.Context(), &method); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Beras", SKU: "VOID-01", CostPrice: 50, SellingPrice: 100, StockTracked: true, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	stock := models.Inventory{ProductID: product.ID, OutletID: outlet.ID, Quantity: numeric.FromInt(0), AverageUnitCost: numeric.FromInt(0)}
	if err := model.Create(client.Context(), &stock); err != nil {
		t.Fatal(err)
	}
	sale := models.Sale{BusinessID: business.ID, OutletID: outlet.ID, CashierID: user.ID, ShiftID: shift.ID,
		Number: "SALE-VOID-001", IdempotencyKey: "void-test-key", Status: "completed", Subtotal: 200, Total: 200, PaidTotal: 200, CostTotal: 100, SoldAt: now}
	if err := model.Create(client.Context(), &sale); err != nil {
		t.Fatal(err)
	}
	line := models.SaleItem{SaleID: sale.ID, ProductID: &product.ID, ProductName: product.Name, SKU: product.SKU,
		Quantity: numeric.FromInt(2), UnitPrice: 100, UnitCost: 50, LineTotal: 200}
	if err := model.Create(client.Context(), &line); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.SalePayment{SaleID: sale.ID, PaymentMethodID: method.ID, Amount: 200, RecordedAs: "cash"}); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/outlet", map[string]any{"outlet_id": outlet.ID})
	reportDate := now.In(time.FixedZone("Asia/Jakarta", 7*60*60)).Format("2006-01-02")
	client.Get("/reports/sales?from=" + reportDate + "&to=" + reportDate).AssertInertia("Reports/Sales").
		AssertProp("categorySales.0.name", "Tanpa kategori").
		AssertProp("categorySales.0.total", 200).
		AssertProp("paymentMix.0.name", "Tunai").
		AssertProp("paymentMix.0.total", 200).
		AssertProp("cashierSales.0.name", "Owner").
		AssertProp("cashierSales.0.total", 200).
		AssertProp("dailyTrend.0.transactions", 1).
		AssertProp("dailyTrend.0.gross_sales", 200).
		AssertProp("dailyTrend.0.net_sales", 200)
	endpoint := "/sales/" + strconv.FormatInt(sale.ID, 10) + "/void"
	payload := map[string]any{"reason": "Transaksi salah input", "payment_method_id": method.ID}
	client.Get("/sales").AssertInertia("Sales/Index").AssertProp("canVoid", true)
	client.PostJSON(endpoint, map[string]any{"payment_method_id": method.ID}).AssertStatus(422)
	client.PostJSON(endpoint, payload).AssertRedirect("/sales/" + strconv.FormatInt(sale.ID, 10) + "/receipt")

	updatedSale, err := model.Find[models.Sale](client.Context(), sale.ID)
	if err != nil || updatedSale.Status != "voided" {
		t.Fatalf("sale status is %q (error: %v), want voided", updatedSale.Status, err)
	}
	updatedStock, err := model.Find[models.Inventory](client.Context(), stock.ID)
	if err != nil || !updatedStock.Quantity.Equal(numeric.FromInt(2)) || !updatedStock.AverageUnitCost.Equal(numeric.FromInt(50)) {
		t.Fatalf("stock is %s at cost %s (error: %v), want 2 at 50", updatedStock.Quantity.String(), updatedStock.AverageUnitCost.String(), err)
	}
	refund, err := db.Table("refunds").WhereEq("recorded_by", user.ID).First[models.Refund](client.Context())
	if err != nil || refund.Amount != sale.Total || refund.RecordedAs != "cash" {
		t.Fatalf("refund is %+v (error: %v), want cash refund of %d", refund, err, sale.Total)
	}
	updatedShift, err := model.Find[models.CashierShift](client.Context(), shift.ID)
	if err != nil || updatedShift.ExpectedCash != 0 {
		t.Fatalf("expected shift cash is %d (error: %v), want 0", updatedShift.ExpectedCash, err)
	}
	if count, err := db.Table("sale_returns").WhereEq("sale_id", sale.ID).Count(client.Context()); err != nil || count != 1 {
		t.Fatalf("sale has %d reversal records (error: %v), want 1", count, err)
	}
	reversal, err := model.Query[models.SaleReturn]().WhereEq("sale_id", sale.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count, err := db.Table("inventory_movements").WhereEq("reference_type", "sale_return").WhereEq("reference_id", reversal.ID).Count(client.Context()); err != nil {
		t.Fatal(err)
	} else if count != 1 {
		t.Fatalf("recorded %d restock movements, want 1", count)
	}
	if count, err := db.Table("audit_logs").WhereEq("event", "sale.voided").WhereEq("subject_id", sale.ID).Count(client.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d void audit entries (error: %v), want 1", count, err)
	}
	client.Get("/reports/sales").AssertInertia("Reports/Sales").
		AssertProp("summary.transactions", 0).
		AssertProp("summary.refunds", 0).
		AssertProp("summary.net_sales", 0)
	client.PostJSON(endpoint, payload).AssertStatus(422)
}

func TestCashierWithoutVoidPermissionCannotReverseSale(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Kasir", Email: "no-void-cashier@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "cashier").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Tanpa Izin Void"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "NOVOID", Name: "Toko", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.Get("/sales").AssertInertia("Sales/Index").AssertProp("canVoid", false)
	client.PostJSON("/sales/1/void", map[string]any{"reason": "Tidak boleh", "payment_method_id": 1}).AssertStatus(403)
}
