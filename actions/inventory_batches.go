package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

type BatchAllocation struct {
	Batch    models.InventoryBatch
	Quantity numeric.Decimal
}

type BatchStockError struct{}

func (BatchStockError) Error() string {
	return "Stok dengan tanggal kedaluwarsa yang masih layak jual tidak mencukupi. Periksa pencatatan batch dan tanggal kedaluwarsanya."
}

// LockActiveUser establishes checkout's user-first lock order before business rows are locked.
func LockActiveUser(ctx context.Context, userID int64) error {
	_, err := model.Query[models.User]().WhereEq("is_active", true).LockForUpdate().Find(ctx, userID)
	return err
}

func ConsumeExpiryBatches(ctx context.Context, productID, outletID int64, quantity numeric.Decimal) ([]BatchAllocation, error) {
	return consumeExpiryBatches(ctx, productID, outletID, quantity, false)
}

func ConsumeAnyExpiryBatches(ctx context.Context, productID, outletID int64, quantity numeric.Decimal) ([]BatchAllocation, error) {
	return consumeExpiryBatches(ctx, productID, outletID, quantity, true)
}

func ConsumePurchaseExpiryBatches(ctx context.Context, purchaseOrderItemID, productID, outletID int64, quantity numeric.Decimal) error {
	batches, err := db.Table("inventory_batches").WhereEq("purchase_order_item_id", purchaseOrderItemID).
		WhereEq("product_id", productID).WhereEq("outlet_id", outletID).WhereGt("quantity", numeric.FromInt(0)).
		OrderBy("expires_on").OrderBy("id").LockForUpdate().Get[models.InventoryBatch](ctx)
	if err != nil {
		return err
	}
	remaining := quantity
	for _, batch := range batches {
		take := batch.Quantity
		if take.Cmp(remaining) > 0 {
			take = remaining
		}
		batch.Quantity = batch.Quantity.Sub(take)
		if err := model.Save(ctx, &batch); err != nil {
			return err
		}
		remaining = remaining.Sub(take)
		if remaining.IsZero() {
			return nil
		}
	}
	return BatchStockError{}
}

func consumeExpiryBatches(ctx context.Context, productID, outletID int64, quantity numeric.Decimal, includeExpired bool) ([]BatchAllocation, error) {
	batches, err := db.Table("inventory_batches").WhereEq("product_id", productID).WhereEq("outlet_id", outletID).
		WhereGt("quantity", numeric.FromInt(0)).OrderBy("expires_on").OrderBy("id").LockForUpdate().Get[models.InventoryBatch](ctx)
	if err != nil {
		return nil, err
	}
	today := date.Now(ctx).Format("2006-01-02")
	remaining := quantity
	allocations := make([]BatchAllocation, 0, len(batches))
	for _, batch := range batches {
		if batch.Quantity.Sign() <= 0 || batch.ExpiresOn == nil || (!includeExpired && batch.ExpiresOn.Format("2006-01-02") < today) {
			continue
		}
		take := batch.Quantity
		if take.Cmp(remaining) > 0 {
			take = remaining
		}
		batch.Quantity = batch.Quantity.Sub(take)
		if err := model.Save(ctx, &batch); err != nil {
			return nil, err
		}
		allocations = append(allocations, BatchAllocation{Batch: batch, Quantity: take})
		remaining = remaining.Sub(take)
		if remaining.IsZero() {
			return allocations, nil
		}
	}
	return nil, BatchStockError{}
}

func RestoreExpiryBatches(ctx context.Context, returnItem models.SaleReturnItem) error {
	saleBatches, err := db.Table("sale_item_batches").WhereEq("sale_item_id", returnItem.SaleItemID).OrderBy("id").LockForUpdate().Get[models.SaleItemBatch](ctx)
	if err != nil {
		return err
	}
	if len(saleBatches) == 0 {
		return BatchStockError{}
	}
	priorReturns, err := db.Table("sale_return_items").WhereEq("sale_item_id", returnItem.SaleItemID).Where("id", "!=", returnItem.ID).Get[models.SaleReturnItem](ctx)
	if err != nil {
		return err
	}
	returnedByBatch := make(map[int64]numeric.Decimal, len(saleBatches))
	for _, prior := range priorReturns {
		rows, err := db.Table("sale_return_item_batches").WhereEq("sale_return_item_id", prior.ID).Get[models.SaleReturnItemBatch](ctx)
		if err != nil {
			return err
		}
		for _, row := range rows {
			returnedByBatch[row.SaleItemBatchID] = returnedByBatch[row.SaleItemBatchID].Add(row.Quantity)
		}
	}
	remaining := returnItem.Quantity
	for _, saleBatch := range saleBatches {
		available := saleBatch.Quantity.Sub(returnedByBatch[saleBatch.ID])
		if available.Sign() <= 0 {
			continue
		}
		take := available
		if take.Cmp(remaining) > 0 {
			take = remaining
		}
		batch, err := db.Table("inventory_batches").LockForUpdate().Find[models.InventoryBatch](ctx, saleBatch.InventoryBatchID)
		if err != nil {
			return err
		}
		batch.Quantity = batch.Quantity.Add(take)
		if err := model.Save(ctx, &batch); err != nil {
			return err
		}
		row := models.SaleReturnItemBatch{SaleReturnItemID: returnItem.ID, SaleItemBatchID: saleBatch.ID, Quantity: take}
		if err := model.Create(ctx, &row); err != nil {
			return err
		}
		remaining = remaining.Sub(take)
		if remaining.IsZero() {
			return nil
		}
	}
	return fmt.Errorf("%w: kuantitas retur melebihi alokasi batch penjualan", BatchStockError{})
}

func RestoreAllExpiryBatches(ctx context.Context, saleItemID int64) error {
	saleBatches, err := db.Table("sale_item_batches").WhereEq("sale_item_id", saleItemID).OrderBy("id").LockForUpdate().Get[models.SaleItemBatch](ctx)
	if err != nil {
		return err
	}
	for _, saleBatch := range saleBatches {
		batch, err := db.Table("inventory_batches").LockForUpdate().Find[models.InventoryBatch](ctx, saleBatch.InventoryBatchID)
		if err != nil {
			return err
		}
		batch.Quantity = batch.Quantity.Add(saleBatch.Quantity)
		if err := model.Save(ctx, &batch); err != nil {
			return err
		}
	}
	return nil
}

func AddExpiryBatch(ctx context.Context, productID, outletID int64, purchaseOrderItemID, goodsReceiptItemID *int64, batchNumber *string, expiresOn *time.Time, quantity, unitCost numeric.Decimal) error {
	if quantity.Sign() <= 0 || expiresOn == nil {
		return fmt.Errorf("batch kedaluwarsa memerlukan kuantitas positif dan tanggal kedaluwarsa")
	}
	batch := models.InventoryBatch{ProductID: productID, OutletID: outletID, PurchaseOrderItemID: purchaseOrderItemID, GoodsReceiptItemID: goodsReceiptItemID,
		BatchNumber: batchNumber, ExpiresOn: expiresOn, Quantity: quantity, UnitCost: unitCost}
	return model.Create(ctx, &batch)
}
