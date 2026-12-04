package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/tests"
)

func TestPurchaseOrderOnlyAddsStockWhenGoodsAreReceived(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "owner@example.com", Password: password, IsActive: true}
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
	roleAssignment := models.UserRole{UserID: user.ID, RoleID: role.ID}
	if err := model.Create(client.Context(), &roleAssignment); err != nil {
		t.Fatal(err)
	}
	membership := models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}
	supplier := models.Supplier{BusinessID: business.ID, Name: "Pemasok", IsActive: true}
	if err := model.Create(client.Context(), &supplier); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Teh", SKU: "TEH-1", CostPrice: 800, SellingPrice: 1500, StockTracked: true, TracksExpiry: true, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	created := client.PostJSON("/purchases", map[string]any{
		"supplier_id": supplier.ID,
		"items":       []map[string]any{{"product_id": product.ID, "quantity": "5", "unit_cost": 900}},
	})
	order, err := model.Query[models.PurchaseOrder]().WhereEq("supplier_id", supplier.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	orderPath := fmt.Sprintf("/purchases/%d", order.ID)
	created.AssertRedirect(orderPath)
	items, err := db.Table("purchase_order_items").WhereEq("purchase_order_id", order.ID).Get[models.PurchaseOrderItem](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("created %d purchase items, want 1", len(items))
	}
	stockRows, err := db.Table("inventories").WhereEq("product_id", product.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stockRows != 0 {
		t.Fatalf("created %d inventory rows before goods receipt", stockRows)
	}
	client.PostJSON(orderPath+"/receive", map[string]any{
		"items": []map[string]any{{"purchase_order_item_id": items[0].ID, "quantity_received": "6", "batch_number": "LOT-TOO-LARGE", "expires_on": "2099-04-01"}},
	}).AssertStatus(422)
	receiptRows, err := db.Table("goods_receipts").WhereEq("purchase_order_id", order.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	stockRows, err = db.Table("inventories").WhereEq("product_id", product.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if receiptRows != 0 || stockRows != 0 {
		t.Fatalf("rejected over-receipt left %d receipt rows and %d inventory rows", receiptRows, stockRows)
	}
	client.PostJSON(orderPath+"/receive", map[string]any{
		"items": []map[string]any{{"purchase_order_item_id": items[0].ID, "quantity_received": "3", "batch_number": "LOT-A", "expires_on": "2099-04-01"}},
	}).AssertRedirect(orderPath)
	stock, err := db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).First[models.Inventory](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !stock.Quantity.Equal(numeric.FromInt(3)) {
		t.Fatalf("stock after partial receipt is %s, want 3", stock.Quantity.String())
	}
	if !stock.AverageUnitCost.Equal(numeric.FromInt(900)) {
		t.Fatalf("average cost is %s, want 900", stock.AverageUnitCost.String())
	}
	client.PostJSON(orderPath+"/receive", map[string]any{
		"items": []map[string]any{{"purchase_order_item_id": items[0].ID, "quantity_received": "2", "batch_number": "LOT-B", "expires_on": "2099-03-01"}},
	}).AssertRedirect(orderPath)
	client.PostJSON(orderPath+"/payments", map[string]any{"amount": 1200, "reference": "BANK-1"}).AssertRedirect(orderPath)
	order, err = model.Find[models.PurchaseOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.ReceivingStatus != "received" || order.PaymentStatus != "partial" || order.PaidTotal != 1200 {
		t.Fatalf("unexpected order state: receiving=%s payment=%s paid=%d", order.ReceivingStatus, order.PaymentStatus, order.PaidTotal)
	}
	client.PostJSON(orderPath+"/payments", map[string]any{"amount": 3301}).AssertStatus(422)
	order, err = model.Find[models.PurchaseOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	paymentRows, err := db.Table("purchase_payments").WhereEq("purchase_order_id", order.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if order.PaidTotal != 1200 || paymentRows != 1 {
		t.Fatalf("rejected overpayment changed paid total to %d and left %d payment rows", order.PaidTotal, paymentRows)
	}
	client.Get("/reports/purchases").AssertInertia("Reports/Purchases").
		AssertProp("summary.orders", 1).
		AssertProp("summary.ordered_value", 4500).
		AssertProp("summary.received_value", 4500).
		AssertProp("summary.outstanding_orders", 1).
		AssertProp("summary.supplier_payable", 3300).
		AssertProp("suppliers.0.name", "Pemasok").
		AssertProp("outstandingOrders.0.number", order.Number)
	secondOrderResponse := client.PostJSON("/purchases", map[string]any{
		"supplier_id": supplier.ID,
		"items":       []map[string]any{{"product_id": product.ID, "quantity": "5", "unit_cost": 1200}},
	})
	secondOrder, err := model.Query[models.PurchaseOrder]().WhereEq("supplier_id", supplier.ID).Where("id", ">", order.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	secondOrderResponse.AssertRedirect(fmt.Sprintf("/purchases/%d", secondOrder.ID))
	secondItems, err := db.Table("purchase_order_items").WhereEq("purchase_order_id", secondOrder.ID).Get[models.PurchaseOrderItem](client.Context())
	if err != nil || len(secondItems) != 1 {
		t.Fatalf("loaded %d items for second purchase order (error: %v), want 1", len(secondItems), err)
	}
	client.PostJSON(fmt.Sprintf("/purchases/%d/receive", secondOrder.ID), map[string]any{
		"items": []map[string]any{{"purchase_order_item_id": secondItems[0].ID, "quantity_received": "5", "batch_number": "LOT-C", "expires_on": "2099-05-01"}},
	}).AssertRedirect(fmt.Sprintf("/purchases/%d", secondOrder.ID))
	stock, err = db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).First[models.Inventory](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !stock.Quantity.Equal(numeric.FromInt(10)) || !stock.AverageUnitCost.Equal(numeric.FromInt(1050)) {
		t.Fatalf("weighted inventory is quantity=%s cost=%s, want quantity 10 at cost 1050", stock.Quantity.String(), stock.AverageUnitCost.String())
	}
	client.PostJSON(orderPath+"/payments", map[string]any{"amount": 3300}).AssertRedirect(orderPath)
	order, err = model.Find[models.PurchaseOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.PaymentStatus != "paid" || order.PaidTotal != order.Total {
		t.Fatalf("supplier balance did not settle: paid=%d total=%d status=%s", order.PaidTotal, order.Total, order.PaymentStatus)
	}
	client.PostJSON(orderPath+"/returns", map[string]any{
		"items":  []map[string]any{{"purchase_order_item_id": items[0].ID, "quantity": "6"}},
		"reason": "Barang rusak",
	}).AssertStatus(422)
	order, err = model.Find[models.PurchaseOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.ReturnedTotal != 0 {
		t.Fatalf("invalid return changed returned total to %d", order.ReturnedTotal)
	}
	client.PostJSON(orderPath+"/returns", map[string]any{
		"items":  []map[string]any{{"purchase_order_item_id": items[0].ID, "quantity": "1"}},
		"reason": "Kemasan rusak",
	}).AssertRedirect(orderPath)
	order, err = model.Find[models.PurchaseOrder](client.Context(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.ReturnedTotal != 900 || order.PaidTotal != 4500 || order.PaymentStatus != "paid" {
		t.Fatalf("unexpected returned purchase state: returned=%d paid=%d status=%s", order.ReturnedTotal, order.PaidTotal, order.PaymentStatus)
	}
	batches, err := db.Table("inventory_batches").WhereEq("purchase_order_item_id", items[0].ID).WhereEq("outlet_id", outlet.ID).OrderBy("expires_on").Get[models.InventoryBatch](client.Context())
	if err != nil || len(batches) != 2 || !batches[0].Quantity.Equal(numeric.FromInt(1)) || batches[1].BatchNumber == nil || *batches[1].BatchNumber != "LOT-A" {
		t.Fatalf("batches after supplier return are %+v (error: %v), want 1 remaining from the earlier-expiring LOT-B and LOT-A intact", batches, err)
	}
	stock, err = db.Table("inventories").WhereEq("product_id", product.ID).WhereEq("outlet_id", outlet.ID).First[models.Inventory](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !stock.Quantity.Equal(numeric.FromInt(9)) {
		t.Fatalf("stock after return is %s, want 9", stock.Quantity.String())
	}
	returnRows, err := db.Table("purchase_returns").WhereEq("purchase_order_id", order.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if returnRows != 1 {
		t.Fatalf("created %d purchase returns, want 1", returnRows)
	}
	returnMovements, err := db.Table("inventory_movements").WhereEq("reference_type", "purchase_return").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if returnMovements != 1 {
		t.Fatalf("created %d inventory return movements, want 1", returnMovements)
	}

	rollbackProduct := models.Product{BusinessID: business.ID, Name: "Biskuit", SKU: "BISKUIT-ROLLBACK", CostPrice: 500, SellingPrice: 900, StockTracked: true, IsActive: true}
	if err := model.Create(client.Context(), &rollbackProduct); err != nil {
		t.Fatal(err)
	}
	rollbackOrderResponse := client.PostJSON("/purchases", map[string]any{
		"supplier_id": supplier.ID,
		"items": []map[string]any{
			{"product_id": product.ID, "quantity": "2", "unit_cost": 900},
			{"product_id": rollbackProduct.ID, "quantity": "2", "unit_cost": 500},
		},
	})
	rollbackOrder, err := db.Table("purchase_orders").WhereEq("supplier_id", supplier.ID).OrderByDesc("id").First[models.PurchaseOrder](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	rollbackOrderPath := fmt.Sprintf("/purchases/%d", rollbackOrder.ID)
	rollbackOrderResponse.AssertRedirect(rollbackOrderPath)
	rollbackItems, err := db.Table("purchase_order_items").WhereEq("purchase_order_id", rollbackOrder.ID).OrderBy("id").Get[models.PurchaseOrderItem](client.Context())
	if err != nil || len(rollbackItems) != 2 {
		t.Fatalf("loaded %d rollback order items (error: %v), want 2", len(rollbackItems), err)
	}
	receiptMovementCount, err := db.Table("inventory_movements").WhereEq("reference_type", "goods_receipt").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON(rollbackOrderPath+"/receive", map[string]any{
		"items": []map[string]any{
			{"purchase_order_item_id": rollbackItems[0].ID, "quantity_received": "2", "batch_number": "LOT-ROLLBACK", "expires_on": "2099-06-01"},
			{"purchase_order_item_id": rollbackItems[1].ID, "quantity_received": "3"},
		},
	}).AssertStatus(422)
	for _, item := range rollbackItems {
		updatedItem, err := model.Find[models.PurchaseOrderItem](client.Context(), item.ID)
		if err != nil || !updatedItem.QuantityReceived.IsZero() {
			t.Fatalf("purchase item %d received %s after failed multi-item receipt (error: %v), want 0", item.ID, updatedItem.QuantityReceived.String(), err)
		}
	}
	if count, err := db.Table("goods_receipts").WhereEq("purchase_order_id", rollbackOrder.ID).Count(client.Context()); err != nil || count != 0 {
		t.Fatalf("failed multi-item receipt left %d goods receipts (error: %v), want 0", count, err)
	}
	if count, err := db.Table("inventory_movements").WhereEq("reference_type", "goods_receipt").Count(client.Context()); err != nil || count != receiptMovementCount {
		t.Fatalf("failed multi-item receipt changed goods-receipt movements to %d from %d (error: %v), want no change", count, receiptMovementCount, err)
	}
	if exists, err := db.Table("inventories").WhereEq("product_id", rollbackProduct.ID).WhereEq("outlet_id", outlet.ID).Exists(client.Context()); err != nil || exists {
		t.Fatalf("failed multi-item receipt left destination inventory (exists=%t, error: %v), want none", exists, err)
	}
}
