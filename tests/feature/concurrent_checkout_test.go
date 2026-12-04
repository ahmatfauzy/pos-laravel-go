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
