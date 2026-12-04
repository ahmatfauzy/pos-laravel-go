package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestOwnerCreatesOutletScopedCashierWithoutDefaultPassword(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	owner := models.User{Name: "Owner", Email: "users-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &owner); err != nil {
		t.Fatal(err)
	}
	ownerRole, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis User"}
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
	client.Get("/users").AssertInertia("Users/Index")
	client.PostJSON("/users", map[string]any{
		"name": "Kasir Satu", "email": "cashier-one@example.com", "password": "first-login-password-2026",
		"role_slug": "cashier", "outlet_ids": []int64{outlet.ID}, "is_active": true,
	}).AssertRedirect("/users")
	cashier, err := model.Query[models.User]().WhereEq("email", "cashier-one@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("first-login-password-2026", cashier.Password) {
		t.Fatal("new user's password was not securely stored")
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "cashier").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := db.Table("user_roles").WhereEq("user_id", cashier.ID).WhereEq("role_id", role.ID).WhereEq("outlet_id", outlet.ID).Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !assigned {
		t.Fatal("cashier role should be scoped to the selected outlet")
	}
	assignments, err := db.Table("user_roles").WhereEq("user_id", cashier.ID).Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if assignments != 1 {
		t.Fatalf("created %d role assignments for cashier, want one outlet-scoped role", assignments)
	}
}
