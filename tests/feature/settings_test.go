package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestOwnerCanUpdateBusinessSettingsAndReactivatePaymentMethods(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	owner := models.User{Name: "Owner", Email: "settings-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &owner); err != nil {
		t.Fatal(err)
	}
	ownerRole, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Settings"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Utama", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: owner.ID, RoleID: ownerRole.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: owner.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	cash := models.PaymentMethod{BusinessID: business.ID, Code: "tunai", Name: "Tunai", Kind: "cash", IsActive: true}
	if err := model.Create(client.Context(), &cash); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {owner.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.Get("/settings").AssertInertia("Settings/Index").AssertProp("business.name", business.Name)

	client.PutJSON("/settings/business", map[string]any{"name": "Toko Baru", "tax_enabled": true, "tax_rate": "11"}).AssertRedirect("/settings")
	updatedBusiness, err := model.Find[models.Business](client.Context(), business.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedBusiness.Name != "Toko Baru" || !updatedBusiness.TaxEnabled || updatedBusiness.TaxRate.String() != "11.00" {
		t.Fatalf("business settings were not saved: %+v", updatedBusiness)
	}
	client.Get("/pos").AssertInertia("POS/Index").AssertProp("taxEnabled", true).AssertProp("taxRate", "11.00")

	client.PostJSON("/settings/payment-methods", map[string]any{"name": "QRIS", "is_active": true}).AssertRedirect("/settings")
	qris, err := model.Query[models.PaymentMethod]().WhereEq("business_id", business.ID).WhereEq("code", "qris").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := "/settings/payment-methods/" + strconv.FormatInt(qris.ID, 10)
	client.PutJSON(path, map[string]any{"name": "QRIS Toko", "is_active": false}).AssertRedirect("/settings")
	client.Get("/settings").AssertInertia("Settings/Index").AssertProp("paymentMethods.0.name", "QRIS Toko").AssertProp("paymentMethods.0.is_active", false)
	if exists, err := db.Table("payment_methods").WhereEq("id", qris.ID).Exists(client.Context()); err != nil || !exists {
		t.Fatalf("inactive method should remain for historical payment records, exists=%t err=%v", exists, err)
	}
	client.PutJSON(path, map[string]any{"name": "QRIS Toko", "is_active": true}).AssertRedirect("/settings")
	client.Get("/pos").AssertInertia("POS/Index").AssertProp("paymentMethods.1.name", "QRIS Toko")

	client.PutJSON(path, map[string]any{"name": "QRIS Toko", "is_active": false}).AssertRedirect("/settings")
	client.PutJSON("/settings/payment-methods/"+strconv.FormatInt(cash.ID, 10), map[string]any{"name": "Tunai", "is_active": false})
	stillActive, err := model.Find[models.PaymentMethod](client.Context(), cash.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stillActive.IsActive {
		t.Fatal("the last active payment method must not be deactivated")
	}
	client.PutJSON("/settings/business", map[string]any{"name": "Toko Baru", "tax_enabled": true, "tax_rate": "100.001"})
	unchangedBusiness, err := model.Find[models.Business](client.Context(), business.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchangedBusiness.TaxRate.String() != "11.00" {
		t.Fatalf("tax rates with more than two decimal places must be rejected, got %s", unchangedBusiness.TaxRate.String())
	}
}
