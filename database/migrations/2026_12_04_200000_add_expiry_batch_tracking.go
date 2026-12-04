package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addExpiryBatchTracking(ctx context.Context) error {
	if err := schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.Boolean("tracks_expiry").Default(false)
		table.Check("products_expiry_stock_check", "tracks_expiry = false OR stock_tracked = true")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "inventory_batches", func(table *schema.Blueprint) {
		table.ForeignID("purchase_order_item_id").Nullable().References("purchase_order_items").RestrictOnDelete()
		table.ForeignID("goods_receipt_item_id").Nullable().References("goods_receipt_items").RestrictOnDelete()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "sale_item_batches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_item_id").Constrained().CascadeOnDelete()
		table.ForeignID("inventory_batch_id").Constrained().RestrictOnDelete()
		table.Decimal("quantity", 14, 3)
		table.Timestamps()
		table.Index("sale_item_id", "inventory_batch_id")
		table.Check("sale_item_batches_quantity_check", "quantity > 0")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "sale_return_item_batches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_return_item_id").Constrained().CascadeOnDelete()
		table.ForeignID("sale_item_batch_id").Constrained().RestrictOnDelete()
		table.Decimal("quantity", 14, 3)
		table.Timestamps()
		table.Index("sale_return_item_id", "sale_item_batch_id")
		table.Check("sale_return_item_batches_quantity_check", "quantity > 0")
	})
}
