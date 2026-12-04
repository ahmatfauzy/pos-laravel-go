package feature_test

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/tests"
)

func TestOwnerCanCreateAndUpdateOutletsWithoutRemovingFinalActiveOutlet(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Owner", Email: "outlet-owner@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "owner").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Toko Outlet"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	main := models.Outlet{BusinessID: business.ID, Code: "MAIN", Name: "Utama", IsActive: true}
	if err := model.Create(client.Context(), &main); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: main.ID}); err != nil {
		t.Fatal(err)
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.Get("/outlets").AssertInertia("Outlets/Index")
	client.PutJSON("/outlets/"+strconv.FormatInt(main.ID, 10), map[string]any{"code": "MAIN", "name": "Utama", "is_active": false}).
		AssertStatus(http.StatusUnprocessableEntity).
		AssertJSON(map[string]any{"errors": map[string]any{"is_active": []string{"Bisnis harus memiliki minimal satu outlet aktif."}}})
	updated, err := model.Find[models.Outlet](client.Context(), main.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.IsActive {
		t.Fatal("the final active outlet must not be deactivated")
	}
	client.PostJSON("/outlets", map[string]any{"code": "NORTH", "name": "Cabang Utara", "phone": "0215550101", "address": "Jl. Utara"}).AssertRedirect("/outlets")
	branch, err := model.Query[models.Outlet]().WhereEq("business_id", business.ID).WhereEq("code", "NORTH").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	assigned, err := db.Table("user_outlets").WhereEq("user_id", user.ID).WhereEq("outlet_id", branch.ID).Exists(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !assigned {
		t.Fatal("creator should have access to the new outlet")
	}
	client.PutJSON("/outlets/"+strconv.FormatInt(branch.ID, 10), map[string]any{"code": "NORTH", "name": "Cabang Utara Baru", "phone": "0215550102", "address": "Jl. Utara", "is_active": true}).AssertRedirect("/outlets")
	updated, err = model.Find[models.Outlet](client.Context(), branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Cabang Utara Baru" {
		t.Fatalf("updated outlet name is %q", updated.Name)
	}
	client.PutJSON("/outlets/"+strconv.FormatInt(branch.ID, 10), map[string]any{"code": "NORTH", "name": "Cabang Utara Baru", "phone": "0215550102", "address": "Jl. Utara", "is_active": false}).AssertRedirect("/outlets")
	client.Get("/outlets").AssertInertia("Outlets/Index").AssertProp("outlets.0.id", branch.ID).AssertProp("outlets.0.is_active", false)
	client.PutJSON("/outlets/"+strconv.FormatInt(branch.ID, 10), map[string]any{"code": "NORTH", "name": "Cabang Utara Baru", "phone": "0215550102", "address": "Jl. Utara", "is_active": true}).AssertRedirect("/outlets")
	updated, err = model.Find[models.Outlet](client.Context(), branch.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !updated.IsActive {
		t.Fatal("an inactive outlet should remain visible and be reactivatable")
	}
}

func TestOutletScopedUserCannotSwitchToUnassignedOutlet(t *testing.T) {
	client := tests.New(t)
	password, err := hash.Make(client.Context(), "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	user := models.User{Name: "Manager", Email: "outlet-scope@example.com", Password: password, IsActive: true}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	role, err := model.Query[models.Role]().WhereEq("slug", "manager").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	business := models.Business{Name: "Bisnis Outlet Terbatas"}
	if err := model.Create(client.Context(), &business); err != nil {
		t.Fatal(err)
	}
	source := models.Outlet{BusinessID: business.ID, Code: "SCOPE-A", Name: "Outlet A", IsActive: true}
	destination := models.Outlet{BusinessID: business.ID, Code: "SCOPE-B", Name: "Outlet B", IsActive: true}
	for _, outlet := range []*models.Outlet{&source, &destination} {
		if err := model.Create(client.Context(), outlet); err != nil {
			t.Fatal(err)
		}
	}
	scopedOutletID := source.ID
	if err := model.Create(client.Context(), &models.UserRole{UserID: user.ID, RoleID: role.ID, OutletID: &scopedOutletID}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.UserOutlet{UserID: user.ID, OutletID: source.ID}); err != nil {
		t.Fatal(err)
	}
	canViewReports, err := models.HasPermissionAtOutlet(client.Context(), user.ID, source.ID, "reports.view")
	if err != nil || !canViewReports {
		t.Fatalf("manager has permission for the assigned outlet: allowed=%t error=%v", canViewReports, err)
	}
	product := models.Product{BusinessID: business.ID, Name: "Produk Outlet", SKU: "SCOPE-01", StockTracked: true, IsActive: true}
	if err := model.Create(client.Context(), &product); err != nil {
		t.Fatal(err)
	}
	for _, inventory := range []models.Inventory{
		{ProductID: product.ID, OutletID: source.ID, Quantity: numeric.FromInt(2)},
		{ProductID: product.ID, OutletID: destination.ID, Quantity: numeric.FromInt(99)},
	} {
		if err := model.Create(client.Context(), &inventory); err != nil {
			t.Fatal(err)
		}
	}
	for _, outlet := range []models.Outlet{source, destination} {
		register := models.CashRegister{OutletID: outlet.ID, Name: "Kasir " + outlet.Code, IsActive: true}
		if err := model.Create(client.Context(), &register); err != nil {
			t.Fatal(err)
		}
		shift := models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID, Status: "closed", OpenedAt: time.Now().UTC()}
		if err := model.Create(client.Context(), &shift); err != nil {
			t.Fatal(err)
		}
		total := int64(100)
		number, key := "SALE-"+outlet.Code, "sale-"+outlet.Code
		if outlet.ID == destination.ID {
			total = 9900
		}
		sale := models.Sale{BusinessID: business.ID, OutletID: outlet.ID, CashierID: user.ID, ShiftID: shift.ID,
			Number: number, IdempotencyKey: key, Status: "completed", Subtotal: total, Total: total, PaidTotal: total, SoldAt: time.Now().UTC()}
		if err := model.Create(client.Context(), &sale); err != nil {
			t.Fatal(err)
		}
	}
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"correct-horse-battery"}}).AssertRedirect("/")
	client.PostJSON("/outlet", map[string]any{"outlet_id": source.ID})
	client.Get("/sales").AssertInertia("Sales/Index")
	client.Get("/reports/sales").AssertInertia("Reports/Sales").AssertProp("summary.transactions", 1).AssertProp("summary.net_sales", 100)
	client.PostJSON("/outlet", map[string]any{"outlet_id": destination.ID}).AssertStatus(404)
}
