package reports

import (
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type Summary struct {
	Transactions             int   `json:"transactions"`
	GrossSales               int64 `json:"gross_sales"`
	Discounts                int64 `json:"discounts"`
	Refunds                  int64 `json:"refunds"`
	NetSales                 int64 `json:"net_sales"`
	CostOfGoods              int64 `json:"cost_of_goods"`
	GrossProfit              int64 `json:"gross_profit"`
	ApprovedExpenses         int64 `json:"approved_expenses"`
	EstimatedOperatingProfit int64 `json:"estimated_operating_profit"`
	AverageSale              int64 `json:"average_sale"`
}

type TopProduct struct {
	Name     string          `json:"name"`
	Quantity numeric.Decimal `json:"quantity"`
	Sales    int64           `json:"sales"`
}

type Breakdown struct {
	Name  string          `json:"name"`
	Count numeric.Decimal `json:"count"`
	Total int64           `json:"total"`
}

type SalesTrendRow struct {
	Date         string `json:"date"`
	Transactions int64  `json:"transactions"`
	GrossSales   int64  `json:"gross_sales"`
	Refunds      int64  `json:"refunds"`
	NetSales     int64  `json:"net_sales"`
}

type InventoryFilters struct {
	Q    string `json:"q"`
	From string `json:"from"`
	To   string `json:"to"`
}

type InventoryMovementBreakdown struct {
	Kind        string          `json:"kind"`
	Entries     int64           `json:"entries"`
	NetQuantity numeric.Decimal `json:"net_quantity"`
	GrossValue  numeric.Decimal `json:"gross_value"`
}

type InventoryMovementRow struct {
	ID             int64           `json:"id"`
	Name           string          `json:"name"`
	SKU            string          `json:"sku"`
	Kind           string          `json:"kind"`
	QuantityChange numeric.Decimal `json:"quantity_change"`
	UnitCost       numeric.Decimal `json:"unit_cost"`
	Reason         *string         `json:"reason"`
	CreatedAt      time.Time       `json:"created_at"`
}

type ExpiryRow struct {
	ID          int64           `json:"id"`
	Name        string          `json:"name"`
	SKU         string          `json:"sku"`
	BatchNumber *string         `json:"batch_number"`
	ExpiresOn   *time.Time      `json:"expires_on"`
	Expired     bool            `json:"expired"`
	Quantity    numeric.Decimal `json:"quantity"`
	UnitCost    numeric.Decimal `json:"unit_cost"`
	Valuation   int64           `json:"valuation"`
}

type SlowMovingRow struct {
	ProductID     int64           `json:"product_id"`
	Name          string          `json:"name"`
	SKU           string          `json:"sku"`
	Quantity      numeric.Decimal `json:"quantity"`
	LastSoldAt    *time.Time      `json:"last_sold_at"`
	DaysSinceSale int             `json:"days_since_sale"`
}

type InventoryValuationRow struct {
	ProductID       int64           `json:"product_id"`
	Name            string          `json:"name"`
	SKU             string          `json:"sku"`
	Quantity        numeric.Decimal `json:"quantity"`
	AverageUnitCost numeric.Decimal `json:"average_unit_cost"`
	Valuation       int64           `json:"valuation"`
}

type InventoryValuationSummary struct {
	Products int             `json:"products"`
	Units    numeric.Decimal `json:"units"`
	Value    int64           `json:"value"`
}

type PurchaseSummary struct {
	Orders            int   `json:"orders"`
	OrderedValue      int64 `json:"ordered_value"`
	ReceivedValue     int64 `json:"received_value"`
	OutstandingOrders int   `json:"outstanding_orders"`
	SupplierPayable   int64 `json:"supplier_payable"`
}

type SupplierPurchaseRow struct {
	Name        string `json:"name"`
	Orders      int64  `json:"orders"`
	Ordered     int64  `json:"ordered"`
	Paid        int64  `json:"paid"`
	Returned    int64  `json:"returned"`
	Outstanding int64  `json:"outstanding"`
}

type OutstandingPurchaseRow struct {
	ID              int64      `json:"id"`
	Number          string     `json:"number"`
	Supplier        string     `json:"supplier"`
	ReceivingStatus string     `json:"receiving_status"`
	PaymentStatus   string     `json:"payment_status"`
	Total           int64      `json:"total"`
	Paid            int64      `json:"paid"`
	Returned        int64      `json:"returned"`
	Outstanding     int64      `json:"outstanding"`
	OrderedAt       *time.Time `json:"ordered_at"`
}

func Sales(r *web.Request) *web.Response {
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
	statuses := []string{"completed", "partially_returned", "returned"}
	sales := db.Table("sales").WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).
		WhereIn("status", statuses).Where("sold_at", ">=", from).Where("sold_at", "<", end)
	transactions, err := sales.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	gross, err := sales.Sum[int64](r, "subtotal")
	if err != nil {
		return web.Fail(err)
	}
	discounts, err := sales.Sum[int64](r, "discount_total")
	if err != nil {
		return web.Fail(err)
	}
	total, err := sales.Sum[int64](r, "total")
	if err != nil {
		return web.Fail(err)
	}
	cost, err := sales.Sum[int64](r, "cost_total")
	if err != nil {
		return web.Fail(err)
	}
	refunds, err := db.Table("sale_returns as sr").Join("sales as s", "s.id", "=", "sr.sale_id").
		WhereEq("s.business_id", outlet.BusinessID).WhereEq("s.outlet_id", outlet.ID).
		WhereIn("s.status", statuses).
		Where("sr.returned_at", ">=", from).Where("sr.returned_at", "<", end).Sum[int64](r, "sr.amount")
	if err != nil {
		return web.Fail(err)
	}
	returnedCost, err := db.Table("sale_return_items as sri").Join("sale_returns as sr", "sr.id", "=", "sri.sale_return_id").
		Join("sale_items as si", "si.id", "=", "sri.sale_item_id").Join("sales as s", "s.id", "=", "sr.sale_id").
		WhereEq("s.business_id", outlet.BusinessID).WhereEq("s.outlet_id", outlet.ID).
		WhereIn("s.status", statuses).
		Where("sr.returned_at", ">=", from).Where("sr.returned_at", "<", end).
		SelectRaw("coalesce(sum(sri.quantity * si.unit_cost), 0) as returned_cost").Get[struct {
		ReturnedCost numeric.Decimal `json:"returned_cost"`
	}](r)
	if err != nil {
		return web.Fail(err)
	}
	var returnedCostAmount int64
	if len(returnedCost) > 0 {
		returnedCostAmount, err = strconv.ParseInt(returnedCost[0].ReturnedCost.Round(0).String(), 10, 64)
		if err != nil {
			return web.Fail(err)
		}
	}
	netSales := total - refunds
	netCost := cost - returnedCostAmount
	if netCost < 0 {
		netCost = 0
	}
	approvedExpenses, err := db.Table("expenses").WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).
		WhereEq("status", "approved").Where("approved_at", ">=", from).Where("approved_at", "<", end).Sum[int64](r, "amount")
	if err != nil {
		return web.Fail(err)
	}
	grossProfit := netSales - netCost
	average := int64(0)
	if transactions > 0 {
		average = netSales / int64(transactions)
	}
	topProducts, err := db.Table("sale_items as si").Join("sales as s", "s.id", "=", "si.sale_id").
		WhereEq("s.business_id", outlet.BusinessID).WhereEq("s.outlet_id", outlet.ID).
		WhereIn("s.status", statuses).Where("s.sold_at", ">=", from).Where("s.sold_at", "<", end).
		Select("si.product_name as name").SelectRaw("sum(si.quantity) as quantity").SelectRaw("sum(si.line_total) as sales").
		GroupBy("si.product_name").OrderByRaw("sum(si.quantity) desc").Limit(10).Get[TopProduct](r)
	if err != nil {
		return web.Fail(err)
	}
	categorySales, err := db.Select[Breakdown](r, `
		select coalesce(c.name, 'Tanpa kategori') as name,
		       coalesce(sum(si.line_total), 0) as total,
		       coalesce(sum(si.quantity), 0) as count
		from sale_items si
		join sales s on s.id = si.sale_id
		join products p on p.id = si.product_id
		left join categories c on c.id = p.category_id
		where s.business_id = ? and s.outlet_id = ? and s.status in ('completed', 'partially_returned', 'returned')
		  and s.sold_at >= ? and s.sold_at < ?
		group by c.name
		order by total desc
		limit 10`, outlet.BusinessID, outlet.ID, from, end)
	if err != nil {
		return web.Fail(err)
	}
	paymentMix, err := db.Select[Breakdown](r, `
		select coalesce(pm.name, 'Metode diarsipkan') as name,
		       count(*)::bigint as count,
		       coalesce(sum(sp.amount), 0) as total
		from sale_payments sp
		join sales s on s.id = sp.sale_id
		left join payment_methods pm on pm.id = sp.payment_method_id
		where s.business_id = ? and s.outlet_id = ? and s.status in ('completed', 'partially_returned', 'returned')
		  and s.sold_at >= ? and s.sold_at < ?
		group by pm.name
		order by total desc`, outlet.BusinessID, outlet.ID, from, end)
	if err != nil {
		return web.Fail(err)
	}
	cashierSales, err := db.Select[Breakdown](r, `
		select coalesce(u.name, 'Kasir nonaktif') as name,
		       count(s.id)::numeric as count,
		       coalesce(sum(s.total), 0) as total
		from sales s
		left join users u on u.id = s.cashier_id
		where s.business_id = ? and s.outlet_id = ? and s.status in ('completed', 'partially_returned', 'returned')
		  and s.sold_at >= ? and s.sold_at < ?
	group by u.name order by total desc limit 25`, outlet.BusinessID, outlet.ID, from, end)
	if err != nil {
		return web.Fail(err)
	}
	dailyTrend, err := db.Select[SalesTrendRow](r, `
		with days as (
			select generate_series(?::date, ?::date, interval '1 day')::date as day
		), sales_by_day as (
			select date(s.sold_at::timestamptz at time zone 'Asia/Jakarta') as day,
				count(*)::bigint as transactions, coalesce(sum(s.subtotal), 0) as gross_sales,
				coalesce(sum(s.total), 0) as sales_total
			from sales s
			where s.business_id = ? and s.outlet_id = ? and s.status in ('completed', 'partially_returned', 'returned')
			  and s.sold_at >= ? and s.sold_at < ?
			group by 1
		), refunds_by_day as (
			select date(sr.returned_at::timestamptz at time zone 'Asia/Jakarta') as day,
				coalesce(sum(sr.amount), 0) as refunds
			from sale_returns sr
			join sales s on s.id = sr.sale_id
			where s.business_id = ? and s.outlet_id = ? and s.status in ('completed', 'partially_returned', 'returned')
			  and sr.returned_at >= ? and sr.returned_at < ?
			group by 1
		)
		select to_char(days.day, 'YYYY-MM-DD') as date,
			coalesce(s.transactions, 0) as transactions, coalesce(s.gross_sales, 0) as gross_sales,
			coalesce(r.refunds, 0) as refunds,
			coalesce(s.sales_total, 0) - coalesce(r.refunds, 0) as net_sales
		from days
		left join sales_by_day s on s.day = days.day
		left join refunds_by_day r on r.day = days.day
		order by days.day`,
		from.Format("2006-01-02"), to.Format("2006-01-02"), outlet.BusinessID, outlet.ID, from, end,
		outlet.BusinessID, outlet.ID, from, end)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reports/Sales", inertia.Props{
		"summary": Summary{Transactions: transactions, GrossSales: gross, Discounts: discounts, Refunds: refunds,
			NetSales: netSales, CostOfGoods: netCost, GrossProfit: grossProfit, ApprovedExpenses: approvedExpenses,
			EstimatedOperatingProfit: grossProfit - approvedExpenses, AverageSale: average},
		"topProducts": topProducts, "categorySales": categorySales, "paymentMix": paymentMix, "cashierSales": cashierSales,
		"dailyTrend": dailyTrend,
		"from":       from.Format("2006-01-02"), "to": to.Format("2006-01-02"),
	})
}

func Inventory(r *web.Request) *web.Response {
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
	filters, err := r.Query[InventoryFilters]()
	if err != nil {
		return web.Fail(err)
	}
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		location = time.FixedZone("Asia/Jakarta", 7*60*60)
	}
	today := time.Now().In(location)
	to := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location)
	from := to.AddDate(0, 0, -29)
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
	term := strings.TrimSpace(filters.Q)
	baseQuery := db.Table("inventories as i").Join("products as p", "p.id", "=", "i.product_id").
		WhereEq("i.outlet_id", outlet.ID).WhereEq("p.business_id", outlet.BusinessID).WhereNull("p.deleted_at")
	query := baseQuery
	if term != "" {
		pattern := "%" + term + "%"
		query = query.WhereGroup(func(group *db.Query) *db.Query {
			return group.WhereLike("p.name", pattern, false).OrWhereLike("p.sku", pattern, false)
		})
	}
	page, err := query.Select("p.id as product_id", "p.name as name", "p.sku as sku", "i.quantity as quantity", "i.average_unit_cost as average_unit_cost").
		SelectRaw("round(i.quantity * i.average_unit_cost) as valuation").OrderBy("p.name").Paginate[InventoryValuationRow](r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	products, err := baseQuery.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	units, err := baseQuery.Sum[numeric.Decimal](r, "i.quantity")
	if err != nil {
		return web.Fail(err)
	}
	value, err := db.Select[numeric.Decimal](r,
		"select coalesce(sum(i.quantity * i.average_unit_cost), 0) from inventories as i inner join products as p on p.id = i.product_id where i.outlet_id = ? and p.business_id = ? and p.deleted_at is null",
		outlet.ID, outlet.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	totalValue := int64(0)
	if len(value) > 0 {
		totalValue, err = strconv.ParseInt(value[0].Round(0).String(), 10, 64)
		if err != nil {
			return web.Fail(err)
		}
	}
	movementBreakdown, err := db.Table("inventory_movements").WhereEq("outlet_id", outlet.ID).
		Where("created_at", ">=", from).Where("created_at", "<", end).
		Select("kind").SelectRaw("count(*) as entries").SelectRaw("coalesce(sum(quantity_change), 0) as net_quantity").
		SelectRaw("coalesce(sum(abs(quantity_change) * unit_cost), 0) as gross_value").
		GroupBy("kind").OrderByDesc("entries").Get[InventoryMovementBreakdown](r)
	if err != nil {
		return web.Fail(err)
	}
	movementRows, err := db.Table("inventory_movements as im").
		Join("products as p", "p.id", "=", "im.product_id").
		WhereEq("im.outlet_id", outlet.ID).WhereEq("p.business_id", outlet.BusinessID).
		Where("im.created_at", ">=", from).Where("im.created_at", "<", end).
		Select("im.id", "p.name as name", "p.sku as sku", "im.kind", "im.quantity_change", "im.unit_cost", "im.reason", "im.created_at").
		OrderByDesc("im.created_at").Limit(100).Get[InventoryMovementRow](r)
	if err != nil {
		return web.Fail(err)
	}
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, location)
	expiryCutoff := todayStart.AddDate(0, 0, 90)
	expiryRows, err := db.Select[ExpiryRow](r, `
		select b.id, p.name, p.sku, b.batch_number, b.expires_on, b.expires_on < ? as expired, b.quantity, b.unit_cost,
		       round(b.quantity * b.unit_cost)::bigint as valuation
		from inventory_batches b
		join products p on p.id = b.product_id
		where b.outlet_id = ? and p.business_id = ? and p.deleted_at is null
		  and b.quantity > 0 and b.expires_on is not null and b.expires_on <= ?
		order by b.expires_on asc, p.name asc, b.id asc limit 100`, todayStart, outlet.ID, outlet.BusinessID, expiryCutoff)
	if err != nil {
		return web.Fail(err)
	}
	slowCutoff := todayStart.AddDate(0, 0, -90)
	slowMoving, err := db.Select[SlowMovingRow](r, `
		select p.id as product_id, p.name, p.sku, i.quantity,
		       ls.last_sold_at,
		       greatest(0, (?::date - coalesce(ls.last_sold_at::date, p.created_at::date)))::int as days_since_sale
		from inventories i
		join products p on p.id = i.product_id
		left join (
			select si.product_id, max(s.sold_at) as last_sold_at
			from sale_items si
			join sales s on s.id = si.sale_id
			where s.business_id = ? and s.outlet_id = ? and s.status in ('completed', 'partially_returned')
			group by si.product_id
		) ls on ls.product_id = p.id
		where p.business_id = ? and p.deleted_at is null and i.outlet_id = ? and i.quantity > 0
		  and coalesce(ls.last_sold_at, p.created_at) <= ?
		order by ls.last_sold_at asc nulls first, p.name asc limit 100`,
		todayStart, outlet.BusinessID, outlet.ID, outlet.BusinessID, outlet.ID, slowCutoff)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Reports/Inventory", inertia.Props{
		"rows": page.Items(), "links": page.Links(), "total": page.Total(), "search": term,
		"summary":           InventoryValuationSummary{Products: products, Units: units, Value: totalValue},
		"movementBreakdown": movementBreakdown, "movementRows": movementRows,
		"expiryRows": expiryRows, "slowMoving": slowMoving,
		"from": from.Format("2006-01-02"), "to": to.Format("2006-01-02"),
	})
}

func Purchases(r *web.Request) *web.Response {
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
	orders := db.Table("purchase_orders").WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).
		WhereIn("receiving_status", []string{"ordered", "partially_received", "received"}).
		Where("ordered_at", ">=", from).Where("ordered_at", "<", end)
	orderCount, err := orders.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	orderedValue, err := orders.Sum[int64](r, "total")
	if err != nil {
		return web.Fail(err)
	}
	receivedValues, err := db.Select[numeric.Decimal](r, `
		select coalesce(sum(gri.quantity_received * poi.unit_cost), 0)
		from goods_receipt_items gri
		join goods_receipts gr on gr.id = gri.goods_receipt_id
		join purchase_order_items poi on poi.id = gri.purchase_order_item_id
		join purchase_orders po on po.id = gr.purchase_order_id
		where po.business_id = ? and po.outlet_id = ? and gr.received_at >= ? and gr.received_at < ?`,
		outlet.BusinessID, outlet.ID, from, end)
	if err != nil {
		return web.Fail(err)
	}
	receivedValue := int64(0)
	if len(receivedValues) > 0 {
		receivedValue, err = strconv.ParseInt(receivedValues[0].Round(0).String(), 10, 64)
		if err != nil {
			return web.Fail(err)
		}
	}
	open := db.Table("purchase_orders").WhereEq("business_id", outlet.BusinessID).WhereEq("outlet_id", outlet.ID).
		WhereIn("receiving_status", []string{"ordered", "partially_received", "received"}).
		WhereIn("payment_status", []string{"unpaid", "partial"})
	openCount, err := open.Count(r)
	if err != nil {
		return web.Fail(err)
	}
	payables, err := db.Select[int64](r, `
		select coalesce(sum(greatest(total - paid_total - returned_total, 0)), 0)
		from purchase_orders
		where business_id = ? and outlet_id = ? and receiving_status in ('ordered', 'partially_received', 'received')`, outlet.BusinessID, outlet.ID)
	if err != nil {
		return web.Fail(err)
	}
	supplierRows, err := db.Select[SupplierPurchaseRow](r, `
		select sp.name as name, count(po.id)::bigint as orders,
		       coalesce(sum(po.total), 0) as ordered,
		       coalesce(sum(po.paid_total), 0) as paid,
		       coalesce(sum(po.returned_total), 0) as returned,
		       coalesce(sum(greatest(po.total - po.paid_total - po.returned_total, 0)), 0) as outstanding
		from purchase_orders po
		join suppliers sp on sp.id = po.supplier_id
		where po.business_id = ? and po.outlet_id = ? and po.receiving_status in ('ordered', 'partially_received', 'received')
		  and po.ordered_at >= ? and po.ordered_at < ?
		group by sp.name order by ordered desc limit 25`, outlet.BusinessID, outlet.ID, from, end)
	if err != nil {
		return web.Fail(err)
	}
	openOrders, err := db.Select[OutstandingPurchaseRow](r, `
		select po.id, po.number, sp.name as supplier, po.receiving_status, po.payment_status,
		       po.total, po.paid_total as paid, po.returned_total as returned,
		       greatest(po.total - po.paid_total - po.returned_total, 0) as outstanding, po.ordered_at
		from purchase_orders po
		join suppliers sp on sp.id = po.supplier_id
		where po.business_id = ? and po.outlet_id = ? and po.receiving_status in ('ordered', 'partially_received', 'received')
		  and po.payment_status in ('unpaid', 'partial')
		order by po.ordered_at asc nulls last, po.id asc limit 50`, outlet.BusinessID, outlet.ID)
	if err != nil {
		return web.Fail(err)
	}
	payable := int64(0)
	if len(payables) > 0 {
		payable = payables[0]
	}
	return inertia.Render("Reports/Purchases", inertia.Props{
		"summary": PurchaseSummary{Orders: orderCount, OrderedValue: orderedValue, ReceivedValue: receivedValue,
			OutstandingOrders: openCount, SupplierPayable: payable},
		"suppliers": supplierRows, "outstandingOrders": openOrders,
		"from": from.Format("2006-01-02"), "to": to.Format("2006-01-02"),
	})
}
