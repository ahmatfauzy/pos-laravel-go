package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPromotionRules(ctx context.Context) error {
	return schema.Alter(ctx, "promotions", func(table *schema.Blueprint) {
		table.String("kind").Length(16).Default("discount")
		table.ForeignID("category_id").Nullable().References("categories").NullOnDelete()
		table.Boolean("customer_only").Default(false)
		table.BigInteger("buy_quantity").Default(0)
		table.BigInteger("free_quantity").Default(0)
		table.Index("business_id", "kind", "is_active")
		table.Check("promotions_kind_check", "kind IN ('discount', 'bogo')")
		table.Check("promotions_bogo_quantities_check", "(kind = 'discount' AND buy_quantity = 0 AND free_quantity = 0) OR (kind = 'bogo' AND buy_quantity > 0 AND free_quantity > 0)")
	})
}
