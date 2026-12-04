package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/cashregisters"
	"app/handlers/catalogattributes"
	"app/handlers/categories"
	"app/handlers/customers"
	"app/handlers/dashboard"
	"app/handlers/expenses"
	"app/handlers/inventory"
	"app/handlers/outlets"
	"app/handlers/passwords"
	"app/handlers/pos"
	"app/handlers/products"
	"app/handlers/profile"
	"app/handlers/promotions"
	"app/handlers/purchases"
	"app/handlers/reports"
	"app/handlers/roles"
	"app/handlers/sales"
	"app/handlers/salesreturns"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/shifts"
	"app/handlers/suppliers"
	"app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", passwords.SendResetLink).Name("password.email")
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword).Name("password.update")
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", dashboard.Show).Name("dashboard")
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/profile", profile.Show).Name("profile.show")
		route.Put("/profile", profile.Update).Name("profile.update")
		route.Post("/profile/sessions/end-others", sessions.DestroyOthers).Name("profile.sessions.destroy-others")
		route.Post("/outlet", outlets.SwitchActive).Name("outlet.switch")
		route.Get("/outlets", outlets.Index).Name("outlets.index")
		route.Post("/outlets", outlets.Store).Name("outlets.store")
		route.Put("/outlets/{outlet}", outlets.Update).Name("outlets.update")
		route.Get("/users", users.Index).Name("users.index")
		route.Post("/users", users.Store).Name("users.store")
		route.Put("/users/{user}", users.Update).Name("users.update")
		route.Get("/roles", roles.Index).Name("roles.index")
		route.Post("/roles", roles.Store).Name("roles.store")
		route.Put("/roles/{role}", roles.Update).Name("roles.update")
		route.Delete("/roles/{role}", roles.Destroy).Name("roles.destroy")
		route.Get("/settings", settings.Show).Name("settings.show")
		route.Put("/settings/business", settings.UpdateBusiness).Name("settings.business.update")
		route.Put("/settings/loyalty", settings.UpdateLoyalty).Name("settings.loyalty.update")
		route.Post("/settings/payment-methods", settings.StorePaymentMethod).Name("settings.payment-methods.store")
		route.Put("/settings/payment-methods/{method}", settings.UpdatePaymentMethod).Name("settings.payment-methods.update")
		route.Get("/customers", customers.Index).Name("customers.index")
		route.Get("/customers/{customer}/loyalty", customers.Loyalty).Name("customers.loyalty")
		route.Post("/customers", customers.Store).Name("customers.store")
		route.Put("/customers/{customer}", customers.Update).Name("customers.update")
		route.Delete("/customers/{customer}", customers.Archive).Name("customers.archive")
		route.Get("/categories", categories.Index).Name("categories.index")
		route.Get("/catalog/attributes", catalogattributes.Index).Name("catalog.attributes.index")
		route.Post("/brands", catalogattributes.StoreBrand).Name("brands.store")
		route.Put("/brands/{brand}", catalogattributes.UpdateBrand).Name("brands.update")
		route.Post("/units", catalogattributes.StoreUnit).Name("units.store")
		route.Put("/units/{unit}", catalogattributes.UpdateUnit).Name("units.update")
		route.Post("/categories", categories.Store).Name("categories.store")
		route.Put("/categories/{category}", categories.Update).Name("categories.update")
		route.Delete("/categories/{category}", categories.Archive).Name("categories.archive")
		route.Get("/products", products.Index).Name("products.index")
		route.Get("/products/{product}/prices", products.Prices).Name("products.prices")
		route.Get("/products/{product}/label", products.Label).Name("products.label")
		route.Get("/products/export", products.Export).Name("products.export")
		route.Post("/products/import", products.Import).Name("products.import")
		route.Post("/products", products.Store).Name("products.store")
		route.Put("/products/{product}", products.Update).Name("products.update")
		route.Delete("/products/{product}", products.Archive).Name("products.archive")
		route.Get("/pos", pos.Show).Name("pos.index")
		route.Post("/pos/holds", pos.Hold).Name("pos.holds.store")
		route.Post("/pos/holds/{hold}/resume", pos.Resume).Name("pos.holds.resume")
		route.Delete("/pos/holds/{hold}", pos.Discard).Name("pos.holds.destroy")
		route.Post("/pos/checkout", pos.Checkout).Name("pos.checkout")
		route.Get("/sales", sales.Index).Name("sales.index")
		route.Post("/sales/{sale}/void", sales.Void).Name("sales.void")
		route.Get("/reports/sales", reports.Sales).Name("reports.sales")
		route.Get("/reports/inventory", reports.Inventory).Name("reports.inventory")
		route.Get("/reports/purchases", reports.Purchases).Name("reports.purchases")
		route.Get("/reports/financial", reports.Financial).Name("reports.financial")
		route.Get("/promotions", promotions.Index).Name("promotions.index")
		route.Post("/promotions", promotions.Store).Name("promotions.store")
		route.Put("/promotions/{promotion}", promotions.Update).Name("promotions.update")
		route.Get("/sales/{sale}/returns/create", salesreturns.Create).Name("sales.returns.create")
		route.Post("/sales/{sale}/returns", salesreturns.Store).Name("sales.returns.store")
		route.Get("/sales/{sale}/receipt", sales.Receipt).Name("sales.receipt")
		route.Get("/shifts", shifts.Index).Name("shifts.index")
		route.Get("/cash-registers", cashregisters.Index).Name("cash-registers.index")
		route.Post("/cash-registers", cashregisters.Store).Name("cash-registers.store")
		route.Put("/cash-registers/{register}", cashregisters.Update).Name("cash-registers.update")
		route.Post("/shifts", shifts.Open).Name("shifts.open")
		route.Post("/shifts/movements", shifts.Movement).Name("shifts.movement")
		route.Post("/shifts/close", shifts.Close).Name("shifts.close")
		route.Get("/expenses", expenses.Index).Name("expenses.index")
		route.Post("/expenses", expenses.Store).Name("expenses.store")
		route.Post("/expenses/{expense}/approve", expenses.Approve).Name("expenses.approve")
		route.Post("/expenses/{expense}/reject", expenses.Reject).Name("expenses.reject")
		route.Get("/inventory", inventory.Index).Name("inventory.index")
		route.Post("/inventory/movements", inventory.Store).Name("inventory.movements.store")
		route.Post("/inventory/transfers", inventory.Transfer).Name("inventory.transfers.store")
		route.Post("/inventory/opnames", inventory.Opname).Name("inventory.opnames.store")
		route.Get("/suppliers", suppliers.Index).Name("suppliers.index")
		route.Post("/suppliers", suppliers.Store).Name("suppliers.store")
		route.Put("/suppliers/{supplier}", suppliers.Update).Name("suppliers.update")
		route.Delete("/suppliers/{supplier}", suppliers.Archive).Name("suppliers.archive")
		route.Get("/purchases", purchases.Index).Name("purchases.index")
		route.Post("/purchases", purchases.Store).Name("purchases.store")
		route.Get("/purchases/{order}", purchases.Show).Name("purchases.show")
		route.Post("/purchases/{order}/receive", purchases.Receive).Name("purchases.receive")
		route.Post("/purchases/{order}/returns", purchases.Return).Name("purchases.returns.store")
		route.Post("/purchases/{order}/payments", purchases.Pay).Name("purchases.pay")
		route.Post("/purchases/{order}/cancel", purchases.Cancel).Name("purchases.cancel")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
