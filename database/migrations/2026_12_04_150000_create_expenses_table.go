package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createExpensesTable(ctx context.Context) error {
	return schema.Create(ctx, "expenses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.ForeignID("outlet_id").Constrained().RestrictOnDelete()
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.ForeignID("approved_by").Nullable().References("users").RestrictOnDelete()
		table.ForeignID("shift_id").Nullable().References("cashier_shifts").RestrictOnDelete()
		table.String("category").Length(100)
		table.Text("description")
		table.BigInteger("amount")
		table.String("payment_kind").Length(16)
		table.String("status").Default("pending")
		table.Text("decision_note").Nullable()
		table.Timestamp("approved_at").Nullable()
		table.Timestamps()
		table.Index("outlet_id", "status", "created_at")
		table.Index("shift_id", "status")
		table.Check("expenses_amount_check", "amount > 0")
		table.Check("expenses_payment_kind_check", "payment_kind IN ('cash', 'manual')")
		table.Check("expenses_status_check", "status IN ('pending', 'approved', 'rejected')")
	})
}
