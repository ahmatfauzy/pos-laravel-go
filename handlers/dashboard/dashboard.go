package dashboard

import (
	"strconv"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

type Summary struct {
	Outlets        int `json:"outlets"`
	Products       int `json:"products"`
	LowStock       int `json:"low_stock"`
	OutOfStock     int `json:"out_of_stock"`
	ActiveCashiers int `json:"active_cashiers"`
	GrossSales int64 `json:"gross_sales"`
	NetSales int64 `json:"net_sales"`
	CostOfGoodsSold int64 `json:"cost_of_goods_sold"`
	GrossProfit int64 `json:"gross_profit"`
	Transactions int `json:"transactions"`
	AverageTicket int64 `json:"average_ticket"`
	InventoryValue int64 `json:"inventory_value"`
	ProductsSold numeric.Decimal `json:"products_sold"`
}

type TopProduct struct { Name string `json:"name"`; Quantity numeric.Decimal `json:"quantity"` }
type PaymentTotal struct { Name string `json:"name"`; Amount int64 `json:"amount"` }

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil { return web.Abort(401) }
	selected, _ := r.Session().Value[int64]("active_outlet_id")
	outlet, err := models.OutletForUser(r, user.ID, selected)
	if err != nil { return web.Abort(403) }
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "dashboard.view")
	if err != nil { return web.Fail(err) }
	if !allowed { return web.Abort(403) }
	accessibleOutlets, err := models.AccessibleOutlets(r, user.ID)
	if err != nil { return web.Fail(err) }

	products, err := db.Table("products").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).WhereNull("deleted_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	lowStock, err := db.Table("inventories as i").
		Join("products as p", "p.id", "=", "i.product_id").
		WhereEq("i.outlet_id", outlet.ID).
		WhereEq("p.is_active", true).
		WhereNull("p.deleted_at").
		WhereColumn("i.quantity", "<=", "p.minimum_stock").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	outOfStock, err := db.Table("inventories as i").
		Join("products as p", "p.id", "=", "i.product_id").
		WhereEq("i.outlet_id", outlet.ID).
		WhereEq("p.is_active", true).
		WhereNull("p.deleted_at").
		WhereEq("i.quantity", 0).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	cashiers, err := db.Table("user_roles as ur").
		Join("roles as roles", "roles.id", "=", "ur.role_id").
		Join("users as users", "users.id", "=", "ur.user_id").
		Join("user_outlets as uo", "uo.user_id", "=", "ur.user_id").
		WhereEq("uo.outlet_id", outlet.ID).
		WhereEq("roles.slug", "cashier").
		WhereEq("users.is_active", true).
		CountDistinct(r, "ur.user_id")
	if err != nil {
		return web.Fail(err)
	}

	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil { location = time.FixedZone("Asia/Jakarta", 7*60*60) }
	now := time.Now().In(location)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	end := start.Add(24 * time.Hour)
	today := db.Table("sales").WhereEq("outlet_id", outlet.ID).WhereEq("status", "completed").Where("sold_at", ">=", start).Where("sold_at", "<", end)
	grossSales, err := today.Sum[int64](r, "subtotal")
	if err != nil { return web.Fail(err) }
	discounts, err := today.Sum[int64](r, "discount_total")
	if err != nil { return web.Fail(err) }
	costs, err := today.Sum[int64](r, "cost_total")
	if err != nil { return web.Fail(err) }
	transactions, err := today.Count(r)
	if err != nil { return web.Fail(err) }
	productsSold, err := db.Table("sale_items as si").Join("sales as s", "s.id", "=", "si.sale_id").WhereEq("s.outlet_id", outlet.ID).WhereEq("s.status", "completed").Where("s.sold_at", ">=", start).Where("s.sold_at", "<", end).Sum[numeric.Decimal](r, "si.quantity")
	if err != nil { return web.Fail(err) }
	inventoryValues, err := db.Select[numeric.Decimal](r, "select coalesce(sum(quantity * average_unit_cost), 0) from inventories where outlet_id = ?", outlet.ID)
	if err != nil { return web.Fail(err) }
	inventoryValueInt, err := strconv.ParseInt(inventoryValues[0].Round(0).String(), 10, 64)
	if err != nil { return web.Fail(err) }
	topProducts, err := db.Table("sale_items as si").Join("sales as s", "s.id", "=", "si.sale_id").
		WhereEq("s.outlet_id", outlet.ID).WhereEq("s.status", "completed").Where("s.sold_at", ">=", start).Where("s.sold_at", "<", end).
		Select("si.product_name as name").SelectRaw("sum(si.quantity) as quantity").GroupBy("si.product_name").OrderByRaw("sum(si.quantity) desc").Limit(5).Get[TopProduct](r)
	if err != nil { return web.Fail(err) }
	payments, err := db.Table("sale_payments as sp").Join("sales as s", "s.id", "=", "sp.sale_id").Join("payment_methods as pm", "pm.id", "=", "sp.payment_method_id").
		WhereEq("s.outlet_id", outlet.ID).WhereEq("s.status", "completed").Where("s.sold_at", ">=", start).Where("s.sold_at", "<", end).
		Select("pm.name as name").SelectRaw("sum(sp.amount) as amount").GroupBy("pm.name").OrderBy("pm.name").Get[PaymentTotal](r)
	if err != nil { return web.Fail(err) }
	recent, err := db.Table("sales").WhereEq("outlet_id", outlet.ID).OrderByDesc("sold_at").Limit(6).Get[models.Sale](r)
	if err != nil { return web.Fail(err) }
	netSales := grossSales - discounts
	average := int64(0)
	if transactions > 0 { average = netSales / int64(transactions) }

	return inertia.Render("Dashboard/Index", inertia.Props{
		"summary": Summary{
			Outlets:        len(accessibleOutlets),
			Products:       products,
			LowStock:       lowStock,
			OutOfStock:     outOfStock,
			ActiveCashiers: cashiers,
			GrossSales: grossSales,
			NetSales: netSales,
			CostOfGoodsSold: costs,
			GrossProfit: netSales - costs,
			Transactions: transactions,
			AverageTicket: average,
			InventoryValue: inventoryValueInt,
			ProductsSold: productsSold,
		},
		"topProducts": topProducts,
		"paymentTotals": payments,
		"recentSales": recent,
		"periodStart": start.Format("2006-01-02"),
	})
}
