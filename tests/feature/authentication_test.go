package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertInertia("Auth/Login")
}

func TestActiveUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Pemilik", Email: "owner@example.com", Password: password, IsActive: true}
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

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"correct-horse-battery"},
	}).AssertRedirect("/")

	client.Get("/").AssertInertia("Dashboard/Index")
	client.Post("/logout", nil).AssertRedirect("/login")
	client.Get("/").AssertInertia("Auth/Login")
}

func TestInactiveUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Nonaktif", Email: "inactive@example.com", Password: password, IsActive: false}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.From("/login").Post("/login", url.Values{
		"email":    {user.Email},
		"password": {"correct-horse-battery"},
	}).AssertRedirect("/login")
	client.Get("/").AssertInertia("Auth/Login")
}

func TestAuthenticatedUserCanUpdateProfileAndPassword(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Kasir", Email: "profile@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.Get("/profile").AssertInertia("Profile/Index")
	client.PutJSON("/profile", map[string]any{
		"name": "Kasir Baru", "email": "profile-new@example.com", "current_password": "correct-horse-battery",
		"new_password": "a-stronger-password-2026", "confirm_password": "a-stronger-password-2026",
	}).AssertRedirect("/profile")
	updated, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Kasir Baru" || updated.Email != "profile-new@example.com" || !hash.Check("a-stronger-password-2026", updated.Password) {
		t.Fatal("profile or password was not updated")
	}
}
