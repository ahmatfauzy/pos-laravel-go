package feature_test

import (
	"math"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestCashierShiftCloseReconcilesPhysicalCash(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "shift-reconcile@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko Shift"}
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
	register := models.CashRegister{OutletID: outlet.ID, Name: "Register utama", IsActive: true}
	if err := model.Create(client.Context(), &register); err != nil {
		t.Fatal(err)
	}
	selectedRegister := models.CashRegister{OutletID: outlet.ID, Name: "Kasir dua", IsActive: true}
	if err := model.Create(client.Context(), &selectedRegister); err != nil {
		t.Fatal(err)
	}

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.From("/shifts").PostJSON("/shifts", map[string]any{"cash_register_id": selectedRegister.ID, "opening_cash": 1_000_000}).AssertRedirect("/pos")
	shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).First[models.CashierShift](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if shift.CashRegisterID != selectedRegister.ID || shift.OpeningCash != 1_000_000 || shift.ExpectedCash != 1_000_000 || shift.Status != "open" {
		t.Fatalf("new shift is register=%d opening=%d expected=%d status=%s", shift.CashRegisterID, shift.OpeningCash, shift.ExpectedCash, shift.Status)
	}
	client.From("/shifts").PostJSON("/shifts", map[string]any{"cash_register_id": register.ID, "opening_cash": 100_000}).AssertStatus(422)
	client.From("/shifts").PostJSON("/shifts/movements", map[string]any{"kind": "in", "amount": 20_000, "reason": "Tambah uang kecil"}).AssertRedirect("/shifts")
	client.From("/shifts").PostJSON("/shifts/movements", map[string]any{"kind": "out", "amount": 100_000, "reason": "Belanja operasional"}).AssertRedirect("/shifts")
	client.From("/shifts").PostJSON("/shifts/movements", map[string]any{"kind": "out", "amount": 920_001, "reason": "Melebihi saldo"}).AssertStatus(422)
	shift, err = model.Find[models.CashierShift](client.Context(), shift.ID)
	if err != nil {
		t.Fatal(err)
	}
	if shift.ExpectedCash != 920_000 {
		t.Fatalf("expected cash after movements is %d, want 920000", shift.ExpectedCash)
	}
	client.From("/shifts").PostJSON("/shifts/close", map[string]any{"actual_cash": 915_000, "note": "Selisih lima ribu"}).AssertRedirect("/shifts")
	shift, err = model.Find[models.CashierShift](client.Context(), shift.ID)
	if err != nil {
		t.Fatal(err)
	}
	if shift.Status != "closed" || shift.ActualCash == nil || *shift.ActualCash != 915_000 || shift.CashDiscrepancy == nil || *shift.CashDiscrepancy != -5_000 || shift.ClosedAt == nil || shift.ClosingNote == nil || *shift.ClosingNote != "Selisih lima ribu" {
		t.Fatalf("closed shift reconciliation is %+v, want actual cash 915000 and discrepancy -5000", shift)
	}
	client.From("/shifts").PostJSON("/shifts/movements", map[string]any{"kind": "in", "amount": 1, "reason": "Sudah ditutup"}).AssertStatus(422)
	client.From("/shifts").PostJSON("/shifts/close", map[string]any{"actual_cash": 915_000}).AssertStatus(422)
	movementCount, err := db.Table("cash_movements").WhereEq("shift_id", shift.ID).Count(client.Context())
	if err != nil || movementCount != 2 {
		t.Fatalf("closed shift has %d cash movements (error: %v), want 2", movementCount, err)
	}
	client.From("/shifts").PostJSON("/shifts", map[string]any{"cash_register_id": selectedRegister.ID, "opening_cash": math.MaxInt64}).AssertRedirect("/pos")
	shift, err = db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").First[models.CashierShift](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.From("/shifts").PostJSON("/shifts/movements", map[string]any{"kind": "in", "amount": 1, "reason": "Cegah overflow"}).AssertStatus(422)
	shift, err = model.Find[models.CashierShift](client.Context(), shift.ID)
	if err != nil {
		t.Fatal(err)
	}
	if shift.ExpectedCash != math.MaxInt64 {
		t.Fatalf("expected cash overflowed to %d, want %d", shift.ExpectedCash, int64(math.MaxInt64))
	}
}
