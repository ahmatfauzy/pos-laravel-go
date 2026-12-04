package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addImagePathToProducts(ctx context.Context) error {
	return schema.Alter(ctx, "products", func(table *schema.Blueprint) {
		table.String("image_path").Nullable()
	})
}
