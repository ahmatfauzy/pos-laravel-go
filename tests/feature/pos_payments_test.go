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

func TestCheckoutRecordsSplitTenderAndCashOnlyInShiftBalance(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Kasir", Email: "split-payment@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko Split"}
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
	electronic := models.PaymentMethod{BusinessID: business.ID, Code: "qris", Name: "QRIS", Kind: "manual", IsActive: true}
	for _, method := range []*models.PaymentMethod{&cash, &electronic} {
		if err := model.Create(client.Context(), method); err != nil {
			t.Fatal(err)
		}
	}
	product := models.Product{BusinessID: business.ID, Name: "Air Mineral", SKU: "AIR-01", SellingPrice: 2000, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/outlet", map[string]any{"outlet_id": outlet.ID})
	client.PostJSON("/shifts", map[string]any{"opening_cash": 10000}).AssertRedirect("/pos")
	response := client.PostJSON("/pos/checkout", map[string]any{
		"idempotency_key": "split-payment-checkout-01",
		"items":           []map[string]any{{"product_id": product.ID, "quantity": "1"}},
		"payments": []map[string]any{
			{"payment_method_id": cash.ID, "amount": 500},
			{"payment_method_id": electronic.ID, "amount": 1500, "reference": "QR-REF-001"},
		},
	})

	sale, err := model.Query[models.Sale]().WhereEq("idempotency_key", "split-payment-checkout-01").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertRedirect(fmt.Sprintf("/sales/%d/receipt", sale.ID))
	if sale.Total != 2000 || sale.PaidTotal != 2000 || sale.ChangeTotal != 0 {
		t.Fatalf("split tender sale is total=%d paid=%d change=%d, want 2000/2000/0", sale.Total, sale.PaidTotal, sale.ChangeTotal)
	}
	payments, err := db.Table("sale_payments").WhereEq("sale_id", sale.ID).OrderBy("id").Get[models.SalePayment](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(payments) != 2 || payments[0].Amount != 500 || payments[0].RecordedAs != "cash" || payments[1].Amount != 1500 || payments[1].RecordedAs != "manual" || payments[1].Reference == nil || *payments[1].Reference != "QR-REF-001" {
		t.Fatalf("split tender rows are %+v, want cash 500 and recorded QRIS 1500", payments)
	}
	shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).First[models.CashierShift](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shift.ExpectedCash != 10500 {
		t.Fatalf("expected cash is %d, want opening balance plus cash tender (10500)", shift.ExpectedCash)
	}
}
