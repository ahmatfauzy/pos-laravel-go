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

func TestApprovedCashExpenseUpdatesShiftAndCreatesCashMovement(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "expense-owner@example.com", Password: password, IsActive: true}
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
	register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir 1", IsActive: true}
	if err := model.Create(client.Context(), &register); err != nil {
		t.Fatal(err)
	}
	shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID, OpeningCash: 500000, ExpectedCash: 500000, Status: "open"}
	if err := model.Create(client.Context(), &shift); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/expenses", map[string]any{"category": "Perlengkapan", "description": "Kantong belanja", "amount": 75000, "payment_kind": "cash"}).AssertRedirect("/expenses")
	expense, err := model.Query[models.Expense]().WhereEq("outlet_id", outlet.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/expenses/"+strconv.FormatInt(expense.ID, 10)+"/approve", map[string]any{"note": "Struk sudah diperiksa"}).AssertRedirect("/expenses")
	client.PostJSON("/expenses/"+strconv.FormatInt(expense.ID, 10)+"/approve", map[string]any{"note": "Permintaan duplikat"}).AssertStatus(422)
	updatedShift, err := model.Find[models.CashierShift](client.Context(), shift.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedShift.ExpectedCash != 425000 {
		t.Fatalf("expected shift cash 425000, got %d", updatedShift.ExpectedCash)
	}
	client.AssertDatabaseHas("cash_movements", db.Values{"shift_id": shift.ID, "kind": "out", "amount": 75000})
	client.AssertDatabaseHas("expenses", db.Values{"id": expense.ID, "status": "approved", "approved_by": user.ID})
	client.Get("/reports/sales").AssertInertia("Reports/Sales").
		AssertProp("summary.approved_expenses", 75000).
		AssertProp("summary.estimated_operating_profit", -75000)
	client.Get("/reports/financial").AssertInertia("Reports/Financial").
		AssertProp("summary.expense_outflow", 75000).
		AssertProp("summary.net_movement", -75000)

	client.PostJSON("/expenses", map[string]any{"category": "Peralatan", "description": "Mesin kasir", "amount": 500000, "payment_kind": "cash"}).AssertRedirect("/expenses")
	secondExpense, err := db.Table("expenses").WhereEq("outlet_id", outlet.ID).WhereEq("description", "Mesin kasir").First[models.Expense](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/expenses/"+strconv.FormatInt(secondExpense.ID, 10)+"/approve", map[string]any{"note": "Saldo tidak cukup"}).AssertStatus(422)
	secondExpense, err = model.Find[models.Expense](client.Context(), secondExpense.ID)
	if err != nil {
		t.Fatal(err)
	}
	updatedShift, err = model.Find[models.CashierShift](client.Context(), shift.ID)
	if err != nil {
		t.Fatal(err)
	}
	if secondExpense.Status != "pending" || updatedShift.ExpectedCash != 425000 {
		t.Fatalf("failed cash approval changed expense to %s or shift cash to %d", secondExpense.Status, updatedShift.ExpectedCash)
	}
	if movementCount, err := db.Table("cash_movements").WhereEq("shift_id", shift.ID).Count(client.Context()); err != nil || movementCount != 1 {
		t.Fatalf("failed cash approval left %d cash movements (error: %v), want the original 1", movementCount, err)
	}
}

func TestCashierCannotApproveOperationalExpense(t *testing.T) {
	client := tests.New(t)
	cashier := models.User{Name: "Cashier", Email: "expense-cashier@example.com", Password: "unused", IsActive: true}
	if err := model.Create(client.Context(), &cashier); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "cashier").First(client.Context())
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
	if err := model.Create(client.Context(), &models.UserRole{UserID: cashier.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: cashier.ID, OutletID: outlet.ID}); err != nil {
		t.Fatal(err)
	}
	expense := models.Expense{BusinessID: business.ID, OutletID: outlet.ID, CreatedBy: cashier.ID, Category: "Perlengkapan", Description: "Kertas struk", Amount: 10000, PaymentKind: "manual", Status: "pending"}
	if err := model.Create(client.Context(), &expense); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&cashier).PostJSON("/expenses/"+strconv.FormatInt(expense.ID, 10)+"/approve", map[string]any{"note": "Disetujui"}).AssertStatus(403)
	client.AssertDatabaseHas("expenses", db.Values{"id": expense.ID, "status": "pending"})
}
