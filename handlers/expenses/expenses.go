package expenses

import (
	"context"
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

type Form struct {
	Category    string `json:"category"`
	Description string `json:"description"`
	Amount      int64  `json:"amount"`
	PaymentKind string `json:"payment_kind"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required, rule.Max(100)),
		rule.Field(&f.Description, rule.Required, rule.Max(1000)),
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.PaymentKind, rule.Required, rule.In("cash", "manual")),
	)
}

type DecisionForm struct {
	Note string `json:"note"`
}

func (f *DecisionForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Required, rule.Min(3), rule.Max(500)))
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "expenses.view")
	if denied != nil {
		return denied
	}
	expenses, err := db.Table("expenses").WhereEq("outlet_id", outlet.ID).OrderByDesc("created_at").Limit(100).Get[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	canCreate, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "expenses.manage")
	if err != nil {
		return web.Fail(err)
	}
	canApprove, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "expenses.approve")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Expenses/Index", inertia.Props{"expenses": expenses, "canCreate": canCreate, "canApprove": canApprove})
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "expenses.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	expense := models.Expense{BusinessID: outlet.BusinessID, OutletID: outlet.ID, CreatedBy: user.ID,
		Category: strings.TrimSpace(form.Category), Description: strings.TrimSpace(form.Description), Amount: form.Amount,
		PaymentKind: form.PaymentKind, Status: "pending"}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		if form.PaymentKind == "cash" {
			shift, err := db.Table("cashier_shifts").WhereEq("cashier_id", user.ID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").LockForUpdate().First[models.CashierShift](ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return expenseError{"payment_kind", "Buka shift kasir sebelum mengajukan pengeluaran tunai."}
				}
				return err
			}
			expense.ShiftID = &shift.ID
		}
		if err := model.Create(ctx, &expense); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "expense.created", SubjectType: stringPtr("expense"), SubjectID: &expense.ID,
			Details: map[string]any{"amount": expense.Amount, "payment_kind": expense.PaymentKind}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(expenseError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/expenses")
}

func Approve(r *web.Request) *web.Response { return decide(r, true) }
func Reject(r *web.Request) *web.Response  { return decide(r, false) }

func decide(r *web.Request, approve bool) *web.Response {
	user, outlet, denied := authorize(r, "expenses.approve")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("expense")
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[DecisionForm]()
	if err != nil {
		return web.Fail(err)
	}
	note := strings.TrimSpace(form.Note)
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := actions.LockActiveUser(ctx, user.ID); err != nil {
			return err
		}
		expense, err := db.Table("expenses").WhereEq("id", id).WhereEq("outlet_id", outlet.ID).LockForUpdate().First[models.Expense](ctx)
		if err != nil {
			return err
		}
		if expense.Status != "pending" {
			return expenseError{"note", "Pengeluaran ini sudah diproses."}
		}
		now := date.Now(ctx)
		if approve && expense.PaymentKind == "cash" {
			if expense.ShiftID == nil {
				return expenseError{"note", "Shift kasir untuk pengeluaran ini tidak ditemukan."}
			}
			shift, err := db.Table("cashier_shifts").WhereEq("id", *expense.ShiftID).WhereEq("outlet_id", outlet.ID).WhereEq("status", "open").LockForUpdate().First[models.CashierShift](ctx)
			if err != nil {
				if db.IsNotFound(err) {
					return expenseError{"note", "Shift terkait sudah ditutup; pengeluaran tunai tidak dapat disetujui."}
				}
				return err
			}
			if expense.Amount > shift.ExpectedCash {
				return expenseError{"note", "Saldo kas shift tidak mencukupi untuk pengeluaran ini."}
			}
			shift.ExpectedCash -= expense.Amount
			if err := model.Save(ctx, &shift); err != nil {
				return err
			}
			movement := models.CashMovement{ShiftID: shift.ID, UserID: user.ID, Kind: "out", Amount: expense.Amount,
				Reason: "Pengeluaran: " + expense.Category + " — " + expense.Description}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		if approve {
			expense.Status = "approved"
			expense.ApprovedBy = &user.ID
			expense.ApprovedAt = &now
		} else {
			expense.Status = "rejected"
		}
		expense.DecisionNote = &note
		if err := model.Save(ctx, &expense); err != nil {
			return err
		}
		event := "expense.rejected"
		if approve {
			event = "expense.approved"
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: event, SubjectType: stringPtr("expense"), SubjectID: &expense.ID,
			Details: map[string]any{"amount": expense.Amount, "payment_kind": expense.PaymentKind, "note": note}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(expenseError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.Redirect("/expenses")
}

func authorize(r *web.Request, permission string) (*models.User, models.Outlet, *web.Response) {
	user := models.CurrentUser(r)
	if user == nil {
		return nil, models.Outlet{}, web.Abort(401)
	}
	selected, _ := r.Session().Value[int64]("active_outlet_id")
	outlet, err := models.OutletForUser(r, user.ID, selected)
	if err != nil {
		return nil, models.Outlet{}, web.Abort(403)
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, permission)
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

type expenseError struct{ field, message string }

func (e expenseError) Error() string { return e.message }
func stringPtr(value string) *string { return &value }
