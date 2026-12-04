package reports

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

type CashFlowSummary struct {
	SalesInflow       int64 `json:"sales_inflow"`
	RefundOutflow     int64 `json:"refund_outflow"`
	SupplierOutflow   int64 `json:"supplier_outflow"`
	ExpenseOutflow    int64 `json:"expense_outflow"`
	OtherInflow       int64 `json:"other_inflow"`
	OtherOutflow      int64 `json:"other_outflow"`
	NetMovement       int64 `json:"net_movement"`
}

type CashFlowDay struct {
	Day     string `json:"day"`
	Inflow  int64  `json:"inflow"`
	Outflow int64  `json:"outflow"`
	Net     int64  `json:"net"`
}

func Financial(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}
	selected, _ := r.Session().Value[int64]("active_outlet_id")
	outlet, err := models.OutletForUser(r, user.ID, selected)
	if err != nil {
		return web.Abort(403)
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "reports.view")
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(403)
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		location = time.FixedZone("Asia/Jakarta", 7*60*60)
	}
	today := time.Now().In(location)
	from := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, location)
	to := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location)
	if filters.From != "" {
		from, err = time.ParseInLocation("2006-01-02", filters.From, location)
		if err != nil {
			return web.Invalid("from", "Tanggal mulai tidak valid.")
		}
	}
	if filters.To != "" {
		to, err = time.ParseInLocation("2006-01-02", filters.To, location)
		if err != nil {
			return web.Invalid("to", "Tanggal akhir tidak valid.")
		}
	}
	if to.Before(from) || to.Sub(from) > 366*24*time.Hour {
		return web.Invalid("to", "Rentang laporan harus berurutan dan maksimal satu tahun.")
	}
	end := to.AddDate(0, 0, 1)
	args := []any{outlet.BusinessID, outlet.ID, from, end}

	var summary CashFlowSummary
	queries := []struct {
		destination *int64
		query       string
		args        []any
	}{
		{&summary.SalesInflow, `select coalesce(sum(sp.amount), 0) from sale_payments sp join sales s on s.id = sp.sale_id
			where s.business_id = ? and s.outlet_id = ? and s.status in ('completed','partially_returned','returned','voided') and sp.recorded_as = 'manual' and sp.paid_at >= ? and sp.paid_at < ?`, args},
		{&summary.SalesInflow, `select coalesce(sum(cm.amount), 0) from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'in' and cm.reason like 'Penjualan %' and cm.created_at >= ? and cm.created_at < ?`, []any{outlet.ID, from, end}},
		{&summary.RefundOutflow, `select coalesce(sum(r.amount), 0) from refunds r join sale_returns sr on sr.id = r.sale_return_id join sales s on s.id = sr.sale_id
			where s.business_id = ? and s.outlet_id = ? and r.recorded_as = 'manual' and r.refunded_at >= ? and r.refunded_at < ?`, args},
		{&summary.RefundOutflow, `select coalesce(sum(cm.amount), 0) from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'out' and (cm.reason like 'Refund %' or cm.reason like 'Pembatalan %') and cm.created_at >= ? and cm.created_at < ?`, []any{outlet.ID, from, end}},
		{&summary.SupplierOutflow, `select coalesce(sum(pp.amount), 0) from purchase_payments pp join purchase_orders po on po.id = pp.purchase_order_id
			where po.business_id = ? and po.outlet_id = ? and pp.paid_at >= ? and pp.paid_at < ?`, args},
		{&summary.ExpenseOutflow, `select coalesce(sum(e.amount), 0) from expenses e
			where e.business_id = ? and e.outlet_id = ? and e.status = 'approved' and e.payment_kind = 'manual' and e.approved_at >= ? and e.approved_at < ?`, args},
		{&summary.ExpenseOutflow, `select coalesce(sum(cm.amount), 0) from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'out' and cm.reason like 'Pengeluaran:%' and cm.created_at >= ? and cm.created_at < ?`, []any{outlet.ID, from, end}},
		{&summary.OtherInflow, `select coalesce(sum(cm.amount), 0) from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'in' and cm.reason not like 'Penjualan %' and cm.created_at >= ? and cm.created_at < ?`, []any{outlet.ID, from, end}},
		{&summary.OtherOutflow, `select coalesce(sum(cm.amount), 0) from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'out' and cm.reason not like 'Refund %' and cm.reason not like 'Pembatalan %' and cm.reason not like 'Pengeluaran:%' and cm.created_at >= ? and cm.created_at < ?`, []any{outlet.ID, from, end}},
	}
	for _, item := range queries {
		value, err := db.Select[int64](r, item.query, item.args...)
		if err != nil {
			return web.Fail(err)
		}
		if len(value) > 0 {
			*item.destination += value[0]
		}
	}
	summary.NetMovement = summary.SalesInflow + summary.OtherInflow - summary.RefundOutflow - summary.SupplierOutflow - summary.ExpenseOutflow - summary.OtherOutflow

	flowArgs := make([]any, 0, 36)
	flowArgs = append(flowArgs, args...)
	flowArgs = append(flowArgs, outlet.ID, from, end)
	flowArgs = append(flowArgs, args...)
	flowArgs = append(flowArgs, outlet.ID, from, end)
	flowArgs = append(flowArgs, args...)
	flowArgs = append(flowArgs, args...)
	flowArgs = append(flowArgs, outlet.ID, from, end)
	flowArgs = append(flowArgs, outlet.ID, from, end)
	flowArgs = append(flowArgs, outlet.ID, from, end)
	flowArgs = append(flowArgs, outlet.ID, from, end)
	days, err := db.Select[CashFlowDay](r, `
		with flows as (
			select to_char(sp.paid_at, 'YYYY-MM-DD') as day, sp.amount as inflow, 0::bigint as outflow
			from sale_payments sp join sales s on s.id = sp.sale_id
			where s.business_id = ? and s.outlet_id = ? and s.status in ('completed','partially_returned','returned','voided') and sp.recorded_as = 'manual' and sp.paid_at >= ? and sp.paid_at < ?
			union all
			select to_char(cm.created_at, 'YYYY-MM-DD'), cm.amount, 0::bigint from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'in' and cm.reason like 'Penjualan %' and cm.created_at >= ? and cm.created_at < ?
			union all
			select to_char(r.refunded_at, 'YYYY-MM-DD'), 0::bigint, r.amount from refunds r join sale_returns sr on sr.id = r.sale_return_id join sales s on s.id = sr.sale_id
			where s.business_id = ? and s.outlet_id = ? and r.recorded_as = 'manual' and r.refunded_at >= ? and r.refunded_at < ?
			union all
			select to_char(cm.created_at, 'YYYY-MM-DD'), 0::bigint, cm.amount from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'out' and (cm.reason like 'Refund %' or cm.reason like 'Pembatalan %') and cm.created_at >= ? and cm.created_at < ?
			union all
			select to_char(pp.paid_at, 'YYYY-MM-DD'), 0::bigint, pp.amount from purchase_payments pp join purchase_orders po on po.id = pp.purchase_order_id
			where po.business_id = ? and po.outlet_id = ? and pp.paid_at >= ? and pp.paid_at < ?
			union all
			select to_char(e.approved_at, 'YYYY-MM-DD'), 0::bigint, e.amount from expenses e
			where e.business_id = ? and e.outlet_id = ? and e.status = 'approved' and e.payment_kind = 'manual' and e.approved_at >= ? and e.approved_at < ?
			union all
			select to_char(cm.created_at, 'YYYY-MM-DD'), 0::bigint, cm.amount from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'out' and cm.reason like 'Pengeluaran:%' and cm.created_at >= ? and cm.created_at < ?
			union all
			select to_char(cm.created_at, 'YYYY-MM-DD'), cm.amount, 0::bigint from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'in' and cm.reason not like 'Penjualan %' and cm.created_at >= ? and cm.created_at < ?
			union all
			select to_char(cm.created_at, 'YYYY-MM-DD'), 0::bigint, cm.amount from cash_movements cm join cashier_shifts cs on cs.id = cm.shift_id
			where cs.outlet_id = ? and cm.kind = 'out' and cm.reason not like 'Refund %' and cm.reason not like 'Pembatalan %' and cm.reason not like 'Pengeluaran:%' and cm.created_at >= ? and cm.created_at < ?
		)
		select day, sum(inflow)::bigint as inflow, sum(outflow)::bigint as outflow,
		       (sum(inflow) - sum(outflow))::bigint as net
		from flows group by day order by day desc`, flowArgs...)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reports/Financial", inertia.Props{
		"summary": summary, "days": days, "from": from.Format("2006-01-02"), "to": to.Format("2006-01-02"),
	})
}
