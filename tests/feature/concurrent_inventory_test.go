package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/models"
)

func TestConcurrentStockTransfersCannotMoveTheSameLastUnitTwice(t *testing.T) {
	databaseURL := concurrentTestDatabase(t)
	first := concurrentClient(t, databaseURL)
	first.Command("migrate").AssertSuccessful()
	first.Command("db:seed").AssertSuccessful()
	second := concurrentClient(t, databaseURL)

	password, err := hash.Make(first.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "concurrent-transfer@example.com", Password: password, IsActive: true}
	if err := model.Create(first.Context(), &user); err != nil {
		t.Fatal(err)
	}
	otherUser := models.User{Name: "Owner Kedua", Email: "concurrent-transfer-second@example.com", Password: password, IsActive: true}
	if err := model.Create(first.Context(), &otherUser); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(first.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Transfer Paralel"}
	if err := model.Create(first.Context(), &business); err != nil {
		t.Fatal(err)
	}
	source := models.Outlet{BusinessID: business.ID, Code: "SRC", Name: "Gudang", IsActive: true}
	destination := models.Outlet{BusinessID: business.ID, Code: "DST", Name: "Toko", IsActive: true}
	for _, outlet := range []*models.Outlet{&source, &destination} {
		if err := model.Create(first.Context(), outlet); err != nil {
			t.Fatal(err)
		}
		if err := model.Create(first.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
			t.Fatal(err)
		}
	}
	if err := model.Create(first.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(first.Context(), &models.UserRole{UserID: otherUser.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Kopi", SKU: "KOPI-XFER", CostPrice: 900, StockTracked: true, IsActive: true}
	if err := model.Create(first.Context(), &product); err != nil {
		t.Fatal(err)
	}
	sourceStock := models.Inventory{ProductID: product.ID, OutletID: source.ID, Quantity: numeric.FromInt(1), AverageUnitCost: numeric.FromInt(900)}
	if err := model.Create(first.Context(), &sourceStock); err != nil {
		t.Fatal(err)
	}
	for i, client := range []*laraveltest.Client{first, second} {
		email := user.Email
		if i == 1 {
			email = otherUser.Email
		}
		client.From("/login").Post("/login", url.Values{"email": {email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	}

	request := map[string]any{
		"destination_outlet_id": destination.ID,
		"reason":                "Kirim stok ke outlet",
		"items":                 []map[string]any{{"product_id": product.ID, "quantity": "1"}},
	}
	start := make(chan struct{})
	responses := make([]*webtest.Response, 2)
	var requests sync.WaitGroup
	for i, client := range []*laraveltest.Client{first, second} {
		requests.Add(1)
		go func(i int, client *laraveltest.Client) {
			defer requests.Done()
			<-start
			responses[i] = client.PostJSON("/inventory/transfers", request)
		}(i, client)
	}
	close(start)
	requests.Wait()

	successes, rejected := 0, 0
	for _, response := range responses {
		switch response.Status {
		case 200:
			if len(response.Redirects) == 0 {
				t.Fatalf("transfer returned HTTP 200 without redirect: %s", response.Body)
			}
			successes++
		case 422:
			if !strings.Contains(strings.ToLower(response.Body), "stok outlet asal tidak mencukupi") {
				t.Fatalf("competing transfer failed for an unexpected reason: %s", response.Body)
			}
			rejected++
		default:
			t.Fatalf("competing transfer returned HTTP %d: %s", response.Status, response.Body)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("concurrent transfers had %d successful and %d rejected requests, want 1 each", successes, rejected)
	}

	updatedSource, err := model.Find[models.Inventory](first.Context(), sourceStock.ID)
	if err != nil || !updatedSource.Quantity.IsZero() {
		t.Fatalf("source stock is %s (error: %v), want 0", updatedSource.Quantity.String(), err)
	}
	destinationStock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", destination.ID).First[models.Inventory](first.Context())
	if err != nil || !destinationStock.Quantity.Equal(numeric.FromInt(1)) {
		t.Fatalf("destination stock is %s (error: %v), want 1", destinationStock.Quantity.String(), err)
	}
	if count, err := db.Table("stock_transfers").WhereEq("source_outlet_id", source.ID).Count(first.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d stock transfers (error: %v), want 1", count, err)
	}
	for _, pair := range []struct {
		outletID int64
		kind     string
		before   numeric.Decimal
		change   numeric.Decimal
		after    numeric.Decimal
	}{{source.ID, "transfer_out", numeric.FromInt(1), numeric.FromInt(-1), numeric.FromInt(0)},
		{destination.ID, "transfer_in", numeric.FromInt(0), numeric.FromInt(1), numeric.FromInt(1)}} {
		movement, err := db.Table("inventory_movements").WhereEq("outlet_id", pair.outletID).WhereEq("kind", pair.kind).First[models.InventoryMovement](first.Context())
		if err != nil || !movement.QuantityBefore.Equal(pair.before) || !movement.QuantityChange.Equal(pair.change) || !movement.QuantityAfter.Equal(pair.after) {
			t.Fatalf("unexpected %s movement: %+v (error: %v)", pair.kind, movement, err)
		}
	}
}

func TestConcurrentPurchaseReceiptsCannotReceiveTheSameOrderQuantityTwice(t *testing.T) {
	databaseURL := concurrentTestDatabase(t)
	first := concurrentClient(t, databaseURL)
	first.Command("migrate").AssertSuccessful()
	first.Command("db:seed").AssertSuccessful()
	second := concurrentClient(t, databaseURL)

	password, err := hash.Make(first.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "concurrent-receipt@example.com", Password: password, IsActive: true}
	if err := model.Create(first.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(first.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Penerimaan Paralel"}
	if err := model.Create(first.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Toko Utama", IsActive: true}
	if err := model.Create(first.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(first.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(first.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	otherUser, _ := addConcurrentCashier(t, first, user.Email, role.ID, outlet, "receipt")
	supplier := models.Supplier{BusinessID: business.ID, Name: "Pemasok", IsActive: true}
	if err := model.Create(first.Context(), &supplier); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Teh", SKU: "TEH-RECEIPT", CostPrice: 800, SellingPrice: 1500, StockTracked: true, IsActive: true}
	if err := model.Create(first.Context(), &product); err != nil {
		t.Fatal(err)
	}
	for i, client := range []*laraveltest.Client{first, second} {
		email := user.Email
		if i == 1 {
			email = otherUser.Email
		}
		client.From("/login").Post("/login", url.Values{"email": {email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	}

	created := first.PostJSON("/purchases", map[string]any{
		"supplier_id": supplier.ID,
		"items":       []map[string]any{{"product_id": product.ID, "quantity": "5", "unit_cost": 800}},
	})
	order, err := db.Table("purchase_orders").WhereEq("supplier_id", supplier.ID).First[models.PurchaseOrder](first.Context())
	if err != nil {
		t.Fatal(err)
	}
	created.AssertRedirect("/purchases/" + strconv.FormatInt(order.ID, 10))
	item, err := db.Table("purchase_order_items").WhereEq("purchase_order_id", order.ID).First[models.PurchaseOrderItem](first.Context())
	if err != nil {
		t.Fatal(err)
	}
	request := map[string]any{"items": []map[string]any{{"purchase_order_item_id": item.ID, "quantity_received": "5"}}}
	start := make(chan struct{})
	responses := make([]*webtest.Response, 2)
	var requests sync.WaitGroup
	for i, client := range []*laraveltest.Client{first, second} {
		requests.Add(1)
		go func(i int, client *laraveltest.Client) {
			defer requests.Done()
			<-start
			responses[i] = client.PostJSON("/purchases/"+strconv.FormatInt(order.ID, 10)+"/receive", request)
		}(i, client)
	}
	close(start)
	requests.Wait()

	successes, rejected := 0, 0
	for _, response := range responses {
		switch response.Status {
		case 200:
			if len(response.Redirects) == 0 {
				t.Fatalf("receipt returned HTTP 200 without a redirect: %s", response.Body)
			}
			successes++
		case 422:
			if !strings.Contains(strings.ToLower(response.Body), "purchase order ini tidak dapat menerima barang lagi") {
				t.Fatalf("competing receipt failed for an unexpected reason: %s", response.Body)
			}
			rejected++
		default:
			t.Fatalf("concurrent receipt returned HTTP %d: %s", response.Status, response.Body)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("concurrent receipts had %d successful and %d rejected requests, want 1 each", successes, rejected)
	}
	updatedItem, err := model.Find[models.PurchaseOrderItem](first.Context(), item.ID)
	if err != nil || !updatedItem.QuantityReceived.Equal(numeric.FromInt(5)) {
		t.Fatalf("received purchase quantity is %s (error: %v), want 5", updatedItem.QuantityReceived.String(), err)
	}
	stock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).First[models.Inventory](first.Context())
	if err != nil || !stock.Quantity.Equal(numeric.FromInt(5)) {
		t.Fatalf("inventory quantity after competing receipts is %s (error: %v), want 5", stock.Quantity.String(), err)
	}
	if count, err := db.Table("goods_receipts").WhereEq("purchase_order_id", order.ID).Count(first.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d goods receipts (error: %v), want 1", count, err)
	}
	if count, err := db.Table("inventory_movements").WhereEq("reference_type", "goods_receipt").Count(first.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d receipt movements (error: %v), want 1", count, err)
	}
}

func TestConcurrentSupplierPaymentsCannotOverpayPurchaseOrder(t *testing.T) {
	databaseURL := concurrentTestDatabase(t)
	first := concurrentClient(t, databaseURL)
	first.Command("migrate").AssertSuccessful()
	first.Command("db:seed").AssertSuccessful()
	second := concurrentClient(t, databaseURL)

	password, err := hash.Make(first.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "concurrent-payment@example.com", Password: password, IsActive: true}
	if err := model.Create(first.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(first.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Pembayaran Paralel"}
	if err := model.Create(first.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Toko Utama", IsActive: true}
	if err := model.Create(first.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(first.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(first.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	otherUser, _ := addConcurrentCashier(t, first, user.Email, role.ID, outlet, "payment")
	supplier := models.Supplier{BusinessID: business.ID, Name: "Pemasok", IsActive: true}
	if err := model.Create(first.Context(), &supplier); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Teh", SKU: "TEH-PAYMENT", CostPrice: 800, SellingPrice: 1500, StockTracked: true, IsActive: true}
	if err := model.Create(first.Context(), &product); err != nil {
		t.Fatal(err)
	}
	for i, client := range []*laraveltest.Client{first, second} {
		email := user.Email
		if i == 1 {
			email = otherUser.Email
		}
		client.From("/login").Post("/login", url.Values{"email": {email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	}
	created := first.PostJSON("/purchases", map[string]any{
		"supplier_id": supplier.ID,
		"items":       []map[string]any{{"product_id": product.ID, "quantity": "5", "unit_cost": 1000}},
	})
	order, err := db.Table("purchase_orders").WhereEq("supplier_id", supplier.ID).First[models.PurchaseOrder](first.Context())
	if err != nil {
		t.Fatal(err)
	}
	orderPath := "/purchases/" + strconv.FormatInt(order.ID, 10)
	created.AssertRedirect(orderPath)
	request := map[string]any{"amount": 3000}
	start := make(chan struct{})
	responses := make([]*webtest.Response, 2)
	var requests sync.WaitGroup
	for i, client := range []*laraveltest.Client{first, second} {
		requests.Add(1)
		go func(i int, client *laraveltest.Client) {
			defer requests.Done()
			<-start
			responses[i] = client.PostJSON(orderPath+"/payments", request)
		}(i, client)
	}
	close(start)
	requests.Wait()

	successes, rejected := 0, 0
	for _, response := range responses {
		switch response.Status {
		case 200:
			if len(response.Redirects) == 0 {
				t.Fatalf("payment returned HTTP 200 without a redirect: %s", response.Body)
			}
			successes++
		case 422:
			if !strings.Contains(strings.ToLower(response.Body), "pembayaran melebihi sisa utang") {
				t.Fatalf("competing payment failed for an unexpected reason: %s", response.Body)
			}
			rejected++
		default:
			t.Fatalf("concurrent supplier payment returned HTTP %d: %s", response.Status, response.Body)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("concurrent supplier payments had %d successful and %d rejected requests, want 1 each", successes, rejected)
	}
	updated, err := model.Find[models.PurchaseOrder](first.Context(), order.ID)
	if err != nil || updated.PaidTotal != 3000 || updated.PaymentStatus != "partial" {
		t.Fatalf("purchase order payment total is %d with status %q (error: %v), want 3000 and partial", updated.PaidTotal, updated.PaymentStatus, err)
	}
	if count, err := db.Table("purchase_payments").WhereEq("purchase_order_id", order.ID).Count(first.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d supplier payments (error: %v), want 1", count, err)
	}
}

func TestConcurrentStockOutAndCheckoutCannotOversellTheLastUnit(t *testing.T) {
	databaseURL := concurrentTestDatabase(t)
	first := concurrentClient(t, databaseURL)
	first.Command("migrate").AssertSuccessful()
	first.Command("db:seed").AssertSuccessful()
	second := concurrentClient(t, databaseURL)

	password, err := hash.Make(first.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "concurrent-stock-out@example.com", Password: password, IsActive: true}
	if err := model.Create(first.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(first.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Stok Paralel"}
	if err := model.Create(first.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Toko Utama", IsActive: true}
	if err := model.Create(first.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(first.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(first.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir Utama", IsActive: true}
	if err := model.Create(first.Context(), &register); err != nil {
		t.Fatal(err)
	}
	shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID, Status: "open", OpenedAt: time.Now().UTC()}
	if err := model.Create(first.Context(), &shift); err != nil {
		t.Fatal(err)
	}
	cash := models.PaymentMethod{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(first.Context(), &cash); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Air Mineral", SKU: "AIR-RACE", SellingPrice: 1000, CostPrice: 700, StockTracked: true, IsActive: true}
	if err := model.Create(first.Context(), &product); err != nil {
		t.Fatal(err)
	}
	stock := models.Inventory{ProductID: product.ID, OutletID: outlet.ID, Quantity: numeric.FromInt(1), AverageUnitCost: numeric.FromInt(700)}
	if err := model.Create(first.Context(), &stock); err != nil {
		t.Fatal(err)
	}
	for _, client := range []*laraveltest.Client{first, second} {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	}

	requestsByRoute := []struct {
		path string
		body map[string]any
	}{
		{path: "/inventory/movements", body: map[string]any{
			"product_id": product.ID, "kind": "out", "quantity": "1", "reason": "Barang rusak saat pengecekan",
		}},
		{path: "/pos/checkout", body: map[string]any{
			"idempotency_key": "stock-out-checkout-race",
			"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
			"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 1000}},
		}},
	}
	start := make(chan struct{})
	responses := make([]*webtest.Response, len(requestsByRoute))
	var requests sync.WaitGroup
	for i, input := range requestsByRoute {
		client := first
		if i == 1 {
			client = second
		}
		requests.Add(1)
		go func(i int, client *laraveltest.Client, input struct {
			path string
			body map[string]any
		}) {
			defer requests.Done()
			<-start
			responses[i] = client.PostJSON(input.path, input.body)
		}(i, client, input)
	}
	close(start)
	requests.Wait()

	successes, rejected := 0, 0
	for _, response := range responses {
		switch response.Status {
		case 200:
			if len(response.Redirects) == 0 {
				t.Fatalf("stock operation returned HTTP 200 without redirect: %s", response.Body)
			}
			successes++
		case 422:
			if !strings.Contains(strings.ToLower(response.Body), "stok") {
				t.Fatalf("competing stock operation failed for an unexpected reason: %s", response.Body)
			}
			rejected++
		default:
			t.Fatalf("competing stock operation returned HTTP %d: %s", response.Status, response.Body)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("concurrent stock operations had %d successful and %d rejected requests, want 1 each", successes, rejected)
	}

	updatedStock, err := model.Find[models.Inventory](first.Context(), stock.ID)
	if err != nil || !updatedStock.Quantity.IsZero() {
		t.Fatalf("stock after the competing operations is %s (error: %v), want 0", updatedStock.Quantity.String(), err)
	}
	movements, err := db.Table("inventory_movements").WhereEq("product_id", product.ID).Get[models.InventoryMovement](first.Context())
	if err != nil || len(movements) != 1 {
		t.Fatalf("recorded %d inventory movements for the last unit (error: %v), want 1", len(movements), err)
	}
	sales, err := db.Table("sales").WhereEq("outlet_id", outlet.ID).Count(first.Context())
	if err != nil || sales > 1 || (sales == 1 && movements[0].Kind != "sale") || (sales == 0 && movements[0].Kind != "adjustment_out") {
		t.Fatalf("recorded %d sales and movement %q after the race (error: %v), want one matching winner", sales, movements[0].Kind, err)
	}
	updatedShift, err := model.Find[models.CashierShift](first.Context(), shift.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantCash := int64(0)
	if sales == 1 {
		wantCash = 1000
	}
	if updatedShift.ExpectedCash != wantCash {
		t.Fatalf("expected cash after the race is %d, want %d", updatedShift.ExpectedCash, wantCash)
	}

	editProduct := models.Product{BusinessID: business.ID, Name: "Susu UHT", SKU: "SUSU-EDIT-RACE", SellingPrice: 2000, CostPrice: 1200, StockTracked: true, IsActive: true}
	if err := model.Create(first.Context(), &editProduct); err != nil {
		t.Fatal(err)
	}
	editStock := models.Inventory{ProductID: editProduct.ID, OutletID: outlet.ID, Quantity: numeric.FromInt(1), AverageUnitCost: numeric.FromInt(1200)}
	if err := model.Create(first.Context(), &editStock); err != nil {
		t.Fatal(err)
	}
	editPath := "/products/" + strconv.FormatInt(editProduct.ID, 10)
	editRequest := map[string]any{
		"name": editProduct.Name, "sku": editProduct.SKU, "cost_price": 1200, "selling_price": 2000,
		"minimum_stock": "0", "stock_quantity": "0", "stock_tracked": true, "tracks_expiry": false, "is_active": true,
	}
	checkoutRequest := map[string]any{
		"idempotency_key": "product-edit-checkout-race",
		"items":           []map[string]any{{"product_id": editProduct.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 2000}},
	}
	start = make(chan struct{})
	responses = make([]*webtest.Response, 2)
	for i, client := range []*laraveltest.Client{first, second} {
		requests.Add(1)
		go func(i int, client *laraveltest.Client) {
			defer requests.Done()
			<-start
			if i == 0 {
				responses[i] = client.PutJSON(editPath, editRequest)
				return
			}
			responses[i] = client.PostJSON("/pos/checkout", checkoutRequest)
		}(i, client)
	}
	close(start)
	requests.Wait()
	for i, response := range responses {
		if response.Status == 200 && len(response.Redirects) > 0 {
			continue
		}
		if i == 1 && response.Status == 422 && strings.Contains(strings.ToLower(response.Body), "stok") {
			continue
		}
		t.Fatalf("product-edit race request %d returned HTTP %d: %s", i, response.Status, response.Body)
	}
	updatedEditStock, err := model.Find[models.Inventory](first.Context(), editStock.ID)
	if err != nil || !updatedEditStock.Quantity.IsZero() {
		t.Fatalf("stock after product edit and checkout race is %s (error: %v), want 0", updatedEditStock.Quantity.String(), err)
	}
	editSales, err := db.Table("sales").WhereEq("cashier_id", user.ID).WhereEq("idempotency_key", "product-edit-checkout-race").Count(first.Context())
	if err != nil || editSales > 1 {
		t.Fatalf("recorded %d sales after product-edit race (error: %v), want at most 1", editSales, err)
	}
	editMovements, err := db.Table("inventory_movements").WhereEq("product_id", editProduct.ID).Get[models.InventoryMovement](first.Context())
	if err != nil || len(editMovements) != 1 {
		t.Fatalf("recorded %d inventory movements after product-edit race (error: %v), want exactly 1", len(editMovements), err)
	}
	if editSales == 1 && editMovements[0].Kind != "sale" {
		t.Fatalf("movement kind is %q with a completed sale, want sale", editMovements[0].Kind)
	}
	if editSales == 0 && editMovements[0].Kind != "product_stock_set" {
		t.Fatalf("movement kind is %q without a sale, want product_stock_set", editMovements[0].Kind)
	}
}
