package feature_test

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/tests"
)

func TestCashierCheckoutDeductsStockAndReconcilesCashAtomically(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Kasir", Email: "cashier@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko Contoh"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Toko Utama", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	assignment := models.UserRole{UserID: user.ID, RoleID: role.ID}
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatal(err)
	}
	membership := models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}
	register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir 1", IsActive: true}
	if err := model.Create(client.Context(), &register); err != nil {
		t.Fatal(err)
	}
	cash := models.PaymentMethod{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(client.Context(), &cash); err != nil {
		t.Fatal(err)
	}
	parent := models.Product{BusinessID: business.ID, Name: "Kopi", SKU: "KOPI", IsActive: true}
	if err := model.Create(client.Context(), &parent); err != nil {
		t.Fatal(err)
	}
	variantLabel := "500 g"
	product := models.Product{BusinessID: business.ID, ParentProductID: &parent.ID, VariantLabel: &variantLabel,
		Name: parent.Name, SKU: "KOPI-01", CostPrice: 800, SellingPrice: 1500,
		MinimumStock: numeric.FromInt(1), StockTracked: true, TracksExpiry: true, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	customer := models.Customer{BusinessID: business.ID, Name: "Pelanggan POS", Phone: stringPointer("081200000001"), MembershipNumber: stringPointer("MEM-001"), IsActive: true}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}
	loyalty := models.LoyaltySettings{BusinessID: business.ID, IsEnabled: true, EarnAmount: 1000, PointValue: 100}
	if err := model.Create(client.Context(), &loyalty); err != nil {
		t.Fatal(err)
	}
	inventory := models.Inventory{ProductID: product.ID, OutletID: outlet.ID, Quantity: numeric.New(3000, 3), AverageUnitCost: numeric.FromInt(800)}
	if err := model.Create(client.Context(), &inventory); err != nil {
		t.Fatal(err)
	}
	for _, batch := range []models.InventoryBatch{
		{ProductID: product.ID, OutletID: outlet.ID, BatchNumber: stringPointer("LOT-OLD"), ExpiresOn: expiryDate("2099-01-01"), Quantity: numeric.FromInt(1), UnitCost: numeric.FromInt(800)},
		{ProductID: product.ID, OutletID: outlet.ID, BatchNumber: stringPointer("LOT-NEW"), ExpiresOn: expiryDate("2099-02-01"), Quantity: numeric.FromInt(2), UnitCost: numeric.FromInt(800)},
	} {
		if err := model.Create(client.Context(), &batch); err != nil {
			t.Fatal(err)
		}
	}

	client.From("/login").Post("/login", url.Values{"email": {"cashier@example.com"}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/shifts", map[string]any{"opening_cash": 10000}).AssertRedirect("/pos")
	client.Get("/pos?q=KOPI-01").AssertInertia("POS/Index")
	client.PostJSON("/pos/holds", map[string]any{
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"customer_id":     customer.ID,
		"discount_amount": 100,
		"note":            "Pelanggan kembali sebentar",
	}).AssertRedirect("/pos")
	held, err := db.Table("pos_holds").WhereEq("cashier_id", user.ID).First[models.POSHold](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Get("/pos").AssertInertia("POS/Index").AssertProp("heldTransactions.0.discount_amount", 100)
	client.PostJSON(fmt.Sprintf("/pos/holds/%d/resume", held.ID), map[string]any{}).AssertRedirect("/pos")
	client.Get("/pos").AssertInertia("POS/Index").
		AssertProp("resumedHold.id", held.ID).
		AssertProp("resumedHold.items.0.product.name", "Kopi")
	client.PostJSON("/pos/holds", map[string]any{
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "2"}},
		"customer_id":     customer.ID,
		"discount_amount": 500,
		"note":            "Pelanggan sudah kembali",
	}).AssertRedirect("/pos")
	holdCount, err := db.Table("pos_holds").WhereEq("cashier_id", user.ID).Count(client.Context())
	if err != nil || holdCount != 1 {
		t.Fatalf("stored %d holds after updating resumed transaction, want 1 (error: %v)", holdCount, err)
	}
	updatedHold, err := model.Find[models.POSHold](client.Context(), held.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedHold.DiscountAmount != 500 || updatedHold.Note == nil || *updatedHold.Note != "Pelanggan sudah kembali" {
		t.Fatalf("updated hold is %+v, want the changed discount and note", updatedHold)
	}
	client.PostJSON(fmt.Sprintf("/pos/holds/%d/resume", held.ID), map[string]any{}).AssertRedirect("/pos")
	client.Get("/pos").AssertInertia("POS/Index").AssertProp("resumedHold.discount_amount", 500)
	client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "underpaid-checkout-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "2"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 2499}},
		"discount_amount": 500,
	}).AssertStatus(422)
	client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "oversold-checkout-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "4"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 6000}},
	}).AssertStatus(422)
	secondProduct := models.Product{BusinessID: business.ID, Name: "Biskuit", SKU: "BISKUIT-01", CostPrice: 100, SellingPrice: 500, StockTracked: true, IsActive: true}
	if err := model.Create(client.Context(), &secondProduct); err != nil {
		t.Fatal(err)
	}
	secondInventory := models.Inventory{ProductID: secondProduct.ID, OutletID: outlet.ID, Quantity: numeric.FromInt(1), AverageUnitCost: numeric.FromInt(100)}
	if err := model.Create(client.Context(), &secondInventory); err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "mixed-stock-checkout-01",
		"items": []map[string]any{
			{"product_id": product.ID, "quantity": "1"},
			{"product_id": secondProduct.ID, "quantity": "2"},
		},
		"payments": []map[string]any{{"payment_method_id": cash.ID, "amount": 3000}},
	}).AssertStatus(422)
	unchangedStock, err := model.Find[models.Inventory](client.Context(), inventory.ID)
	if err != nil || !unchangedStock.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("first product stock after rejected mixed checkout is %s (error: %v), want 3", unchangedStock.Quantity.String(), err)
	}
	unchangedSecondStock, err := model.Find[models.Inventory](client.Context(), secondInventory.ID)
	if err != nil || !unchangedSecondStock.Quantity.Equal(numeric.FromInt(1)) {
		t.Fatalf("second product stock after rejected mixed checkout is %s (error: %v), want 1", unchangedSecondStock.Quantity.String(), err)
	}
	product.IsActive = false
	if err := model.Save(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "inactive-product-checkout-01",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 1500}},
	}).AssertStatus(422)
	product.IsActive = true
	if err := model.Save(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"underpaid-checkout-0001", "oversold-checkout-0001", "mixed-stock-checkout-01", "inactive-product-checkout-01"} {
		if exists, err := db.Table("sales").WhereEq("idempotency_key", key).Exists(client.Context()); err != nil || exists {
			t.Fatalf("invalid checkout %q created a sale (exists=%t, error=%v)", key, exists, err)
		}
	}
	unchangedStock, err = model.Find[models.Inventory](client.Context(), inventory.ID)
	if err != nil || !unchangedStock.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("stock after rejected checkouts is %s (error: %v), want 3", unchangedStock.Quantity.String(), err)
	}
	checkoutResponse := client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "checkout-request-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "2"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 2500}},
		"discount_amount": 500,
		"customer_id":     customer.ID,
	})
	sale, err := model.Query[models.Sale]().WhereEq("idempotency_key", "checkout-request-0001").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	salePath := fmt.Sprintf("/sales/%d", sale.ID)
	checkoutResponse.AssertRedirect(salePath + "/receipt")
	holdCount, err = db.Table("pos_holds").WhereEq("cashier_id", user.ID).Count(client.Context())
	if err != nil || holdCount != 0 {
		t.Fatalf("stored %d holds after checkout, want 0 (error: %v)", holdCount, err)
	}

	updated, err := model.Find[models.Inventory](client.Context(), inventory.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Quantity.Equal(numeric.FromInt(1)) {
		t.Fatalf("inventory quantity is %s, want 1", updated.Quantity.String())
	}
	allocatedBatches, err := db.Table("inventory_batches").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).OrderBy("expires_on").Get[models.InventoryBatch](client.Context())
	if err != nil || len(allocatedBatches) != 2 || !allocatedBatches[0].Quantity.IsZero() || !allocatedBatches[1].Quantity.Equal(numeric.FromInt(1)) {
		t.Fatalf("FEFO batches after checkout are %+v (error: %v), want 0 in the first lot and 1 in the second", allocatedBatches, err)
	}
	saleLines, err := db.Table("sale_items").WhereEq("sale_id", sale.ID).Get[models.SaleItem](client.Context())
	if err != nil || len(saleLines) != 1 {
		t.Fatalf("recorded %d sale lines (error: %v), want one", len(saleLines), err)
	}
	saleBatchAllocations, err := db.Table("sale_item_batches").WhereEq("sale_item_id", saleLines[0].ID).Count(client.Context())
	if err != nil || saleBatchAllocations != 2 {
		t.Fatalf("recorded %d sale lot allocations (error: %v), want two", saleBatchAllocations, err)
	}
	shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).First[models.CashierShift](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shift.ExpectedCash != 12500 {
		t.Fatalf("expected cash is %d, want 12500", shift.ExpectedCash)
	}
	movements, err := db.Table("inventory_movements").WhereEq("reference_type", "sale").WhereEq("reference_id", sale.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if movements != 1 {
		t.Fatalf("recorded %d inventory movements, want 1", movements)
	}
	duplicate := client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "checkout-request-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "2"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 2500}},
		"discount_amount": 500,
		"customer_id":     customer.ID,
	})
	duplicate.AssertRedirect(salePath + "/receipt")
	sales, err := db.Table("sales").WhereEq("business_id", business.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sales != 1 {
		t.Fatalf("created %d sales, want exactly one", sales)
	}
	sale, err = model.Find[models.Sale](client.Context(), sale.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sale.CustomerID == nil || *sale.CustomerID != customer.ID {
		t.Fatalf("sale customer is %v, want %d", sale.CustomerID, customer.ID)
	}
	if sale.Subtotal != 3000 || sale.DiscountTotal != 500 || sale.Total != 2500 {
		t.Fatalf("sale totals are subtotal=%d discount=%d total=%d, want 3000/500/2500", sale.Subtotal, sale.DiscountTotal, sale.Total)
	}
	if sale.LoyaltyPointsEarned != 2 {
		t.Fatalf("sale earned %d loyalty points, want 2", sale.LoyaltyPointsEarned)
	}
	items, err := db.Table("sale_items").WhereEq("sale_id", sale.ID).Get[models.SaleItem](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].DiscountAmount != 500 || items[0].LineTotal != 2500 || items[0].ProductName != "Kopi · 500 g" {
		t.Fatalf("sale line discount/total are %+v, want discount 500 and total 2500", items)
	}
	saleItemID := items[0].ID
	client.PostJSON(salePath+"/returns", map[string]any{
		"reason":            "Barang dikembalikan",
		"payment_method_id": cash.ID,
		"items":             []map[string]any{{"sale_item_id": saleItemID, "quantity": "1", "restock": true}},
	}).AssertRedirect(salePath + "/receipt")
	updated, err = model.Find[models.Inventory](client.Context(), inventory.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Quantity.Equal(numeric.FromInt(2)) {
		t.Fatalf("inventory after partial return is %s, want 2", updated.Quantity.String())
	}
	allocatedBatches, err = db.Table("inventory_batches").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).OrderBy("expires_on").Get[models.InventoryBatch](client.Context())
	if err != nil || !allocatedBatches[0].Quantity.Equal(numeric.FromInt(1)) || !allocatedBatches[1].Quantity.Equal(numeric.FromInt(1)) {
		t.Fatalf("lot balances after first restocked return are %+v (error: %v), want 1 in each lot", allocatedBatches, err)
	}
	returnedSale, err := model.Find[models.Sale](client.Context(), sale.ID)
	if err != nil {
		t.Fatal(err)
	}
	if returnedSale.Status != "partially_returned" {
		t.Fatalf("sale status is %s, want partially_returned", returnedSale.Status)
	}
	client.PostJSON(salePath+"/returns", map[string]any{
		"reason":            "Barang dikembalikan",
		"payment_method_id": cash.ID,
		"items":             []map[string]any{{"sale_item_id": saleItemID, "quantity": "1", "restock": true}},
	}).AssertRedirect(salePath + "/receipt")
	updated, err = model.Find[models.Inventory](client.Context(), inventory.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("inventory after full return is %s, want 3", updated.Quantity.String())
	}
	allocatedBatches, err = db.Table("inventory_batches").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).OrderBy("expires_on").Get[models.InventoryBatch](client.Context())
	if err != nil || len(allocatedBatches) != 2 || !allocatedBatches[0].Quantity.Equal(numeric.FromInt(1)) || !allocatedBatches[1].Quantity.Equal(numeric.FromInt(2)) {
		t.Fatalf("lot balances after full restocked return are %+v (error: %v), want original 1/2", allocatedBatches, err)
	}
	for _, batch := range allocatedBatches {
		batch.ExpiresOn = expiryDate("2000-01-01")
		if err := model.Save(client.Context(), &batch); err != nil {
			t.Fatal(err)
		}
	}
	client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "expired-lot-checkout-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 1500}},
	}).AssertStatus(422)
	if exists, err := db.Table("sales").WhereEq("idempotency_key", "expired-lot-checkout-0001").Exists(client.Context()); err != nil || exists {
		t.Fatalf("expired lot checkout created a sale (exists=%t, error=%v)", exists, err)
	}
	returnedSale, err = model.Find[models.Sale](client.Context(), sale.ID)
	if err != nil {
		t.Fatal(err)
	}
	if returnedSale.Status != "returned" {
		t.Fatalf("sale status is %s, want returned", returnedSale.Status)
	}
	client.PostJSON(salePath+"/returns", map[string]any{
		"reason":            "Retur melebihi jumlah pembelian",
		"payment_method_id": cash.ID,
		"items":             []map[string]any{{"sale_item_id": saleItemID, "quantity": "1", "restock": true}},
	}).AssertStatus(422)
	returnCount, err := db.Table("sale_returns").WhereEq("sale_id", sale.ID).Count(client.Context())
	if err != nil || returnCount != 2 {
		t.Fatalf("sale has %d returns after rejected excess return (error: %v), want 2", returnCount, err)
	}
	updatedCustomer, err := model.Find[models.Customer](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedCustomer.LoyaltyPoints != 0 {
		t.Fatalf("customer has %d points after full return, want 0", updatedCustomer.LoyaltyPoints)
	}
	loyaltyRows, err := db.Table("loyalty_transactions").WhereEq("sale_id", sale.ID).OrderBy("id").Get[models.LoyaltyTransaction](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(loyaltyRows) != 3 || loyaltyRows[0].Kind != "earned" || loyaltyRows[0].PointsChange != 2 ||
		loyaltyRows[1].Kind != "earned_reversed" || loyaltyRows[1].PointsChange != -1 ||
		loyaltyRows[2].Kind != "earned_reversed" || loyaltyRows[2].PointsChange != -1 {
		t.Fatalf("loyalty return ledger is %+v, want earned 2 points and two proportional reversals of 1", loyaltyRows)
	}
	client.PostJSON("/pos/holds", map[string]any{
		"items": []map[string]any{{"product_id": product.ID, "quantity": "1"}},
	}).AssertRedirect("/pos")
	remainingHold, err := db.Table("pos_holds").WhereEq("cashier_id", user.ID).First[models.POSHold](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Delete(fmt.Sprintf("/pos/holds/%d", remainingHold.ID)).AssertRedirect("/pos")
	holdCount, err = db.Table("pos_holds").WhereEq("cashier_id", user.ID).Count(client.Context())
	if err != nil || holdCount != 0 {
		t.Fatalf("stored %d holds after discard, want 0 (error: %v)", holdCount, err)
	}
	shift, err = db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).First[models.CashierShift](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shift.ExpectedCash != 10000 {
		t.Fatalf("expected cash after refund is %d, want 10000", shift.ExpectedCash)
	}
	refunds, err := db.Table("refunds as r").Join("sale_returns as sr", "sr.id", "=", "r.sale_return_id").WhereEq("sr.sale_id", sale.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if refunds != 2 {
		t.Fatalf("recorded %d refunds, want two partial refunds", refunds)
	}
	client.Get("/customers?q=MEM-001").AssertInertia("Customers/Index").
		AssertProp("customers.data.0.total_spent", 0).
		AssertProp("customers.data.0.transaction_count", 1).
		AssertProp("customers.data.0.segment", "new")
	client.Get("/reports/sales").AssertInertia("Reports/Sales").
		AssertProp("summary.transactions", 1).
		AssertProp("summary.refunds", 2500).
		AssertProp("summary.net_sales", 0).
		AssertProp("summary.gross_profit", 0)
}

func TestCashierCannotCheckoutWithoutOpenShift(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Kasir", Email: "shift-required@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "cashier").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Shift Wajib"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "SHIFT", Name: "Toko Shift", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	method := models.PaymentMethod{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(client.Context(), &method); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Air Mineral", SKU: "SHIFT-01", SellingPrice: 1500, StockTracked: true, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	stock := models.Inventory{ProductID: product.ID, OutletID: outlet.ID, Quantity: numeric.FromInt(3)}
	if err := model.Create(client.Context(), &stock); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/outlet", map[string]any{"outlet_id": outlet.ID})
	client.Get("/pos").AssertInertia("POS/Index").AssertProp("hasShift", false)
	client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "checkout-without-shift-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": method.ID, "amount": 1500}},
	}).AssertStatus(422)
	if count, err := db.Table("sales").WhereEq("business_id", business.ID).Count(client.Context()); err != nil || count != 0 {
		t.Fatalf("created %d sales without an open shift (error: %v), want 0", count, err)
	}
	updatedStock, err := model.Find[models.Inventory](client.Context(), stock.ID)
	if err != nil || !updatedStock.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("stock after checkout without a shift is %s (error: %v), want 3", updatedStock.Quantity.String(), err)
	}
}

func stringPointer(value string) *string { return &value }

func expiryDate(value string) *time.Time {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		panic(err)
	}
	return &parsed
}
