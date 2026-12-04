package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCatalogTables(ctx context.Context) error {
	if err := schema.Create(ctx, "categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").Nullable().References("categories").NullOnDelete()
		table.String("name")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("business_id", "name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "brands", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Timestamps()
		table.Unique("business_id", "name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "units", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("abbreviation").Length(16)
		table.Timestamps()
		table.Unique("business_id", "abbreviation")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.ForeignID("category_id").Nullable().References("categories").NullOnDelete()
		table.ForeignID("brand_id").Nullable().References("brands").NullOnDelete()
		table.ForeignID("unit_id").Nullable().References("units").NullOnDelete()
		table.ForeignID("parent_product_id").Nullable().References("products").NullOnDelete()
		table.String("name")
		table.String("sku").Length(80)
		table.String("barcode").Nullable().Length(128)
		table.Text("description").Nullable()
		table.BigInteger("cost_price").Default(0)
		table.BigInteger("selling_price").Default(0)
		table.BigInteger("wholesale_price").Nullable()
		table.Decimal("minimum_stock", 14, 3).Default(0)
		table.Boolean("stock_tracked").Default(true)
		table.Boolean("is_active").Default(true)
		table.SoftDeletes()
		table.Timestamps()
		table.Unique("business_id", "sku")
		table.Unique("business_id", "barcode")
		table.Index("business_id", "name")
		table.Index("business_id", "category_id")
		table.Check("products_cost_price_check", "cost_price >= 0")
		table.Check("products_selling_price_check", "selling_price >= 0")
		table.Check("products_minimum_stock_check", "minimum_stock >= 0")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "product_price_histories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("price_type").Length(24)
		table.BigInteger("old_price").Nullable()
		table.BigInteger("new_price")
		table.Timestamp("changed_at").UseCurrent()
		table.Index("product_id", "changed_at")
	})
}
