package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPromotionsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "promotions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.ForeignID("outlet_id").Nullable().References("outlets").CascadeOnDelete()
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.String("code").Length(40)
		table.String("name").Length(160)
		table.String("discount_type").Length(16)
		table.BigInteger("discount_value")
		table.BigInteger("minimum_subtotal").Default(0)
		table.BigInteger("maximum_uses").Nullable()
		table.BigInteger("usage_count").Default(0)
		table.Timestamp("starts_at").Nullable()
		table.Timestamp("ends_at").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("business_id", "code")
		table.Index("business_id", "is_active", "starts_at", "ends_at")
		table.Check("promotions_discount_type_check", "discount_type IN ('fixed', 'percent')")
		table.Check("promotions_values_check", "discount_value > 0 AND minimum_subtotal >= 0 AND usage_count >= 0")
		table.Check("promotions_maximum_uses_check", "maximum_uses IS NULL OR maximum_uses > 0")
		table.Check("promotions_date_range_check", "starts_at IS NULL OR ends_at IS NULL OR ends_at >= starts_at")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "sales", func(table *schema.Blueprint) {
		table.ForeignID("promotion_id").Nullable().References("promotions").NullOnDelete()
		table.String("promotion_code").Nullable().Length(40)
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "promotion_usages", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("promotion_id").References("promotions").RestrictOnDelete()
		table.ForeignID("sale_id").Constrained().CascadeOnDelete()
		table.ForeignID("customer_id").Nullable().References("customers").NullOnDelete()
		table.ForeignID("used_by").References("users").RestrictOnDelete()
		table.BigInteger("discount_amount")
		table.Timestamp("used_at").UseCurrent()
		table.Timestamps()
		table.Unique("sale_id")
		table.Index("promotion_id", "used_at")
		table.Check("promotion_usages_discount_check", "discount_amount > 0")
	})
}
