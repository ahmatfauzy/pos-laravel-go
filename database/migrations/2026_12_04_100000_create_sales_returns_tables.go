package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSalesReturnsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "sale_returns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_id").Constrained().RestrictOnDelete()
		table.ForeignID("processed_by").References("users").RestrictOnDelete()
		table.String("number").Length(64).Unique()
		table.String("reason")
		table.BigInteger("amount")
		table.Timestamp("returned_at").UseCurrent()
		table.Timestamps()
		table.Index("sale_id", "returned_at")
		table.Check("sale_returns_amount_check", "amount > 0")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "sale_return_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_return_id").Constrained().CascadeOnDelete()
		table.ForeignID("sale_item_id").Constrained().RestrictOnDelete()
		table.Decimal("quantity", 14, 3)
		table.BigInteger("line_subtotal")
		table.Boolean("restock")
		table.Timestamps()
		table.Unique("sale_return_id", "sale_item_id")
		table.Check("sale_return_items_values_check", "quantity > 0 AND line_subtotal >= 0")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "refunds", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_return_id").Constrained().RestrictOnDelete()
		table.ForeignID("payment_method_id").Constrained().RestrictOnDelete()
		table.ForeignID("recorded_by").References("users").RestrictOnDelete()
		table.BigInteger("amount")
		table.String("reference").Nullable()
		table.String("recorded_as").Default("manual")
		table.Timestamp("refunded_at").UseCurrent()
		table.Timestamps()
		table.Check("refunds_amount_check", "amount > 0")
		table.Check("refunds_recorded_as_check", "recorded_as IN ('cash', 'manual')")
	})
}
