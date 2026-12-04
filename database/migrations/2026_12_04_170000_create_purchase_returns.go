package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPurchaseReturns(ctx context.Context) error {
	if err := schema.Alter(ctx, "purchase_orders", func(table *schema.Blueprint) {
		table.BigInteger("returned_total").Default(0)
		table.Check("purchase_orders_returned_total_check", "returned_total >= 0")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "purchase_order_items", func(table *schema.Blueprint) {
		table.Decimal("quantity_returned", 14, 3).Default(0)
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "purchase_returns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("purchase_order_id").References("purchase_orders").RestrictOnDelete()
		table.ForeignID("processed_by").References("users").RestrictOnDelete()
		table.String("number").Length(64).Unique()
		table.String("reason")
		table.BigInteger("amount")
		table.Timestamp("returned_at").UseCurrent()
		table.Timestamps()
		table.Index("purchase_order_id", "returned_at")
		table.Check("purchase_returns_amount_check", "amount >= 0")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "purchase_return_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("purchase_return_id").References("purchase_returns").CascadeOnDelete()
		table.ForeignID("purchase_order_item_id").References("purchase_order_items").RestrictOnDelete()
		table.Decimal("quantity", 14, 3)
		table.BigInteger("amount")
		table.Timestamps()
		table.Unique("purchase_return_id", "purchase_order_item_id")
		table.Check("purchase_return_items_values_check", "quantity > 0 AND amount >= 0")
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "purchase_order_items", func(table *schema.Blueprint) {
		table.Check("purchase_order_items_returned_quantity_check", "quantity_returned >= 0 AND quantity_returned <= quantity_received")
	})
}
