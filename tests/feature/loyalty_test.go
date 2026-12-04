package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestCheckoutEarnsRedeemsAndReversesLoyaltyPoints(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "loyalty-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko Poin"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Utama", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir 1", IsActive: true}
	if err := model.Create(client.Context(), &register); err != nil {
		t.Fatal(err)
	}
	cash := models.PaymentMethod{BusinessID: business.ID, Code: "cash", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(client.Context(), &cash); err != nil {
		t.Fatal(err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Belanja", SKU: "BELANJA-01", SellingPrice: 30000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	customer := models.Customer{BusinessID: business.ID, Name: "Member", IsActive: true}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}
	loyalty := models.LoyaltySettings{BusinessID: business.ID, IsEnabled: true, EarnAmount: 1000, PointValue: 100}
	if err := model.Create(client.Context(), &loyalty); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/shifts", map[string]any{"opening_cash": 10000}).AssertRedirect("/pos")

	checkout := func(key string, paymentAmount, redeemed int64) *models.Sale {
		t.Helper()
		response := client.PostJSON("/pos/checkout", map[string]any{
			"idempotency_key":         key,
			"items":                   []map[string]any{{"product_id": product.ID, "quantity": "1"}},
			"payments":                []map[string]any{{"payment_method_id": cash.ID, "amount": paymentAmount}},
			"customer_id":             customer.ID,
			"loyalty_points_redeemed": redeemed,
		})
		sale, err := model.Query[models.Sale]().WhereEq("idempotency_key", key).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		response.AssertRedirect(fmt.Sprintf("/sales/%d/receipt", sale.ID))
		return &sale
	}

	first := checkout("loyalty-checkout-0001", 30000, 0)
	if first.LoyaltyPointsEarned != 30 || first.Total != 30000 {
		t.Fatalf("first sale earned %d points and total %d, want 30 and 30000", first.LoyaltyPointsEarned, first.Total)
	}
	rejectRedemption := func(key string, redeemed int64) {
		t.Helper()
		client.PostJSON("/pos/checkout", map[string]any{
			"idempotency_key":         key,
			"items":                   []map[string]any{{"product_id": product.ID, "quantity": "1"}},
			"payments":                []map[string]any{{"payment_method_id": cash.ID, "amount": 30000}},
			"customer_id":             customer.ID,
			"loyalty_points_redeemed": redeemed,
		}).AssertStatus(422)
	}
	rejectRedemption("loyalty-insufficient-0001", 31)
	loyalty.IsEnabled = false
	if err := model.Save(client.Context(), &loyalty); err != nil {
		t.Fatal(err)
	}
	rejectRedemption("loyalty-disabled-0001", 1)
	loyalty.IsEnabled, loyalty.PointValue = true, 30000
	if err := model.Save(client.Context(), &loyalty); err != nil {
		t.Fatal(err)
	}
	rejectRedemption("loyalty-boundary-0001", 1)
	loyalty.PointValue = 100
	if err := model.Save(client.Context(), &loyalty); err != nil {
		t.Fatal(err)
	}
	saleCount, err := db.Table("sales").WhereEq("business_id", business.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if saleCount != 1 {
		t.Fatalf("created %d sales after rejected loyalty redemptions, want 1", saleCount)
	}
	second := checkout("loyalty-checkout-0002", 29900, 1)
	if second.LoyaltyPointsRedeemed != 1 || second.LoyaltyDiscountTotal != 100 || second.LoyaltyPointsEarned != 29 || second.Total != 29900 {
		t.Fatalf("second sale loyalty snapshot is %+v, want 1 redeemed, 100 discount, 29 earned and 29900 total", second)
	}
	current, err := model.Find[models.Customer](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.LoyaltyPoints != 58 {
		t.Fatalf("customer has %d points after two sales, want 58", current.LoyaltyPoints)
	}
	client.Get(fmt.Sprintf("/customers/%d/loyalty", customer.ID)).AssertInertia("Customers/Loyalty").
		AssertProp("transactions.total", 3)
	client.Get("/customers").AssertInertia("Customers/Index").AssertProp("customers.data.0.segment", "returning")

	client.PostJSON(fmt.Sprintf("/sales/%d/void", first.ID), map[string]any{
		"reason": "Transaksi salah input", "payment_method_id": cash.ID,
	}).AssertRedirect(fmt.Sprintf("/sales/%d/receipt", first.ID))
	current, err = model.Find[models.Customer](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if current.LoyaltyPoints != 28 {
		t.Fatalf("customer has %d points after void, want 28", current.LoyaltyPoints)
	}
	client.Get("/customers").AssertInertia("Customers/Index").AssertProp("customers.data.0.segment", "new")
}
