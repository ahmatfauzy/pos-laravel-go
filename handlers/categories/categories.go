package categories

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
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(255)))
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "products.view")
	if denied != nil {
		return denied
	}
	categories, err := db.Table("categories").WhereEq("business_id", outlet.BusinessID).OrderBy("name").Paginate[models.Category](r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Categories/Index", inertia.Props{"categories": categories, "canManage": permitted(r, user.ID, outlet.ID, "categories.manage")})
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "categories.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	if err := ensureAvailable(r, outlet.BusinessID, name, 0); err != nil {
		if _, ok := err.(categoryError); ok {
			return web.Invalid("name", "Kategori dengan nama tersebut sudah ada.")
		}
		return web.Fail(err)
	}
	category := models.Category{BusinessID: outlet.BusinessID, Name: name, IsActive: true}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &category); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "category.created", SubjectType: stringPtr("category"), SubjectID: &category.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/categories")
}

func Update(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "categories.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("category")
	if err != nil {
		return web.Abort(404)
	}
	category, err := model.Query[models.Category]().WhereEq("business_id", outlet.BusinessID).Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	name := strings.TrimSpace(form.Name)
	if err := ensureAvailable(r, outlet.BusinessID, name, category.ID); err != nil {
		if _, ok := err.(categoryError); ok {
			return web.Invalid("name", "Kategori dengan nama tersebut sudah ada.")
		}
		return web.Fail(err)
	}
	category.Name = name
	if form.IsActive != nil {
		category.IsActive = *form.IsActive
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &category); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "category.updated", SubjectType: stringPtr("category"), SubjectID: &category.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/categories")
}

func Archive(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "categories.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("category")
	if err != nil {
		return web.Abort(404)
	}
	var category models.Category
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		category, err = model.Query[models.Category]().WhereEq("business_id", outlet.BusinessID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		category.IsActive = false
		if err := model.Save(ctx, &category); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "category.archived", SubjectType: stringPtr("category"), SubjectID: &category.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.Redirect("/categories")
}

func ensureAvailable(ctx context.Context, businessID int64, name string, categoryID int64) error {
	existing, err := db.Table("categories").WhereEq("business_id", businessID).WhereEq("name", name).First[models.Category](ctx)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if err == nil && existing.ID != categoryID {
		return categoryError{}
	}
	return nil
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

func stringPtr(value string) *string { return &value }

type categoryError struct{}

func (categoryError) Error() string { return "category name already exists" }
