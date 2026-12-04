package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPosHoldsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "pos_holds", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.ForeignID("outlet_id").Constrained().CascadeOnDelete()
		table.ForeignID("cashier_id").References("users").CascadeOnDelete()
		table.ForeignID("customer_id").Nullable().References("customers").NullOnDelete()
		table.BigInteger("discount_amount").Default(0)
		table.Text("note").Nullable()
		table.Timestamps()
		table.Index("cashier_id", "outlet_id", "updated_at")
		table.Check("pos_holds_discount_check", "discount_amount >= 0")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "pos_hold_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("hold_id").References("pos_holds").CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.Decimal("quantity", 14, 3)
		table.Timestamps()
		table.Unique("hold_id", "product_id")
		table.Check("pos_hold_items_quantity_check", "quantity > 0")
	})
}
