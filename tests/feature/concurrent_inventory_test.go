package feature_test

import (
	"net/url"
	"strings"
	"sync"
	"testing"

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
	product := models.Product{BusinessID: business.ID, Name: "Kopi", SKU: "KOPI-XFER", CostPrice: 900, StockTracked: true, IsActive: true}
	if err := model.Create(first.Context(), &product); err != nil {
		t.Fatal(err)
	}
	sourceStock := models.Inventory{ProductID: product.ID, OutletID: source.ID, Quantity: numeric.FromInt(1), AverageUnitCost: numeric.FromInt(900)}
	if err := model.Create(first.Context(), &sourceStock); err != nil {
		t.Fatal(err)
	}
	for _, client := range []*laraveltest.Client{first, second} {
		client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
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
