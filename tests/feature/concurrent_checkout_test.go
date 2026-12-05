package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/bootstrap"
	"app/models"
	"app/tests"
)

func TestConcurrentDuplicateCheckoutCreatesOneSaleAndDeductsStockOnce(t *testing.T) {
	databaseURL := concurrentTestDatabase(t)
	first := concurrentClient(t, databaseURL)
	first.Command("migrate").AssertSuccessful()
	first.Command("db:seed").AssertSuccessful()
	second := concurrentClient(t, databaseURL)

	password, err := hash.Make(first.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Kasir", Email: "concurrent-checkout@example.com", Password: password, IsActive: true}
	if err := model.Create(first.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(first.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko Concurrency"}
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
	register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir 1", IsActive: true}
	if err := model.Create(first.Context(), &register); err != nil {
		t.Fatal(err)
	}
	cash := models.PaymentMethod{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(first.Context(), &cash); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Air Mineral", SKU: "AIR-01", CostPrice: 700, SellingPrice: 1000, StockTracked: true, IsActive: true}
	if err := model.Create(first.Context(), &product); err != nil {
		t.Fatal(err)
	}
	inventory := models.Inventory{ProductID: product.ID, OutletID: outlet.ID, Quantity: numeric.FromInt(2), AverageUnitCost: numeric.FromInt(700)}
	if err := model.Create(first.Context(), &inventory); err != nil {
		t.Fatal(err)
	}
	shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID, Status: "open", OpenedAt: time.Now().UTC()}
	if err := model.Create(first.Context(), &shift); err != nil {
		t.Fatal(err)
	}
	for _, client := range []*laraveltest.Client{first, second} {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	}
	request := map[string]any{
		"idempotency_key": "same-checkout-from-two-connections",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 1000}},
	}

	start := make(chan struct{})
	responses := make([]*webtest.Response, 2)
	var requests sync.WaitGroup
	for i, client := range []*laraveltest.Client{first, second} {
		requests.Add(1)
		go func(i int, client *laraveltest.Client) {
			defer requests.Done()
			<-start
			responses[i] = client.PostJSON("/pos/checkout", request)
		}(i, client)
	}
	close(start)
	requests.Wait()

	sale, err := db.Table("sales").WhereEq("idempotency_key", "same-checkout-from-two-connections").First[models.Sale](first.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, response := range responses {
		response.AssertRedirect("/sales/" + strconv.FormatInt(sale.ID, 10) + "/receipt")
	}
	if count, err := db.Table("sales").WhereEq("idempotency_key", "same-checkout-from-two-connections").Count(first.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d sales for one concurrent checkout key (error: %v), want 1", count, err)
	}
	updatedInventory, err := model.Find[models.Inventory](first.Context(), inventory.ID)
	if err != nil || !updatedInventory.Quantity.Equal(numeric.FromInt(1)) {
		t.Fatalf("inventory after duplicate checkout is %s (error: %v), want 1", updatedInventory.Quantity.String(), err)
	}
	updatedShift, err := model.Find[models.CashierShift](first.Context(), shift.ID)
	if err != nil || updatedShift.ExpectedCash != 1000 {
		t.Fatalf("expected cash after duplicate checkout is %d (error: %v), want 1000", updatedShift.ExpectedCash, err)
	}
	if movements, err := db.Table("inventory_movements").WhereEq("reference_type", "sale").WhereEq("reference_id", sale.ID).Count(first.Context()); err != nil || movements != 1 {
		t.Fatalf("recorded %d inventory movements for one sale (error: %v), want 1", movements, err)
	}

	secondCashier, secondShift := addConcurrentCashier(t, first, user.Email, role.ID, outlet, "two")
	thirdCashier, thirdShift := addConcurrentCashier(t, first, user.Email, role.ID, outlet, "three")
	competingClients := []*laraveltest.Client{concurrentClient(t, databaseURL), concurrentClient(t, databaseURL)}
	for i, client := range competingClients {
		cashier := secondCashier
		if i == 1 {
			cashier = thirdCashier
		}
		client.From("/login").Post("/login", url.Values{"email": {cashier.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	}
	competingRequests := []map[string]any{
		{"idempotency_key": "cashier-two-last-stock", "items": []map[string]any{{"product_id": product.ID, "quantity": "1"}}, "payments": []map[string]any{{"payment_method_id": cash.ID, "amount": 1000}}},
		{"idempotency_key": "cashier-three-last-stock", "items": []map[string]any{{"product_id": product.ID, "quantity": "1"}}, "payments": []map[string]any{{"payment_method_id": cash.ID, "amount": 1000}}},
	}
	start = make(chan struct{})
	responses = make([]*webtest.Response, 2)
	for i, client := range competingClients {
		requests.Add(1)
		go func(i int, client *laraveltest.Client) {
			defer requests.Done()
			<-start
			responses[i] = client.PostJSON("/pos/checkout", competingRequests[i])
		}(i, client)
	}
	close(start)
	requests.Wait()
	successes, rejected := 0, 0
	for _, response := range responses {
		switch response.Status {
		case 200:
			if len(response.Redirects) == 0 {
				t.Fatalf("concurrent checkout reached HTTP 200 without a redirect: %s", response.Body)
			}
			successes++
		case 422:
			if !strings.Contains(strings.ToLower(response.Body), "stok tidak mencukupi") {
				t.Fatalf("competing checkout was rejected for an unexpected reason: %s", response.Body)
			}
			rejected++
		default:
			t.Fatalf("concurrent last-stock checkout returned HTTP %d: %s", response.Status, response.Body)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("concurrent last-stock checkout had %d successful and %d rejected requests, want 1 each", successes, rejected)
	}
	updatedInventory, err = model.Find[models.Inventory](first.Context(), inventory.ID)
	if err != nil || !updatedInventory.Quantity.IsZero() {
		t.Fatalf("inventory after competing checkouts is %s (error: %v), want 0", updatedInventory.Quantity.String(), err)
	}
	if count, err := db.Table("sales").WhereEq("outlet_id", outlet.ID).Count(first.Context()); err != nil || count != 2 {
		t.Fatalf("recorded %d sales after duplicate and competing checkouts (error: %v), want 2", count, err)
	}
	if count, err := db.Table("inventory_movements").WhereEq("reference_type", "sale").Count(first.Context()); err != nil || count != 2 {
		t.Fatalf("recorded %d sale inventory movements (error: %v), want 2", count, err)
	}
	updatedSecondShift, err := model.Find[models.CashierShift](first.Context(), secondShift.ID)
	if err != nil {
		t.Fatal(err)
	}
	updatedThirdShift, err := model.Find[models.CashierShift](first.Context(), thirdShift.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedSecondShift.ExpectedCash+updatedThirdShift.ExpectedCash != 1000 {
		t.Fatalf("cash across competing shifts is %d, want exactly 1000", updatedSecondShift.ExpectedCash+updatedThirdShift.ExpectedCash)
	}
}

func TestConcurrentReturnsCannotRefundTheSameSaleItemTwice(t *testing.T) {
	databaseURL := concurrentTestDatabase(t)
	first := concurrentClient(t, databaseURL)
	first.Command("migrate").AssertSuccessful()
	first.Command("db:seed").AssertSuccessful()
	second := concurrentClient(t, databaseURL)

	password, err := hash.Make(first.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "concurrent-return@example.com", Password: password, IsActive: true}
	if err := model.Create(first.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(first.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Retur Paralel"}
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
	cash := models.PaymentMethod{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(first.Context(), &cash); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Air Mineral", SKU: "AIR-RETURN", CostPrice: 500, SellingPrice: 1000, StockTracked: true, IsActive: true}
	if err := model.Create(first.Context(), &product); err != nil {
		t.Fatal(err)
	}
	stock := models.Inventory{ProductID: product.ID, OutletID: outlet.ID, Quantity: numeric.FromInt(2), AverageUnitCost: numeric.FromInt(500)}
	if err := model.Create(first.Context(), &stock); err != nil {
		t.Fatal(err)
	}
	shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID, Status: "open", ExpectedCash: 5000, OpenedAt: time.Now().UTC()}
	if err := model.Create(first.Context(), &shift); err != nil {
		t.Fatal(err)
	}
	otherUser, otherShift := addConcurrentCashier(t, first, user.Email, role.ID, outlet, "return")
	otherShift.ExpectedCash = 5000
	if err := model.Save(first.Context(), &otherShift); err != nil {
		t.Fatal(err)
	}
	for i, client := range []*laraveltest.Client{first, second} {
		email := user.Email
		if i == 1 {
			email = otherUser.Email
		}
		client.From("/login").Post("/login", url.Values{"email": {email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	}

	checkout := first.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "concurrent-return-sale-0001",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"payments":        []map[string]any{{"payment_method_id": cash.ID, "amount": 1000}},
	})
	sale, err := db.Table("sales").WhereEq("idempotency_key", "concurrent-return-sale-0001").First[models.Sale](first.Context())
	if err != nil {
		t.Fatal(err)
	}
	checkout.AssertRedirect("/sales/" + strconv.FormatInt(sale.ID, 10) + "/receipt")
	line, err := db.Table("sale_items").WhereEq("sale_id", sale.ID).First[models.SaleItem](first.Context())
	if err != nil {
		t.Fatal(err)
	}
	returnRequest := map[string]any{
		"reason":            "Pelanggan mengembalikan barang",
		"payment_method_id": cash.ID,
		"items":             []map[string]any{{"sale_item_id": line.ID, "quantity": "1", "restock": true}},
	}
	start := make(chan struct{})
	responses := make([]*webtest.Response, 2)
	var requests sync.WaitGroup
	for i, client := range []*laraveltest.Client{first, second} {
		requests.Add(1)
		go func(i int, client *laraveltest.Client) {
			defer requests.Done()
			<-start
			responses[i] = client.PostJSON("/sales/"+strconv.FormatInt(sale.ID, 10)+"/returns", returnRequest)
		}(i, client)
	}
	close(start)
	requests.Wait()

	successes, rejected := 0, 0
	for _, response := range responses {
		switch response.Status {
		case 200:
			if len(response.Redirects) == 0 {
				t.Fatalf("return returned HTTP 200 without a redirect: %s", response.Body)
			}
			successes++
		case 422:
			if !strings.Contains(strings.ToLower(response.Body), "transaksi ini tidak dapat diretur lagi") {
				t.Fatalf("competing return failed for an unexpected reason: %s", response.Body)
			}
			rejected++
		default:
			t.Fatalf("concurrent return returned HTTP %d: %s", response.Status, response.Body)
		}
	}
	if successes != 1 || rejected != 1 {
		t.Fatalf("concurrent returns had %d successful and %d rejected requests, want 1 each", successes, rejected)
	}
	updated, err := model.Find[models.Inventory](first.Context(), stock.ID)
	if err != nil || !updated.Quantity.Equal(numeric.FromInt(2)) {
		t.Fatalf("stock after competing return is %s (error: %v), want 2", updated.Quantity.String(), err)
	}
	if count, err := db.Table("sale_returns").WhereEq("sale_id", sale.ID).Count(first.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d returns for one item (error: %v), want 1", count, err)
	}
	if count, err := db.Table("refunds").Count(first.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d refunds for one returned item (error: %v), want 1", count, err)
	}
	if count, err := db.Table("inventory_movements").WhereEq("reference_type", "sale_return").Count(first.Context()); err != nil || count != 1 {
		t.Fatalf("recorded %d stock return movements (error: %v), want 1", count, err)
	}
}

func TestConcurrentShiftCloseAndCashMovementPreserveCashLedger(t *testing.T) {
	databaseURL := concurrentTestDatabase(t)
	first := concurrentClient(t, databaseURL)
	first.Command("migrate").AssertSuccessful()
	first.Command("db:seed").AssertSuccessful()
	second := concurrentClient(t, databaseURL)

	password, err := hash.Make(first.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "concurrent-shift-close@example.com", Password: password, IsActive: true}
	if err := model.Create(first.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(first.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Rekonsiliasi Paralel"}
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
	shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID, Status: "open", OpeningCash: 100, ExpectedCash: 100, OpenedAt: time.Now().UTC()}
	if err := model.Create(first.Context(), &shift); err != nil {
		t.Fatal(err)
	}
	for _, client := range []*laraveltest.Client{first, second} {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	}

	start := make(chan struct{})
	responses := make([]*webtest.Response, 2)
	var requests sync.WaitGroup
	requests.Add(2)
	go func() {
		defer requests.Done()
		<-start
		responses[0] = first.PostJSON("/shifts/close", map[string]any{"actual_cash": 150})
	}()
	go func() {
		defer requests.Done()
		<-start
		responses[1] = second.From("/shifts").PostJSON("/shifts/movements", map[string]any{"kind": "in", "amount": 50, "reason": "Tambah uang kecil"})
	}()
	close(start)
	requests.Wait()

	responses[0].AssertRedirect("/shifts")
	if responses[1].Status == 200 {
		if len(responses[1].Redirects) == 0 {
			t.Fatalf("cash movement returned HTTP 200 without a redirect: %s", responses[1].Body)
		}
	} else if responses[1].Status != 422 || !strings.Contains(strings.ToLower(responses[1].Body), "buka shift sebelum mencatat") {
		route := ""
		request := ""
		if responses[1].Request != nil {
			matched := responses[1].Request.Route()
			route = matched.URI + " " + matched.Name + " " + matched.Handler
			request = responses[1].Request.Method + " " + responses[1].Request.URL.Path
		}
		t.Fatalf("cash movement returned HTTP %d after concurrent close: body=%s cause=%v request=%q route=%q reported=%v", responses[1].Status, responses[1].Body, responses[1].Cause, request, route, responses[1].Reported)
	}

	closed, err := model.Find[models.CashierShift](first.Context(), shift.ID)
	if err != nil || closed.Status != "closed" || closed.ActualCash == nil || *closed.ActualCash != 150 || closed.CashDiscrepancy == nil {
		t.Fatalf("shift after concurrent close is %+v (error: %v), want closed with actual cash 150", closed, err)
	}
	movementCount, err := db.Table("cash_movements").WhereEq("shift_id", shift.ID).Count(first.Context())
	if err != nil {
		t.Fatal(err)
	}
	switch movementCount {
	case 0:
		if closed.ExpectedCash != 100 || *closed.CashDiscrepancy != 50 {
			t.Fatalf("closed shift without accepted movement has expected=%d discrepancy=%d, want 100 and 50", closed.ExpectedCash, *closed.CashDiscrepancy)
		}
	case 1:
		movement, err := db.Table("cash_movements").WhereEq("shift_id", shift.ID).First[models.CashMovement](first.Context())
		if err != nil || movement.Kind != "in" || movement.Amount != 50 || closed.ExpectedCash != 150 || *closed.CashDiscrepancy != 0 {
			t.Fatalf("closed shift with one movement has movement=%+v expected=%d discrepancy=%d (error: %v), want 50 incoming, 150, and 0", movement, closed.ExpectedCash, *closed.CashDiscrepancy, err)
		}
	default:
		t.Fatalf("closed shift has %d cash movements, want at most one", movementCount)
	}
}

func addConcurrentCashier(t *testing.T, client *laraveltest.Client, originalEmail string, roleID int64, outlet models.Outlet, suffix string) (models.User, models.CashierShift) {
	t.Helper()
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Kasir " + suffix, Email: "cashier-" + suffix + "-" + originalEmail, Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: roleID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir " + suffix, IsActive: true}
	if err := model.Create(client.Context(), &register); err != nil {
		t.Fatal(err)
	}
	shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID, Status: "open", OpenedAt: time.Now().UTC()}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}
	return user, shift
}

func concurrentClient(t *testing.T, databaseURL string) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "discard",
		"CACHE_STORE":          "memory",
		"DATABASE_URL":         databaseURL,
		"FEATURE_STORE":        "memory",
		"INERTIA_SSR":          "false",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"QUEUE_CONNECTION":     "sync",
		"SESSION_DRIVER":       "memory",
		"SMS_SENDER":           "log",
		"WORKFLOW_STORE":       "memory",
	}))
}

func concurrentTestDatabase(t *testing.T) string {
	t.Helper()
	probe := tests.New(t)
	baseURL, err := url.Parse(config.From(probe.Context()).Database.URL)
	if err != nil {
		t.Fatal(err)
	}
	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		t.Fatal(err)
	}
	name := "pos_race_" + hex.EncodeToString(suffix)
	databaseURL := *baseURL
	databaseURL.Path = path.Join("/", name)
	databaseURL.RawPath = ""
	if err := db.CreateDatabase(probe.Context(), db.Config{URL: databaseURL.String()}, postgres.Driver); err != nil {
		t.Fatal("creating isolated PostgreSQL concurrency database")
	}
	t.Cleanup(func() {
		adminURL := *baseURL
		adminURL.Path = "/postgres"
		adminURL.RawPath = ""
		admin, err := db.Open(db.Config{URL: adminURL.String()}, postgres.Driver)
		if err != nil {
			t.Errorf("opening PostgreSQL admin connection for concurrency database cleanup: %v", err)
			return
		}
		defer admin.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if _, err := admin.Pool().ExecContext(ctx, "DROP DATABASE \""+name+"\""); err != nil {
			t.Errorf("dropping isolated PostgreSQL concurrency database: %v", err)
		}
	})
	return databaseURL.String()
}
