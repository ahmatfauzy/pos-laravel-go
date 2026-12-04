package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBusinessesTable(ctx context.Context) error {
	return schema.Create(ctx, "businesses", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("currency").Length(3).Default("IDR")
		table.String("timezone").Default("Asia/Jakarta")
		table.Boolean("tax_enabled").Default(false)
		table.Decimal("tax_rate", 5, 2).Default(0)
		table.Timestamps()
		table.Check("businesses_tax_rate_check", "tax_rate >= 0 AND tax_rate <= 100")
	})
}
