package suppliers

import (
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
	Name         string  `json:"name"`
	ContactName  *string `json:"contact_name"`
	Email        *string `json:"email"`
	Phone        *string `json:"phone"`
	Address      *string `json:"address"`
	PaymentTerms *string `json:"payment_terms"`
	IsActive     bool    `json:"is_active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.ContactName, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Address, rule.Max(2000)),
		rule.Field(&f.PaymentTerms, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "suppliers.view")
	if denied != nil {
		return denied
	}
	page, err := db.Table("suppliers").WhereEq("business_id", outlet.BusinessID).OrderBy("name").Paginate[models.Supplier](r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Suppliers/Index", inertia.Props{"suppliers": page, "canManage": permitted(r, user.ID, outlet.ID, "suppliers.manage")})
}

func Store(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r, "suppliers.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	supplier := models.Supplier{BusinessID: outlet.BusinessID, Name: strings.TrimSpace(form.Name), ContactName: trim(form.ContactName), Email: trim(form.Email), Phone: trim(form.Phone), Address: trim(form.Address), PaymentTerms: trim(form.PaymentTerms), IsActive: true}
	if err := model.Create(r, &supplier); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/suppliers")
}

func Update(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r, "suppliers.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("supplier")
	if err != nil {
		return web.Abort(404)
	}
	supplier, err := model.Query[models.Supplier]().WhereEq("business_id", outlet.BusinessID).Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	supplier.Name, supplier.ContactName, supplier.Email, supplier.Phone = strings.TrimSpace(form.Name), trim(form.ContactName), trim(form.Email), trim(form.Phone)
	supplier.Address, supplier.PaymentTerms, supplier.IsActive = trim(form.Address), trim(form.PaymentTerms), form.IsActive
	if err := model.Save(r, &supplier); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/suppliers")
}

func Archive(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r, "suppliers.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("supplier")
	if err != nil {
		return web.Abort(404)
	}
	supplier, err := model.Query[models.Supplier]().WhereEq("business_id", outlet.BusinessID).Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	supplier.IsActive = false
	if err := model.Save(r, &supplier); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/suppliers")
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

func permitted(r *web.Request, userID, outletID int64, permission string) bool {
	allowed, err := models.HasPermissionAtOutlet(r, userID, outletID, permission)
	return err == nil && allowed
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
