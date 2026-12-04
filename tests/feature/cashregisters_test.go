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

func TestOwnerManagesOutletRegistersAndCannotDisableOneWithAnOpenShift(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "register-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko Register"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	outlet := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Utama", IsActive: true}
	otherOutlet := models.Outlet{BusinessID: business.ID, Code: "OTHER", Name: "Cabang", IsActive: true}
	for _, row := range []*models.Outlet{&outlet, &otherOutlet} {
		if err := model.Create(client.Context(), row); err != nil {
			t.Fatal(err)
		}
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	register := models.CashRegister{OutletID: otherOutlet.ID, Name: "Kasir cabang", IsActive: true}
	if err := model.Create(client.Context(), &register); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/outlet", map[string]any{"outlet_id": outlet.ID})
	client.Get("/cash-registers").AssertInertia("CashRegisters/Index").AssertProp("registers", []any{})
	client.PostJSON("/cash-registers", map[string]any{"name": "Kasir depan"}).AssertRedirect("/cash-registers")
	mainRegister, err := db.Table("cash_registers").WhereEq("outlet_id", outlet.ID).WhereEq("name", "Kasir depan").First[models.CashRegister](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/cash-registers", map[string]any{"name": "Kasir depan"}).AssertStatus(422)
	client.PutJSON("/cash-registers/"+strconv.FormatInt(register.ID, 10), map[string]any{"name": "Diubah", "is_active": false}).AssertStatus(404)
	client.PostJSON("/shifts", map[string]any{"cash_register_id": mainRegister.ID, "opening_cash": 200_000}).AssertRedirect("/pos")
	client.PutJSON("/cash-registers/"+strconv.FormatInt(mainRegister.ID, 10), map[string]any{"name": "Kasir depan", "is_active": false}).AssertStatus(422)
	stillActive, err := model.Find[models.CashRegister](client.Context(), mainRegister.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !stillActive.IsActive {
		t.Fatal("register with an open shift was deactivated")
	}
	client.PostJSON("/shifts/close", map[string]any{"actual_cash": 200_000}).AssertRedirect("/shifts")
	client.PutJSON("/cash-registers/"+strconv.FormatInt(mainRegister.ID, 10), map[string]any{"name": "Kasir depan", "is_active": false}).AssertRedirect("/cash-registers")
	client.Get("/cash-registers").AssertInertia("CashRegisters/Index").AssertProp("registers.0.is_active", false)
	client.PutJSON("/cash-registers/"+strconv.FormatInt(mainRegister.ID, 10), map[string]any{"name": "Kasir depan", "is_active": true}).AssertRedirect("/cash-registers")
	reactivated, err := model.Find[models.CashRegister](client.Context(), mainRegister.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reactivated.IsActive {
		t.Fatal("inactive register was not reactivated")
	}
}
