package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addActiveStatusToCatalogAttributes(ctx context.Context) error {
	if err := schema.Alter(ctx, "brands", func(table *schema.Blueprint) {
		table.Boolean("is_active").Default(true)
	}); err != nil {
		return err
	}
	return schema.Alter(ctx, "units", func(table *schema.Blueprint) {
		table.Boolean("is_active").Default(true)
	})
}
