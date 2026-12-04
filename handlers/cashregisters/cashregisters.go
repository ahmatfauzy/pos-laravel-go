package cashregisters

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Name     string `json:"name"`
	IsActive *bool  `json:"is_active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(120)))
}

type RegisterView struct {
	models.CashRegister
	HasOpenShift bool `json:"has_open_shift"`
}

func Index(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	registers, err := db.Table("cash_registers").WhereEq("outlet_id", outlet.ID).OrderBy("name").Get[models.CashRegister](r)
	if err != nil {
		return web.Fail(err)
	}
	views := make([]RegisterView, 0, len(registers))
	for _, register := range registers {
		inUse, err := db.Table("cashier_shifts").WhereEq("cash_register_id", register.ID).WhereEq("status", "open").Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		views = append(views, RegisterView{CashRegister: register, HasOpenShift: inUse})
	}
	return inertia.Render("CashRegisters/Index", inertia.Props{"registers": views, "outletName": outlet.Name, "canManage": true})
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	if name == "" {
		return web.Invalid("name", "Nama register wajib diisi.")
	}
	if err := ensureAvailable(r, outlet.ID, name, 0); err != nil {
		if _, ok := err.(registerError); ok {
			return web.Invalid("name", "Nama register sudah digunakan pada outlet ini.")
		}
		return web.Fail(err)
	}
	register := models.CashRegister{OutletID: outlet.ID, Name: name, IsActive: true}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &register); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "cash_register.created", SubjectType: stringPtr("cash_register"), SubjectID: &register.ID}
		return model.Create(ctx, &log)
	}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/cash-registers")
}

func Update(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("register")
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	if name == "" {
		return web.Invalid("name", "Nama register wajib diisi.")
	}
	var register models.CashRegister
	err = db.Transaction(r, func(ctx context.Context) error {
		register, err = model.Query[models.CashRegister]().WhereEq("outlet_id", outlet.ID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		if err := ensureAvailable(ctx, outlet.ID, name, register.ID); err != nil {
			return err
		}
		if form.IsActive != nil && !*form.IsActive && register.IsActive {
			inUse, err := db.Table("cashier_shifts").WhereEq("cash_register_id", register.ID).WhereEq("status", "open").Exists(ctx)
			if err != nil {
				return err
			}
			if inUse {
				return registerError{field: "is_active", message: "Register dengan shift aktif tidak dapat dinonaktifkan."}
			}
		}
		register.Name = name
		if form.IsActive != nil {
			register.IsActive = *form.IsActive
		}
		if err := model.Save(ctx, &register); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "cash_register.updated", SubjectType: stringPtr("cash_register"), SubjectID: &register.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(registerError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.Redirect("/cash-registers")
}

func ensureAvailable(ctx context.Context, outletID int64, name string, currentID int64) error {
	query := db.Table("cash_registers").WhereEq("outlet_id", outletID).WhereEq("name", name)
	if currentID > 0 {
		query = query.Where("id", "!=", currentID)
	}
	exists, err := query.Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		return registerError{field: "name", message: "Nama register sudah digunakan pada outlet ini."}
	}
	return nil
}

func authorize(r *web.Request) (*models.User, models.Outlet, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, models.Outlet{}, web.Abort(401)
	}
	selected, _ := r.Session().Value[int64]("active_outlet_id")
	outlet, err := models.OutletForUser(r, user.ID, selected)
	if err != nil {
		return nil, models.Outlet{}, web.Abort(403)
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "cash.manage")
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

type registerError struct{ field, message string }

func (e registerError) Error() string { return e.message }

func stringPtr(value string) *string { return &value }
