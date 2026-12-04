package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLoyaltyTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "pos_holds", func(table *schema.Blueprint) {
		table.BigInteger("loyalty_points_redeemed").Default(0)
		table.Check("pos_holds_loyalty_points_check", "loyalty_points_redeemed >= 0")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "sales", func(table *schema.Blueprint) {
		table.BigInteger("loyalty_points_earned").Default(0)
		table.BigInteger("loyalty_points_redeemed").Default(0)
		table.BigInteger("loyalty_discount_total").Default(0)
		table.Check("sales_loyalty_values_check", "loyalty_points_earned >= 0 AND loyalty_points_redeemed >= 0 AND loyalty_discount_total >= 0")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "loyalty_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.Boolean("is_enabled").Default(true)
		table.BigInteger("earn_amount").Default(10000)
		table.BigInteger("point_value").Default(100)
		table.Timestamps()
		table.Unique("business_id")
		table.Check("loyalty_settings_values_check", "earn_amount > 0 AND point_value > 0")
	}); err != nil {
		return err
	}
	if err := schema.Create(ctx, "loyalty_transactions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().RestrictOnDelete()
		table.ForeignID("customer_id").Constrained().RestrictOnDelete()
		table.ForeignID("sale_id").Nullable().References("sales").RestrictOnDelete()
		table.ForeignID("sale_return_id").Nullable().References("sale_returns").RestrictOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("kind").Length(32)
		table.BigInteger("points_change")
		table.BigInteger("balance_after")
		table.BigInteger("amount").Default(0)
		table.Text("note").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("business_id", "customer_id", "created_at")
		table.Index("sale_id", "kind")
		table.Index("sale_return_id", "kind")
		table.Check("loyalty_transactions_kind_check", "kind IN ('earned', 'redeemed', 'earned_reversed', 'redeemed_restored')")
		table.Check("loyalty_transactions_values_check", "points_change <> 0 AND balance_after >= 0 AND amount >= 0")
	}); err != nil {
		return err
	}
	existing, err := db.Table("businesses").Get[struct {
		ID int64 `json:"id"`
	}](ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, business := range existing {
		if _, err := db.Table("loyalty_settings").InsertOrIgnore(ctx, db.Values{
			"business_id": business.ID, "is_enabled": true, "earn_amount": 10000, "point_value": 100,
			"created_at": now, "updated_at": now,
		}); err != nil {
			return err
		}
	}
	return nil
}
