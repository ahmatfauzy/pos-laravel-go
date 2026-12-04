package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStockOpnamesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "stock_opnames", func(table *schema.Blueprint) {
		table.ID()
		table.String("number").Unique()
		table.ForeignID("business_id").Constrained().RestrictOnDelete()
		table.ForeignID("outlet_id").Constrained().RestrictOnDelete()
		table.ForeignID("counted_by").References("users").RestrictOnDelete()
		table.String("status").Default("completed")
		table.Text("reason")
		table.Timestamp("counted_at").UseCurrent()
		table.Timestamps()
		table.Check("stock_opnames_status_check", "status = 'completed'")
		table.Index("business_id", "outlet_id", "counted_at")
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "stock_opname_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("stock_opname_id").References("stock_opnames").CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.Decimal("expected_quantity", 14, 3)
		table.Decimal("counted_quantity", 14, 3)
		table.Decimal("difference", 14, 3)
		table.Decimal("unit_cost", 18, 4).Default(0)
		table.Timestamps()
		table.Unique("stock_opname_id", "product_id")
		table.Check("stock_opname_items_values_check", "expected_quantity >= 0 AND counted_quantity >= 0 AND unit_cost >= 0")
	})
}
