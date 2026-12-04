package users

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Password  string  `json:"password"`
	RoleSlug  string  `json:"role_slug"`
	OutletIDs []int64 `json:"outlet_ids"`
	IsActive  bool    `json:"is_active"`
}

type UserRow struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	IsActive bool   `json:"is_active"`
}

type Assignment struct {
	UserID     int64  `json:"user_id"`
	OutletID   int64  `json:"outlet_id"`
	RoleSlug   string `json:"role_slug"`
	RoleName   string `json:"role_name"`
	OutletName string `json:"outlet_name"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.RoleSlug, rule.Required, rule.Max(80)),
		rule.Field(&f.OutletIDs, rule.Required, rule.Min(1), rule.Max(50)),
		rule.Field(&f.Password, rule.Max(255)),
	)
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "users.view")
	if denied != nil {
		return denied
	}
	manageable, err := manageableOutlets(r, user.ID, outlet.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	accessible, err := models.AccessibleOutlets(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]int64, 0, len(accessible))
	for _, candidate := range accessible {
		if candidate.BusinessID == outlet.BusinessID {
			ids = append(ids, candidate.ID)
		}
	}
	if len(ids) == 0 {
		roles, err := roleOptions(r)
		if err != nil {
			return web.Fail(err)
		}
		manage, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "users.manage")
		if err != nil {
			return web.Fail(err)
		}
		return inertia.Render("Users/Index", inertia.Props{"users": map[string]any{"data": []UserRow{}, "links": []any{}, "total": 0}, "outlets": manageable, "roles": roles, "canManage": manage})
	}
	page, err := db.Table("user_roles as ur").Join("outlets as o", "o.id", "=", "ur.outlet_id").Join("users as u", "u.id", "=", "ur.user_id").
		WhereEq("o.business_id", outlet.BusinessID).WhereIn("ur.outlet_id", ids).
		Select("u.id as id", "u.name as name", "u.email as email", "u.is_active as is_active").Distinct().OrderBy("u.name").Paginate[UserRow](r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	rows := page.Items()
	userIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		userIDs = append(userIDs, row.ID)
	}
	assignments := []Assignment{}
	if len(userIDs) > 0 {
		assignments, err = db.Table("user_roles as ur").Join("roles as role", "role.id", "=", "ur.role_id").Join("outlets as o", "o.id", "=", "ur.outlet_id").
			WhereEq("o.business_id", outlet.BusinessID).WhereIn("ur.user_id", userIDs).WhereIn("ur.outlet_id", ids).
			Select("ur.user_id as user_id", "ur.outlet_id as outlet_id", "role.slug as role_slug", "role.name as role_name", "o.name as outlet_name").OrderBy("role.name").Get[Assignment](r)
		if err != nil {
			return web.Fail(err)
		}
	}
	userDetails := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		roles := make([]string, 0, 2)
		outletNames := make([]string, 0, 2)
		outletIDs := make([]int64, 0, 2)
		roleSlug := ""
		for _, assignment := range assignments {
			if assignment.UserID != row.ID {
				continue
			}
			roles = appendUnique(roles, assignment.RoleName)
			outletNames = appendUnique(outletNames, assignment.OutletName)
			if roleSlug == "" {
				roleSlug = assignment.RoleSlug
			}
			if !containsID(outletIDs, assignment.OutletID) {
				outletIDs = append(outletIDs, assignment.OutletID)
			}
		}
		userDetails = append(userDetails, map[string]any{"id": row.ID, "name": row.Name, "email": row.Email, "is_active": row.IsActive, "roles": roles, "role_slug": roleSlug, "outlets": outletNames, "outlet_ids": outletIDs})
	}
	manage, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "users.manage")
	if err != nil {
		return web.Fail(err)
	}
	roles, err := roleOptions(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Users/Index", inertia.Props{
		"users": map[string]any{"data": userDetails, "links": page.Links(), "total": page.Total()}, "outlets": manageable,
		"roles": roles, "canManage": manage,
	})
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "users.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := validateForm(r, 0, outlet.BusinessID, &form); err != nil {
		return validationFailure(err)
	}
	if len(form.Password) < 12 {
		return web.Invalid("password", "Password akun baru harus memiliki minimal 12 karakter.")
	}
	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	newUser := models.User{Name: strings.TrimSpace(form.Name), Email: strings.ToLower(strings.TrimSpace(form.Email)), Password: password, IsActive: form.IsActive}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &newUser); err != nil {
			return err
		}
		role, err := model.Query[models.Role]().WhereEq("slug", form.RoleSlug).First(ctx)
		if err != nil {
			return err
		}
		for _, outletID := range form.OutletIDs {
			if err := addAssignment(ctx, newUser.ID, role.ID, outletID); err != nil {
				return err
			}
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "user.created", SubjectType: stringPtr("user"), SubjectID: &newUser.ID,
			Details: map[string]any{"role": form.RoleSlug, "outlets": form.OutletIDs}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/users")
}

func Update(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "users.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("user")
	if err != nil || id == user.ID {
		return web.Abort(404)
	}
	manageOutlets, err := manageableOutlets(r, user.ID, outlet.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	manageIDs := make([]int64, 0, len(manageOutlets))
	for _, candidate := range manageOutlets {
		manageIDs = append(manageIDs, candidate.ID)
	}
	if len(manageIDs) == 0 {
		return web.Abort(403)
	}
	inBusiness, err := db.Table("user_roles as ur").WhereEq("ur.user_id", id).WhereIn("ur.outlet_id", manageIDs).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !inBusiness {
		return web.Abort(404)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Password = strings.TrimSpace(form.Password)
	if err := validateForm(r, id, outlet.BusinessID, &form); err != nil {
		return validationFailure(err)
	}
	var password *string
	if form.Password != "" {
		if len(form.Password) < 12 {
			return web.Invalid("password", "Password baru harus memiliki minimal 12 karakter.")
		}
		hashed, err := hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
		password = &hashed
	}
	updated, err := model.Query[models.User]().Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	updated.Name, updated.Email, updated.IsActive = strings.TrimSpace(form.Name), strings.ToLower(strings.TrimSpace(form.Email)), form.IsActive
	if password != nil {
		updated.Password = *password
	}
	role, err := model.Query[models.Role]().WhereEq("slug", form.RoleSlug).First(r)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &updated); err != nil {
			return err
		}
		if _, err := db.Table("user_roles").WhereEq("user_id", updated.ID).WhereIn("outlet_id", manageIDs).Delete(ctx); err != nil {
			return err
		}
		if _, err := db.Table("user_outlets").WhereEq("user_id", updated.ID).WhereIn("outlet_id", manageIDs).Delete(ctx); err != nil {
			return err
		}
		for _, outletID := range form.OutletIDs {
			if err := addAssignment(ctx, updated.ID, role.ID, outletID); err != nil {
				return err
			}
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "user.updated", SubjectType: stringPtr("user"), SubjectID: &updated.ID,
			Details: map[string]any{"role": form.RoleSlug, "active": updated.IsActive, "outlets": form.OutletIDs}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/users")
}

func validateForm(r *web.Request, existingUserID, businessID int64, form *Form) error {
	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	if form.Email == "" {
		return userError{"email", "Email harus diisi."}
	}
	other, err := db.Table("users").WhereEq("email", form.Email).First[models.User](r)
	if err != nil && !db.IsNotFound(err) {
		return err
	}
	if err == nil && other.ID != existingUserID {
		return userError{"email", "Email tersebut sudah digunakan."}
	}
	role, err := model.Query[models.Role]().WhereEq("slug", form.RoleSlug).First(r)
	if err != nil {
		return userError{"role_slug", "Pilih role yang tersedia."}
	}
	if role.IsSystem && role.Slug != "manager" && role.Slug != "cashier" && role.Slug != "warehouse" {
		return userError{"role_slug", "Role pemilik dan admin tidak dapat diberikan dari halaman ini."}
	}
	if len(form.OutletIDs) == 0 {
		return userError{"outlet_ids", "Pilih minimal satu outlet."}
	}
	seen := make(map[int64]bool, len(form.OutletIDs))
	for _, outletID := range form.OutletIDs {
		if outletID < 1 || seen[outletID] {
			return userError{"outlet_ids", "Outlet tidak valid atau terduplikasi."}
		}
		seen[outletID] = true
		outlet, err := model.Query[models.Outlet]().WhereEq("business_id", businessID).WhereEq("is_active", true).Find(r, outletID)
		if err != nil {
			return userError{"outlet_ids", "Satu atau lebih outlet tidak tersedia."}
		}
		allowed, err := models.HasPermissionAtOutlet(r, models.CurrentUser(r).ID, outlet.ID, "users.manage")
		if err != nil {
			return err
		}
		if !allowed {
			return userError{"outlet_ids", "Anda tidak memiliki akses untuk mengelola pengguna pada outlet tersebut."}
		}
	}
	return nil
}

func addAssignment(ctx context.Context, userID, roleID, outletID int64) error {
	if err := model.Create(ctx, &models.UserOutlet{UserID: userID, OutletID: outletID}); err != nil {
		return err
	}
	return model.Create(ctx, &models.UserRole{UserID: userID, RoleID: roleID, OutletID: &outletID})
}

func manageableOutlets(ctx context.Context, userID, businessID int64) ([]models.Outlet, error) {
	accessible, err := models.AccessibleOutlets(ctx, userID)
	if err != nil {
		return nil, err
	}
	result := make([]models.Outlet, 0, len(accessible))
	for _, outlet := range accessible {
		if outlet.BusinessID != businessID {
			continue
		}
		allowed, err := models.HasPermissionAtOutlet(ctx, userID, outlet.ID, "users.manage")
		if err != nil {
			return nil, err
		}
		if allowed {
			result = append(result, outlet)
		}
	}
	return result, nil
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

func roleOptions(r *web.Request) ([]models.Role, error) {
	allRoles, err := db.Table("roles").OrderBy("name").Get[models.Role](r)
	if err != nil {
		return nil, err
	}
	options := make([]models.Role, 0, len(allRoles))
	for _, role := range allRoles {
		if role.Slug == "owner" || role.Slug == "admin" {
			continue
		}
		options = append(options, role)
	}
	return options, nil
}

func appendUnique(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func containsID(values []int64, value int64) bool {
	for _, existing := range values {
		if existing == value {
			return true
		}
	}
	return false
}

func validationFailure(err error) *web.Response {
	if domain, ok := err.(userError); ok {
		return web.Invalid(domain.field, domain.message)
	}
	return web.Fail(err)
}

func stringPtr(value string) *string { return &value }

type userError struct{ field, message string }

func (e userError) Error() string { return e.message }
