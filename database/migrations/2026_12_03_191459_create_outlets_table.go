package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOutletsTable(ctx context.Context) error {
	return schema.Create(ctx, "outlets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.String("code").Length(32)
		table.String("name")
		table.String("phone").Nullable()
		table.Text("address").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("business_id", "code")
	})
}
