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

func TestOwnerCanManageCustomRolePermissionsAndAssignRole(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	owner := models.User{Name: "Owner", Email: "roles-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &owner); err != nil {
		t.Fatal(err)
	}
	ownerRole, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Roles"}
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
	client.Get("/roles").AssertInertia("Roles/Index")

	viewCustomers, err := model.Query[models.Permission]().WhereEq("key", "customers.view").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	manageInventory, err := model.Query[models.Permission]().WhereEq("key", "inventory.manage").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/roles", map[string]any{
		"name": "Staf layanan", "slug": "staf-layanan", "description": "Akses pelanggan terbatas",
		"permission_ids": []int64{viewCustomers.ID},
	}).AssertRedirect("/roles")
	customRole, err := model.Query[models.Role]().WhereEq("slug", "staf-layanan").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if customRole.IsSystem {
		t.Fatal("custom role must not be marked as a system role")
	}
	if exists, err := db.Table("role_permissions").WhereEq("role_id", customRole.ID).WhereEq("permission_id", viewCustomers.ID).Exists(client.Context()); err != nil || !exists {
		t.Fatalf("customer permission was not assigned, exists=%t err=%v", exists, err)
	}

	client.PostJSON("/users", map[string]any{
		"name": "Staff Layanan", "email": "staff-layanan@example.com", "password": "first-login-password-2026",
		"role_slug": customRole.Slug, "outlet_ids": []int64{outlet.ID}, "is_active": true,
	}).AssertRedirect("/users")
	client.PostJSON("/users", map[string]any{
		"name": "Escalated Staff", "email": "escalated-staff@example.com", "password": "first-login-password-2026",
		"role_slug": "owner", "outlet_ids": []int64{outlet.ID}, "is_active": true,
	}).AssertStatus(422)
	staff, err := model.Query[models.User]().WhereEq("email", "staff-layanan@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if exists, err := db.Table("user_roles").WhereEq("user_id", staff.ID).WhereEq("role_id", customRole.ID).WhereEq("outlet_id", outlet.ID).Exists(client.Context()); err != nil || !exists {
		t.Fatalf("custom role was not assigned at outlet, exists=%t err=%v", exists, err)
	}

	path := "/roles/" + strconv.FormatInt(customRole.ID, 10)
	client.PutJSON(path, map[string]any{
		"name": customRole.Name, "slug": customRole.Slug, "description": "Akses stok terbatas",
		"permission_ids": []int64{manageInventory.ID},
	}).AssertRedirect("/roles")
	if exists, err := db.Table("role_permissions").WhereEq("role_id", customRole.ID).WhereEq("permission_id", viewCustomers.ID).Exists(client.Context()); err != nil || exists {
		t.Fatalf("stale customer permission remains on updated role, exists=%t err=%v", exists, err)
	}
	if exists, err := db.Table("role_permissions").WhereEq("role_id", customRole.ID).WhereEq("permission_id", manageInventory.ID).Exists(client.Context()); err != nil || !exists {
		t.Fatalf("updated inventory permission missing, exists=%t err=%v", exists, err)
	}

	client.DeleteJSON(path, nil).AssertStatus(422)
	client.PutJSON("/roles/"+strconv.FormatInt(ownerRole.ID, 10), map[string]any{
		"name": ownerRole.Name, "slug": ownerRole.Slug, "permission_ids": []int64{},
	}).AssertStatus(422)

	cashierPassword, err := hash.Make(client.Context(), "cashier-password-secure")
	if err != nil {
		t.Fatal(err)
	}
	cashier := models.User{Name: "Kasir", Email: "roles-cashier@example.com", Password: cashierPassword, IsActive: true}
	if err := model.Create(client.Context(), &cashier); err != nil {
		t.Fatal(err)
	}
	cashierRole, err := model.Query[models.Role]().WhereEq("slug", "cashier").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: cashier.ID, RoleID: cashierRole.ID, OutletID: &outlet.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: cashier.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	client.Post("/logout", nil).AssertRedirect("/login")
	client.From("/login").Post("/login", url.Values{"email": {cashier.Email}, "password": {"cashier-password-secure"}}).AssertRedirect("/")
	client.Get("/roles").AssertStatus(403)
}
