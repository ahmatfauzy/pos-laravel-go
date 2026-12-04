package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccessControlTables(ctx context.Context) error {
	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("slug").Unique()
		table.Text("description").Nullable()
		table.Boolean("is_system").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("key").Unique()
		table.Text("description").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("role_id", "permission_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("outlet_id").Nullable().References("outlets").CascadeOnDelete()
		table.Timestamps()
		table.Unique("user_id", "role_id", "outlet_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "user_outlets", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("outlet_id").Constrained().CascadeOnDelete()
		table.Timestamps()
		table.Unique("user_id", "outlet_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("outlet_id").Nullable().References("outlets").NullOnDelete()
		table.String("event")
		table.String("subject_type").Nullable()
		table.BigInteger("subject_id").Nullable()
		table.JSONB("details").Nullable()
		table.String("ip_address").Nullable()
		table.String("user_agent").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("user_id", "created_at")
		table.Index("outlet_id", "created_at")
	})
}
