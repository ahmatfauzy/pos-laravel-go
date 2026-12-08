package shifts

import (
	"context"
	"math"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type OpenForm struct {
	CashRegisterID int64   `json:"cash_register_id"`
	OpeningCash    int64   `json:"opening_cash"`
	Note           *string `json:"note"`
}

func (f *OpenForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CashRegisterID, rule.Min(0)), rule.Field(&f.OpeningCash, rule.Min(0)), rule.Field(&f.Note, rule.Max(500)))
}

type MovementForm struct {
	Kind   string `json:"kind"`
	Amount int64  `json:"amount"`
	Reason string `json:"reason"`
}

func (f *MovementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("in", "out")),
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.Reason, rule.Required, rule.Max(500)),
	)
}

type CloseForm struct {
	ActualCash int64   `json:"actual_cash"`
	Note       *string `json:"note"`
}

func (f *CloseForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ActualCash, rule.Min(0)), rule.Field(&f.Note, rule.Max(500)))
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	shifts, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).OrderByDesc("opened_at").Limit(50).Get[models.CashierShift](r)
	if err != nil {
		return web.Fail(err)
	}
	registers, err := db.Table("cash_registers").WhereEq("outlet_id", outlet.ID).OrderBy("name").Get[models.CashRegister](r)
	if err != nil {
		return web.Fail(err)
	}
	registerNames := make(map[int64]string, len(registers))
	activeRegisters := make([]models.CashRegister, 0, len(registers))
	for _, register := range registers {
		registerNames[register.ID] = register.Name
		if register.IsActive {
			activeRegisters = append(activeRegisters, register)
		}
	}
	var current *models.CashierShift
	for i := range shifts {
		if shifts[i].Status == "open" {
			current = &shifts[i]
			break
		}
	}
	return inertia.Render("Shifts/Index", inertia.Props{"shifts": shifts, "current": current, "registers": activeRegisters, "registerNames": registerNames})
}

func Open(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[OpenForm]()
	if err != nil {
		return web.Fail(err)
	}
	var opened models.CashierShift
	if err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.Outlet]().LockForUpdate().Find(ctx, outlet.ID); err != nil {
			return err
		}
		if _, err := model.Query[models.User]().WhereEq("is_active", true).LockForUpdate().Find(ctx, user.ID); err != nil {
			return err
		}
		cashierHasShift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").Exists(ctx)
		if err != nil {
			return err
		}
		if cashierHasShift {
			return shiftError{"cash_register_id", "Kasir ini sudah memiliki shift aktif pada outlet tersebut."}
		}
		registers := db.Table("cash_registers").WhereEq("outlet_id", outlet.ID).WhereEq("is_active", true)
		var register models.CashRegister
		if form.CashRegisterID > 0 {
			register, err = registers.WhereEq("id", form.CashRegisterID).LockForUpdate().First[models.CashRegister](ctx)
		} else {
			register, err = registers.OrderBy("id").LockForUpdate().First[models.CashRegister](ctx)
		}
		if err != nil {
			if !db.IsNotFound(err) {
				return err
			}
			if form.CashRegisterID > 0 {
				return shiftError{"cash_register_id", "Register tidak tersedia pada outlet ini."}
			}
			register = models.CashRegister{OutletID: outlet.ID, Name: "Kasir 1", IsActive: true}
			if err := model.Create(ctx, &register); err != nil {
				return err
			}
		}
		active, err := db.Table("cashier_shifts").WhereEq("cash_register_id", register.ID).WhereEq("status", "open").Exists(ctx)
		if err != nil {
			return err
		}
		if active {
			return shiftError{"opening_cash", "Register ini sudah memiliki shift aktif."}
		}
		opened = models.CashierShift{CashRegisterID: register.ID, OutletID: outlet.ID, CashierID: user.ID,
			OpeningCash: form.OpeningCash, ExpectedCash: form.OpeningCash, Status: "open", OpenedAt: date.Now(ctx),
			OpeningNote: trimPtr(form.Note)}
		return model.Create(ctx, &opened)
	}); err != nil {
		if domain, ok := err.(shiftError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/pos")
}

func Movement(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[MovementForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Reason = strings.TrimSpace(form.Reason)
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").LockForUpdate().First[models.CashierShift](ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return shiftError{"shift", "Buka shift sebelum mencatat pergerakan kas."}
			}
			return err
		}
		if form.Kind == "out" && form.Amount > shift.ExpectedCash {
			return shiftError{"amount", "Kas keluar melebihi saldo kas yang diharapkan."}
		}
		if form.Kind == "in" && shift.ExpectedCash > math.MaxInt64-form.Amount {
			return shiftError{"amount", "Saldo kas melebihi batas perhitungan yang didukung."}
		}
		delta := form.Amount
		if form.Kind == "out" {
			delta = -delta
		}
		shift.ExpectedCash += delta
		if err := model.Save(ctx, &shift); err != nil {
			return err
		}
		movement := models.CashMovement{ShiftID: shift.ID, UserID: user.ID, Kind: form.Kind, Amount: form.Amount, Reason: form.Reason}
		return model.Create(ctx, &movement)
	})
	if err != nil {
		if domain, ok := err.(shiftError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Back()
}

func Close(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[CloseForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").LockForUpdate().First[models.CashierShift](ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return shiftError{"shift", "Tidak ada shift aktif untuk ditutup."}
			}
			return err
		}
		discrepancy := form.ActualCash - shift.ExpectedCash
		shift.ActualCash, shift.CashDiscrepancy, shift.ClosingNote = &form.ActualCash, &discrepancy, trimPtr(form.Note)
		shift.Status = "closed"
		now := date.Now(ctx)
		shift.ClosedAt = &now
		return model.Save(ctx, &shift)
	})
	if err != nil {
		if domain, ok := err.(shiftError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/shifts")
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
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "shifts.manage")
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

func trimPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

type shiftError struct{ field, message string }

func (e shiftError) Error() string { return e.message }
