package catalogattributes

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

type BrandForm struct {
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type UnitForm struct {
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
	IsActive     bool   `json:"is_active"`
}

func (f *BrandForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

func (f *UnitForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Abbreviation, rule.Required, rule.Max(16)),
	)
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.view")
	if denied != nil {
		return denied
	}
	brands, err := db.Table("brands").WhereEq("business_id", outlet.BusinessID).OrderBy("name").Get[models.Brand](r)
	if err != nil {
		return web.Fail(err)
	}
	units, err := db.Table("units").WhereEq("business_id", outlet.BusinessID).OrderBy("name").Get[models.Unit](r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("CatalogAttributes/Index", inertia.Props{
		"brands": brands, "units": units, "canManage": hasPermission(r, user.ID, outlet.ID, "products.manage"),
	})
}

func StoreBrand(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[BrandForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	if form.Name == "" {
		return web.Invalid("name", "Nama merek wajib diisi.")
	}
	if exists, err := db.Table("brands").WhereEq("business_id", outlet.BusinessID).WhereEq("name", form.Name).Exists(r); err != nil {
		return web.Fail(err)
	} else if exists {
		return web.Invalid("name", "Nama merek sudah digunakan.")
	}
	brand := models.Brand{BusinessID: outlet.BusinessID, Name: form.Name, IsActive: form.IsActive}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &brand); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "brand", "brand.created", brand.ID)
	}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/catalog/attributes")
}

func UpdateBrand(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("brand")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	form, err := r.Validate[BrandForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	if form.Name == "" {
		return web.Invalid("name", "Nama merek wajib diisi.")
	}
	brand, err := db.Table("brands").WhereEq("business_id", outlet.BusinessID).Find[models.Brand](r, id)
	if err != nil {
		return web.Abort(404)
	}
	if exists, err := db.Table("brands").WhereEq("business_id", outlet.BusinessID).WhereEq("name", form.Name).Where("id", "!=", id).Exists(r); err != nil {
		return web.Fail(err)
	} else if exists {
		return web.Invalid("name", "Nama merek sudah digunakan.")
	}
	brand.Name, brand.IsActive = form.Name, form.IsActive
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &brand); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "brand", "brand.updated", brand.ID)
	}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/catalog/attributes")
}

func StoreUnit(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name, form.Abbreviation = strings.TrimSpace(form.Name), strings.ToUpper(strings.TrimSpace(form.Abbreviation))
	if form.Name == "" || form.Abbreviation == "" {
		return web.Invalid("abbreviation", "Nama dan singkatan satuan wajib diisi.")
	}
	if exists, err := db.Table("units").WhereEq("business_id", outlet.BusinessID).WhereEq("abbreviation", form.Abbreviation).Exists(r); err != nil {
		return web.Fail(err)
	} else if exists {
		return web.Invalid("abbreviation", "Singkatan satuan sudah digunakan.")
	}
	unit := models.Unit{BusinessID: outlet.BusinessID, Name: form.Name, Abbreviation: form.Abbreviation, IsActive: form.IsActive}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &unit); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "unit", "unit.created", unit.ID)
	}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/catalog/attributes")
}

func UpdateUnit(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("unit")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	form, err := r.Validate[UnitForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name, form.Abbreviation = strings.TrimSpace(form.Name), strings.ToUpper(strings.TrimSpace(form.Abbreviation))
	if form.Name == "" || form.Abbreviation == "" {
		return web.Invalid("abbreviation", "Nama dan singkatan satuan wajib diisi.")
	}
	unit, err := db.Table("units").WhereEq("business_id", outlet.BusinessID).Find[models.Unit](r, id)
	if err != nil {
		return web.Abort(404)
	}
	if exists, err := db.Table("units").WhereEq("business_id", outlet.BusinessID).WhereEq("abbreviation", form.Abbreviation).Where("id", "!=", id).Exists(r); err != nil {
		return web.Fail(err)
	} else if exists {
		return web.Invalid("abbreviation", "Singkatan satuan sudah digunakan.")
	}
	unit.Name, unit.Abbreviation, unit.IsActive = form.Name, form.Abbreviation, form.IsActive
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &unit); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "unit", "unit.updated", unit.ID)
	}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/catalog/attributes")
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

func hasPermission(r *web.Request, userID, outletID int64, permission string) bool {
	allowed, err := models.HasPermissionAtOutlet(r, userID, outletID, permission)
	return err == nil && allowed
}

func audit(ctx context.Context, userID, outletID int64, subjectType, event string, subjectID int64) error {
	return model.Create(ctx, &models.AuditLog{UserID: &userID, OutletID: &outletID, Event: event,
		SubjectType: &subjectType, SubjectID: &subjectID})
}
