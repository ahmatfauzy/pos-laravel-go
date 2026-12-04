package feature_test

import (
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

func TestStockTransferMovesInventoryAndWritesBothLedgerEntries(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "transfer-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Transfer"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	source := models.Outlet{BusinessID: business.ID, Code: "SRC", Name: "Gudang", IsActive: true}
	destination := models.Outlet{BusinessID: business.ID, Code: "DST", Name: "Toko", IsActive: true}
	if err := model.Create(client.Context(), &source); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &destination); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	for _, outlet := range []models.Outlet{source, destination} {
		if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
			t.Fatal(err)
		}
	}
	product := models.Product{BusinessID: business.ID, Name: "Beras", SKU: "BR-01", CostPrice: 900, SellingPrice: 1200, StockTracked: true, TracksExpiry: true, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	sourceStock := models.Inventory{ProductID: product.ID, OutletID: source.ID, Quantity: numeric.FromInt(5), AverageUnitCost: numeric.FromInt(900)}
	if err := model.Create(client.Context(), &sourceStock); err != nil {
		t.Fatal(err)
	}
	sourceBatch := models.InventoryBatch{ProductID: product.ID, OutletID: source.ID, BatchNumber: stringPointer("TRANSFER-LOT"),
		ExpiresOn: expiryDate("2099-07-01"), Quantity: numeric.FromInt(5), UnitCost: numeric.FromInt(900)}
	if err := model.Create(client.Context(), &sourceBatch); err != nil {
		t.Fatal(err)
	}
	secondProduct := models.Product{BusinessID: business.ID, Name: "Gula", SKU: "GULA-01", CostPrice: 1200, SellingPrice: 1500, StockTracked: true, IsActive: true}
	if err := model.Create(client.Context(), &secondProduct); err != nil {
		t.Fatal(err)
	}
	secondStock := models.Inventory{ProductID: secondProduct.ID, OutletID: source.ID, Quantity: numeric.FromInt(5), AverageUnitCost: numeric.FromInt(1200)}
	if err := model.Create(client.Context(), &secondStock); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/inventory/transfers", map[string]any{
		"destination_outlet_id": destination.ID,
		"reason":                "Rollback seluruh item jika satu produk kekurangan stok",
		"items": []map[string]any{
			{"product_id": product.ID, "quantity": "2"},
			{"product_id": secondProduct.ID, "quantity": "6"},
		},
	}).AssertStatus(422)
	transferCount, err := db.Table("stock_transfers").Count(client.Context())
	if err != nil || transferCount != 0 {
		t.Fatalf("recorded %d transfer rows after insufficient-stock request (error: %v), want 0", transferCount, err)
	}
	for _, productID := range []int64{product.ID, secondProduct.ID} {
		if exists, err := db.Table("inventories").WhereEq("product_id", productID).WhereEq("outlet_id", destination.ID).Exists(client.Context()); err != nil || exists {
			t.Fatalf("created destination inventory for product %d after rejected transfer (exists=%t, error=%v)", productID, exists, err)
		}
	}
	for _, stock := range []models.Inventory{sourceStock, secondStock} {
		updated, err := db.Table("inventories").WhereEq("product_id", stock.ProductID).WhereEq("outlet_id", source.ID).First[models.Inventory](client.Context())
		if err != nil || !updated.Quantity.Equal(numeric.FromInt(5)) {
			t.Fatalf("source stock for product %d is %s after rollback (error: %v), want 5", stock.ProductID, updated.Quantity.String(), err)
		}
	}
	updatedBatch, err := model.Find[models.InventoryBatch](client.Context(), sourceBatch.ID)
	if err != nil || !updatedBatch.Quantity.Equal(numeric.FromInt(5)) {
		t.Fatalf("source batch is %s after rollback (error: %v), want 5", updatedBatch.Quantity.String(), err)
	}
	if movementCount, err := db.Table("inventory_movements").Count(client.Context()); err != nil || movementCount != 0 {
		t.Fatalf("recorded %d inventory movements after failed multi-item transfer (error: %v), want 0", movementCount, err)
	}
	client.PostJSON("/inventory/transfers", map[string]any{
		"destination_outlet_id": destination.ID,
		"reason":                "Pindah stok ke outlet",
		"items":                 []map[string]any{{"product_id": product.ID, "quantity": "2"}},
	}).AssertRedirect("/inventory")

	updatedSource, err := model.Find[models.Inventory](client.Context(), sourceStock.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updatedSource.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("source stock is %s, want 3", updatedSource.Quantity.String())
	}
	updatedDestination, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", destination.ID).First[models.Inventory](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !updatedDestination.Quantity.Equal(numeric.FromInt(2)) || !updatedDestination.AverageUnitCost.Equal(numeric.FromInt(900)) {
		t.Fatalf("destination stock is %s at average cost %s, want 2 at 900", updatedDestination.Quantity.String(), updatedDestination.AverageUnitCost.String())
	}
	transfer, err := model.Query[models.StockTransfer]().WhereEq("source_outlet_id", source.ID).WhereEq("destination_outlet_id", destination.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if transfer.Status != "completed" {
		t.Fatalf("transfer status is %q, want completed", transfer.Status)
	}
	movements, err := db.Table("inventory_movements").WhereEq("reference_type", "stock_transfer").WhereEq("reference_id", transfer.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if movements != 2 {
		t.Fatalf("recorded %d transfer movements, want one for each outlet", movements)
	}
	updatedSourceBatch, err := model.Find[models.InventoryBatch](client.Context(), sourceBatch.ID)
	if err != nil || !updatedSourceBatch.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("source lot quantity is %s (error: %v), want 3", updatedSourceBatch.Quantity.String(), err)
	}
	destinationBatch, err := db.Table("inventory_batches").WhereEq("product_id", product.ID).WhereEq("outlet_id", destination.ID).First[models.InventoryBatch](client.Context())
	if err != nil || !destinationBatch.Quantity.Equal(numeric.FromInt(2)) || destinationBatch.BatchNumber == nil || *destinationBatch.BatchNumber != "TRANSFER-LOT" || destinationBatch.ExpiresOn == nil || destinationBatch.ExpiresOn.Format("2006-01-02") != "2099-07-01" {
		t.Fatalf("destination batch is %+v (error: %v), want 2 units with original lot and expiry", destinationBatch, err)
	}
}

func TestStockOpnameReconcilesBalanceAndWritesLedger(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "opname-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Opname"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "OPN", Name: "Toko", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Beras", SKU: "OPN-01", CostPrice: 900, SellingPrice: 1200, StockTracked: true, TracksExpiry: true, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	stock := models.Inventory{ProductID: product.ID, OutletID: outlet.ID, Quantity: numeric.FromInt(5), AverageUnitCost: numeric.FromInt(900)}
	if err := model.Create(client.Context(), &stock); err != nil {
		t.Fatal(err)
	}
	batch := models.InventoryBatch{ProductID: product.ID, OutletID: outlet.ID, BatchNumber: stringPointer("OPNAME-LOT"),
		ExpiresOn: expiryDate("2099-08-01"), Quantity: numeric.FromInt(5), UnitCost: numeric.FromInt(900)}
	if err := model.Create(client.Context(), &batch); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/inventory/opnames", map[string]any{
		"reason": "Hasil hitung fisik",
		"items":  []map[string]any{{"product_id": product.ID, "quantity": "3"}},
	}).AssertRedirect("/inventory")

	updated, err := model.Find[models.Inventory](client.Context(), stock.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("stock is %s, want 3", updated.Quantity.String())
	}
	item, err := model.Query[models.StockOpnameItem]().WhereEq("product_id", product.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !item.ExpectedQuantity.Equal(numeric.FromInt(5)) || !item.CountedQuantity.Equal(numeric.FromInt(3)) || !item.Difference.Equal(numeric.FromInt(-2)) {
		t.Fatalf("opname quantities expected=%s counted=%s difference=%s, want 5, 3, -2", item.ExpectedQuantity.String(), item.CountedQuantity.String(), item.Difference.String())
	}
	movement, err := db.Table("inventory_movements").WhereEq("reference_type", "stock_opname").WhereEq("reference_id", item.StockOpnameID).First[models.InventoryMovement](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if movement.Kind != "opname_out" || !movement.QuantityAfter.Equal(numeric.FromInt(3)) {
		t.Fatalf("opname movement kind=%q balance=%s, want opname_out and 3", movement.Kind, movement.QuantityAfter.String())
	}
	updatedBatch, err := model.Find[models.InventoryBatch](client.Context(), batch.ID)
	if err != nil || !updatedBatch.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("lot quantity after opname is %s (error: %v), want 3", updatedBatch.Quantity.String(), err)
	}
}

func TestInventoryValuationReportUsesCurrentOutletWeightedCost(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "valuation-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Valuasi"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "VAL", Name: "Toko", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	for _, product := range []models.Product{
		{BusinessID: business.ID, Name: "Beras", SKU: "VAL-01", StockTracked: true, IsActive: true},
		{BusinessID: business.ID, Name: "Gula", SKU: "VAL-02", StockTracked: true, IsActive: true},
	} {
		if err := model.Create(client.Context(), &product); err != nil {
			t.Fatal(err)
		}
		quantity, unitCost := numeric.FromInt(2), numeric.FromInt(800)
		if product.SKU == "VAL-02" {
			quantity, unitCost = numeric.FromInt(3), numeric.FromInt(500)
		}
		stock := models.Inventory{ProductID: product.ID, OutletID: outlet.ID, Quantity: quantity, AverageUnitCost: unitCost}
		if err := model.Create(client.Context(), &stock); err != nil {
			t.Fatal(err)
		}
	}
	otherOutlet := models.Outlet{BusinessID: business.ID, Code: "VAL-OTHER", Name: "Outlet lain", IsActive: true}
	if err := model.Create(client.Context(), &otherOutlet); err != nil {
		t.Fatal(err)
	}
	otherProduct := models.Product{BusinessID: business.ID, Name: "Minyak", SKU: "VAL-03", StockTracked: true, IsActive: true}
	if err := model.Create(client.Context(), &otherProduct); err != nil {
		t.Fatal(err)
	}
	otherStock := models.Inventory{ProductID: otherProduct.ID, OutletID: otherOutlet.ID, Quantity: numeric.FromInt(100), AverageUnitCost: numeric.FromInt(1000)}
	if err := model.Create(client.Context(), &otherStock); err != nil {
		t.Fatal(err)
	}
	product, err := model.Query[models.Product]().WhereEq("sku", "VAL-01").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	movement := models.InventoryMovement{ProductID: product.ID, OutletID: outlet.ID, Kind: "purchase_receipt",
		QuantityBefore: numeric.FromInt(2), QuantityChange: numeric.FromInt(1), QuantityAfter: numeric.FromInt(3),
		UnitCost: numeric.FromInt(800), CreatedAt: now}
	if err := model.Create(client.Context(), &movement); err != nil {
		t.Fatal(err)
	}
	expiresOn := now.AddDate(0, 0, 30)
	batch := models.InventoryBatch{ProductID: product.ID, OutletID: outlet.ID, BatchNumber: stringPointer("LOT-REPORT"),
		ExpiresOn: &expiresOn, Quantity: numeric.FromInt(4), UnitCost: numeric.FromInt(800)}
	if err := model.Create(client.Context(), &batch); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/outlet", map[string]any{"outlet_id": outlet.ID})
	client.Get("/reports/inventory").AssertInertia("Reports/Inventory").
		AssertProp("summary.products", 2).
		AssertProp("summary.units", "5.000").
		AssertProp("summary.value", 3100).
		AssertProp("movementRows.0.kind", "purchase_receipt").
		AssertProp("expiryRows.0.batch_number", "LOT-REPORT")
}
