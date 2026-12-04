package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createRetailOperationsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "suppliers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("contact_name").Nullable()
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.Text("address").Nullable()
		table.String("payment_terms").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Index("business_id", "name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.String("membership_number").Nullable()
		table.BigInteger("loyalty_points").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("business_id", "phone")
		table.Unique("business_id", "membership_number")
		table.Index("business_id", "name")
		table.Check("customers_points_check", "loyalty_points >= 0")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "payment_methods", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.String("code").Length(32)
		table.String("name")
		table.String("kind").Length(24)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("business_id", "code")
		table.Check("payment_methods_kind_check", "kind IN ('cash', 'manual')")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "cash_registers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("outlet_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("outlet_id", "name")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "cashier_shifts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cash_register_id").Constrained().RestrictOnDelete()
		table.ForeignID("outlet_id").Constrained().RestrictOnDelete()
		table.ForeignID("cashier_id").References("users").RestrictOnDelete()
		table.BigInteger("opening_cash")
		table.BigInteger("expected_cash").Default(0)
		table.BigInteger("actual_cash").Nullable()
		table.BigInteger("cash_discrepancy").Nullable()
		table.String("status").Default("open")
		table.Text("opening_note").Nullable()
		table.Text("closing_note").Nullable()
		table.Timestamp("opened_at").UseCurrent()
		table.Timestamp("closed_at").Nullable()
		table.Timestamps()
		table.Index("cashier_id", "status")
		table.Index("outlet_id", "opened_at")
		table.Check("cashier_shifts_amount_check", "opening_cash >= 0 AND expected_cash >= 0")
		table.Check("cashier_shifts_status_check", "status IN ('open', 'closed')")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "cash_movements", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shift_id").References("cashier_shifts").CascadeOnDelete()
		table.ForeignID("user_id").References("users").RestrictOnDelete()
		table.String("kind").Length(16)
		table.BigInteger("amount")
		table.String("reason")
		table.Timestamp("created_at").UseCurrent()
		table.Check("cash_movements_amount_check", "amount > 0")
		table.Check("cash_movements_kind_check", "kind IN ('in', 'out')")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "sales", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().RestrictOnDelete()
		table.ForeignID("outlet_id").Constrained().RestrictOnDelete()
		table.ForeignID("cashier_id").References("users").RestrictOnDelete()
		table.ForeignID("shift_id").References("cashier_shifts").RestrictOnDelete()
		table.ForeignID("customer_id").Nullable().References("customers").NullOnDelete()
		table.String("number").Length(64)
		table.String("idempotency_key").Length(80)
		table.String("status").Default("completed")
		table.BigInteger("subtotal")
		table.BigInteger("discount_total").Default(0)
		table.BigInteger("tax_total").Default(0)
		table.BigInteger("total")
		table.BigInteger("paid_total")
		table.BigInteger("change_total").Default(0)
		table.BigInteger("cost_total").Default(0)
		table.Text("note").Nullable()
		table.Timestamp("sold_at").UseCurrent()
		table.Timestamps()
		table.Unique("business_id", "number")
		table.Unique("cashier_id", "idempotency_key")
		table.Index("outlet_id", "sold_at")
		table.Index("cashier_id", "sold_at")
		table.Check("sales_amounts_check", "subtotal >= 0 AND discount_total >= 0 AND tax_total >= 0 AND total >= 0 AND paid_total >= total AND change_total >= 0 AND cost_total >= 0")
		table.Check("sales_status_check", "status IN ('completed', 'voided', 'partially_returned', 'returned')")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "sale_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_id").Constrained().RestrictOnDelete()
		table.ForeignID("product_id").Nullable().References("products").NullOnDelete()
		table.String("product_name")
		table.String("sku")
		table.Decimal("quantity", 14, 3)
		table.BigInteger("unit_price")
		table.BigInteger("unit_cost")
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("line_total")
		table.Timestamps()
		table.Check("sale_items_values_check", "quantity > 0 AND unit_price >= 0 AND unit_cost >= 0 AND discount_amount >= 0 AND line_total >= 0")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "sale_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sale_id").Constrained().CascadeOnDelete()
		table.ForeignID("payment_method_id").Constrained().RestrictOnDelete()
		table.BigInteger("amount")
		table.String("reference").Nullable()
		table.String("recorded_as").Default("manual")
		table.Timestamp("paid_at").UseCurrent()
		table.Timestamps()
		table.Check("sale_payments_amount_check", "amount > 0")
		table.Check("sale_payments_recorded_as_check", "recorded_as IN ('cash', 'manual')")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "purchase_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().RestrictOnDelete()
		table.ForeignID("outlet_id").Constrained().RestrictOnDelete()
		table.ForeignID("supplier_id").Constrained().RestrictOnDelete()
		table.ForeignID("created_by").References("users").RestrictOnDelete()
		table.String("number").Length(64)
		table.String("receiving_status").Default("draft")
		table.String("payment_status").Default("unpaid")
		table.BigInteger("subtotal")
		table.BigInteger("discount_total").Default(0)
		table.BigInteger("tax_total").Default(0)
		table.BigInteger("total")
		table.BigInteger("paid_total").Default(0)
		table.Text("note").Nullable()
		table.Timestamp("ordered_at").Nullable()
		table.Timestamps()
		table.Unique("business_id", "number")
		table.Index("outlet_id", "receiving_status")
		table.Check("purchase_orders_receiving_status_check", "receiving_status IN ('draft', 'ordered', 'partially_received', 'received', 'cancelled')")
		table.Check("purchase_orders_payment_status_check", "payment_status IN ('unpaid', 'partial', 'paid')")
		table.Check("purchase_orders_amounts_check", "subtotal >= 0 AND discount_total >= 0 AND tax_total >= 0 AND total >= 0 AND paid_total >= 0 AND paid_total <= total")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "purchase_order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("purchase_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.Decimal("quantity_ordered", 14, 3)
		table.Decimal("quantity_received", 14, 3).Default(0)
		table.BigInteger("unit_cost")
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("line_total")
		table.Timestamps()
		table.Check("purchase_order_items_qty_check", "quantity_ordered > 0 AND quantity_received >= 0 AND quantity_received <= quantity_ordered")
		table.Check("purchase_order_items_cost_check", "unit_cost >= 0 AND discount_amount >= 0 AND line_total >= 0")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "goods_receipts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("purchase_order_id").Constrained().RestrictOnDelete()
		table.ForeignID("received_by").References("users").RestrictOnDelete()
		table.String("number").Length(64).Unique()
		table.Text("note").Nullable()
		table.Timestamp("received_at").UseCurrent()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "goods_receipt_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("goods_receipt_id").Constrained().CascadeOnDelete()
		table.ForeignID("purchase_order_item_id").Constrained().RestrictOnDelete()
		table.Decimal("quantity_received", 14, 3)
		table.Timestamps()
		table.Check("goods_receipt_items_qty_check", "quantity_received > 0")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "purchase_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("purchase_order_id").Constrained().RestrictOnDelete()
		table.ForeignID("recorded_by").References("users").RestrictOnDelete()
		table.BigInteger("amount")
		table.String("reference").Nullable()
		table.Text("note").Nullable()
		table.Timestamp("paid_at").UseCurrent()
		table.Timestamps()
		table.Check("purchase_payments_amount_check", "amount > 0")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("business_id").Constrained().CascadeOnDelete()
		table.String("key")
		table.JSONB("value")
		table.Timestamps()
		table.Unique("business_id", "key")
	})
}
