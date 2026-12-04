package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addVariantLabelToProductsTable(ctx context.Context) error {
	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.String("variant_label").Nullable().Length(80)
	})
}
