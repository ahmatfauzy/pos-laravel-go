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

func TestOwnersCanManageCustomersWithoutEditingLoyaltyBalance(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "customer-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Utama", IsActive: true}
	if err := model.Create(client.Context(), &outlet); err != nil {
		t.Fatal(err)
	}
	assignment := models.UserRole{UserID: user.ID, RoleID: role.ID}
	if err := model.Create(client.Context(), &assignment); err != nil {
		t.Fatal(err)
	}
	membership := models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}
	if err := model.Create(client.Context(), &membership); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/customers", map[string]any{"name": "Ayu", "phone": "081200000000", "membership_number": "M-001"}).AssertRedirect("/customers")
	customer, err := model.Query[models.Customer]().WhereEq("business_id", business.ID).WhereEq("phone", "081200000000").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if customer.LoyaltyPoints != 0 || !customer.IsActive {
		t.Fatalf("unexpected initial customer state: points=%d active=%t", customer.LoyaltyPoints, customer.IsActive)
	}
	client.PutJSON("/customers/"+strconv.FormatInt(customer.ID, 10), map[string]any{"name": "Ayu Lestari", "phone": "081200000000", "membership_number": "M-001", "is_active": true}).AssertRedirect("/customers")
	updated, err := model.Find[models.Customer](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Ayu Lestari" || updated.LoyaltyPoints != 0 {
		t.Fatalf("customer update changed unexpected fields: name=%q points=%d", updated.Name, updated.LoyaltyPoints)
	}
	client.Get("/customers").AssertInertia("Customers/Index").AssertProp("customers.data.0.segment", "prospect")
	client.Delete("/customers/" + strconv.FormatInt(customer.ID, 10)).AssertRedirect("/customers")
	archived, err := model.Find[models.Customer](client.Context(), customer.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.IsActive {
		t.Fatal("customer should be archived without deleting transaction history")
	}
}

func TestOwnersCanManageProductCategories(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "category-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko"}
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
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/categories", map[string]any{"name": "Minuman"}).AssertRedirect("/categories")
	category, err := model.Query[models.Category]().WhereEq("business_id", business.ID).WhereEq("name", "Minuman").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PutJSON("/categories/"+strconv.FormatInt(category.ID, 10), map[string]any{"name": "Minuman dingin", "is_active": true}).AssertRedirect("/categories")
	updated, err := model.Find[models.Category](client.Context(), category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Minuman dingin" {
		t.Fatalf("category name is %q, want updated value", updated.Name)
	}
	client.Delete("/categories/" + strconv.FormatInt(category.ID, 10)).AssertRedirect("/categories")
	archived, err := model.Find[models.Category](client.Context(), category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if archived.IsActive {
		t.Fatal("category should be archived without deleting referenced products")
	}
	client.PutJSON("/categories/"+strconv.FormatInt(category.ID, 10), map[string]any{"name": "Minuman dingin", "is_active": true}).AssertRedirect("/categories")
	reactivated, err := model.Find[models.Category](client.Context(), category.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reactivated.IsActive {
		t.Fatal("category should be reactivatable from its edit sheet")
	}
}
