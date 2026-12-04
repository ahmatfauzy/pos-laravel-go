package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addActiveStatusToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_active").Default(true)
	})
}
