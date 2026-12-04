package outlets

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

type Switch struct {
	OutletID int64 `json:"outlet_id"`
}

type Form struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Phone    *string `json:"phone"`
	Address  *string `json:"address"`
	IsActive bool    `json:"is_active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(32)),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(32)),
		rule.Field(&f.Address, rule.Max(2000)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}
	selected, _ := r.Session().Value[int64]("active_outlet_id")
	outlet, err := models.OutletForUser(r, user.ID, selected)
	if err != nil {
		return web.Abort(403)
	}
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "outlets.view")
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(403)
	}
	global, err := db.Table("user_roles").WhereEq("user_id", user.ID).WhereNull("outlet_id").Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	query := db.Table("outlets").WhereEq("business_id", outlet.BusinessID)
	if !global {
		query = query.Join("user_outlets", "user_outlets.outlet_id", "=", "outlets.id").WhereEq("user_outlets.user_id", user.ID)
	}
	rows, err := query.OrderBy("name").Get[models.Outlet](r)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []models.Outlet{}
	}
	manage, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "outlets.manage")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Outlets/Index", inertia.Props{"outlets": rows, "activeOutletID": outlet.ID, "canManage": manage})
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "outlets.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Code = strings.ToUpper(strings.TrimSpace(form.Code))
	form.Name = strings.TrimSpace(form.Name)
	form.Phone, form.Address = trim(form.Phone), trim(form.Address)
	if err := ensureUnique(r, outlet.BusinessID, 0, form.Code); err != nil {
		if domain, ok := err.(outletError); ok {
			return web.Invalid("code", domain.message)
		}
		return web.Fail(err)
	}
	newOutlet := models.Outlet{BusinessID: outlet.BusinessID, Code: form.Code, Name: form.Name, Phone: form.Phone, Address: form.Address, IsActive: true}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &newOutlet); err != nil {
			return err
		}
		if err := model.Create(ctx, &models.UserOutlet{UserID: user.ID, OutletID: newOutlet.ID}); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &newOutlet.ID, Event: "outlet.created", SubjectType: stringPtr("outlet"), SubjectID: &newOutlet.ID}
		return model.Create(ctx, &log)
	}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/outlets")
}

func Update(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "outlets.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("outlet")
	if err != nil {
		return web.Abort(404)
	}
	current, err := model.Query[models.Outlet]().WhereEq("business_id", outlet.BusinessID).Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	canManage, err := models.HasPermissionAtOutlet(r, user.ID, current.ID, "outlets.manage")
	if err != nil {
		return web.Fail(err)
	}
	if !canManage {
		return web.Abort(403)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Code = strings.ToUpper(strings.TrimSpace(form.Code))
	form.Name = strings.TrimSpace(form.Name)
	form.Phone, form.Address = trim(form.Phone), trim(form.Address)
	if err := ensureUnique(r, outlet.BusinessID, current.ID, form.Code); err != nil {
		if domain, ok := err.(outletError); ok {
			return web.Invalid("code", domain.message)
		}
		return web.Fail(err)
	}
	if !form.IsActive && current.IsActive {
		activeCount, err := db.Table("outlets").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		if activeCount <= 1 {
			return web.Invalid("is_active", "Bisnis harus memiliki minimal satu outlet aktif.")
		}
	}
	current.Code, current.Name, current.Phone, current.Address, current.IsActive = form.Code, form.Name, form.Phone, form.Address, form.IsActive
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &current); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &current.ID, Event: "outlet.updated", SubjectType: stringPtr("outlet"), SubjectID: &current.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/outlets")
}

func ensureUnique(ctx context.Context, businessID, outletID int64, code string) error {
	other, err := db.Table("outlets").WhereEq("business_id", businessID).WhereEq("code", code).First[models.Outlet](ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if err == nil && other.ID != outletID {
		return outletError{"Kode outlet sudah digunakan."}
	}
	return nil
}

func (f *Switch) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.OutletID, rule.Required))
}

func SwitchActive(r *web.Request) *web.Response {
	form, err := r.Validate[Switch]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}

	allowed, err := models.CanAccessOutlet(r, user.ID, form.OutletID)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(404)
	}

	r.Session().Put("active_outlet_id", form.OutletID)

	return web.Back()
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

func trim(value *string) *string {
	if value == nil {
		return nil
	}
	text := strings.TrimSpace(*value)
	if text == "" {
		return nil
	}
	return &text
}

func stringPtr(value string) *string { return &value }

type outletError struct{ message string }

func (e outletError) Error() string { return e.message }
