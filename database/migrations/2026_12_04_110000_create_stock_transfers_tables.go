package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStockTransfersTables(ctx context.Context) error {
	if err := schema.Create(ctx, "stock_transfers", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.ForeignID("business_id").Constrained().RestrictOnDelete()
		table.ForeignID("source_outlet_id").References("outlets").RestrictOnDelete()
		table.ForeignID("destination_outlet_id").References("outlets").RestrictOnDelete()
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.String("status").Default("completed")
		table.Text("reason")
		table.Timestamp("transferred_at").UseCurrent()
		table.Timestamps()
		table.Check("stock_transfers_distinct_outlets", "source_outlet_id <> destination_outlet_id")
		table.Check("stock_transfers_status_check", "status = 'completed'")
		table.Index("business_id", "transferred_at")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "stock_transfer_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("stock_transfer_id").References("stock_transfers").CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.Decimal("quantity", 14, 3)
		table.Decimal("unit_cost", 18, 4)
		table.Timestamps()
		table.Unique("stock_transfer_id", "product_id")
		table.Check("stock_transfer_items_values_check", "quantity > 0 AND unit_cost >= 0")
	})
}
