package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryTables(ctx context.Context) error {
	if err := schema.Create(ctx, "inventories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("outlet_id").Constrained().RestrictOnDelete()
		table.Decimal("quantity", 14, 3).Default(0)
		table.Decimal("average_unit_cost", 18, 4).Default(0)
		table.Timestamps()
		table.Unique("product_id", "outlet_id")
		table.Check("inventories_quantity_check", "quantity >= 0")
		table.Check("inventories_average_cost_check", "average_unit_cost >= 0")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "inventory_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("outlet_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("kind").Length(32)
		table.Decimal("quantity_before", 14, 3)
		table.Decimal("quantity_change", 14, 3)
		table.Decimal("quantity_after", 14, 3)
		table.Decimal("unit_cost", 18, 4).Default(0)
		table.String("reference_type").Nullable()
		table.BigInteger("reference_id").Nullable()
		table.Text("reason").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("product_id", "outlet_id", "created_at")
		table.Index("reference_type", "reference_id")
		table.Check("inventory_movements_quantity_check", "quantity_before >= 0 AND quantity_after >= 0")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "inventory_batches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("outlet_id").Constrained().RestrictOnDelete()
		table.String("batch_number").Nullable()
		table.Date("expires_on").Nullable()
		table.Decimal("quantity", 14, 3).Default(0)
		table.Decimal("unit_cost", 18, 4).Default(0)
		table.Timestamps()
		table.Index("product_id", "outlet_id", "expires_on")
		table.Check("inventory_batches_quantity_check", "quantity >= 0")
		table.Check("inventory_batches_cost_check", "unit_cost >= 0")
	})
}
