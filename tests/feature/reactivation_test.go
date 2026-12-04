package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestInactiveMasterDataRemainsVisibleAndCanBeReactivated(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	owner := models.User{Name: "Owner", Email: "reactivation-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &owner); err != nil {
		t.Fatal(err)
	}
	ownerRole, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	cashierRole, err := model.Query[models.Role]().WhereEq("slug", "cashier").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Reactivation"}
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
	client.From("/login").Post("/login", url.Values{"email": {owner.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")

	product := models.Product{BusinessID: business.ID, Name: "Arsip Teh", SKU: "ARSIP-TEH", StockTracked: false, IsActive: false}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	client.Get("/products").AssertInertia("Products/Index").AssertProp("products.data.0.is_active", false)
	client.PutJSON("/products/"+strconv.FormatInt(product.ID, 10), map[string]any{
		"name": product.Name, "sku": product.SKU, "cost_price": 0, "selling_price": 0,
		"minimum_stock": "0", "stock_quantity": "0", "stock_tracked": false, "is_active": true,
	}).AssertRedirect("/products")
	activeProduct, err := model.Find[models.Product](client.Context(), product.ID)
	if err != nil || !activeProduct.IsActive {
		t.Fatalf("inactive product was not editable/reactivatable: active=%t err=%v", activeProduct.IsActive, err)
	}

	supplier := models.Supplier{BusinessID: business.ID, Name: "Arsip Supplier", IsActive: false}
	if err := model.Create(client.Context(), &supplier); err != nil {
		t.Fatal(err)
	}
	client.Get("/suppliers").AssertInertia("Suppliers/Index").AssertProp("suppliers.data.0.is_active", false)
	client.PutJSON("/suppliers/"+strconv.FormatInt(supplier.ID, 10), map[string]any{
		"name": supplier.Name, "is_active": true,
	}).AssertRedirect("/suppliers")
	activeSupplier, err := model.Find[models.Supplier](client.Context(), supplier.ID)
	if err != nil || !activeSupplier.IsActive {
		t.Fatalf("inactive supplier was not editable/reactivatable: active=%t err=%v", activeSupplier.IsActive, err)
	}

	customer := models.Customer{BusinessID: business.ID, Name: "Arsip Pelanggan", IsActive: false}
	if err := model.Create(client.Context(), &customer); err != nil {
		t.Fatal(err)
	}
	client.Get("/customers").AssertInertia("Customers/Index").AssertProp("customers.data.0.is_active", false)
	client.PutJSON("/customers/"+strconv.FormatInt(customer.ID, 10), map[string]any{
		"name": customer.Name, "is_active": true,
	}).AssertRedirect("/customers")
	activeCustomer, err := model.Find[models.Customer](client.Context(), customer.ID)
	if err != nil || !activeCustomer.IsActive {
		t.Fatalf("inactive customer was not editable/reactivatable: active=%t err=%v", activeCustomer.IsActive, err)
	}

	staffPassword, err := hash.Make(client.Context(), "first-login-password-2026")
	if err != nil {
		t.Fatal(err)
	}
	staff := models.User{Name: "Arsip Kasir", Email: "reactivation-cashier@example.com", Password: staffPassword, IsActive: false}
	if err := model.Create(client.Context(), &staff); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: staff.ID, RoleID: cashierRole.ID, OutletID: &outlet.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: staff.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	client.Get("/users").AssertInertia("Users/Index").AssertProp("users.data.0.is_active", false)
	client.PutJSON("/users/"+strconv.FormatInt(staff.ID, 10), map[string]any{
		"name": staff.Name, "email": staff.Email, "password": "", "role_slug": "cashier",
		"outlet_ids": []int64{outlet.ID}, "is_active": true,
	}).AssertRedirect("/users")
	activeStaff, err := model.Find[models.User](client.Context(), staff.ID)
	if err != nil || !activeStaff.IsActive {
		t.Fatalf("inactive user was not editable/reactivatable: active=%t err=%v", activeStaff.IsActive, err)
	}
}
