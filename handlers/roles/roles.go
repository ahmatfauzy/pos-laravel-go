package roles

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Form struct {
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	Description   *string `json:"description"`
	PermissionIDs []int64 `json:"permission_ids"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Slug, rule.Required, rule.Max(80)),
		rule.Field(&f.Description, rule.Max(500)),
		rule.Field(&f.PermissionIDs, rule.Max(100)),
	)
}

type RoleView struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Slug          string  `json:"slug"`
	Description   *string `json:"description"`
	IsSystem      bool    `json:"is_system"`
	PermissionIDs []int64 `json:"permission_ids"`
	UserCount     int     `json:"user_count"`
}

func Index(r *web.Request) *web.Response {
	if _, _, denied := authorize(r); denied != nil {
		return denied
	}
	allRoles, err := db.Table("roles").OrderBy("name").Get[models.Role](r)
	if err != nil {
		return web.Fail(err)
	}
	permissions, err := db.Table("permissions").OrderBy("key").Get[models.Permission](r)
	if err != nil {
		return web.Fail(err)
	}
	roleIDs := make([]int64, 0, len(allRoles))
	for _, role := range allRoles {
		roleIDs = append(roleIDs, role.ID)
	}
	assignments := []models.RolePermission{}
	if len(roleIDs) > 0 {
		assignments, err = db.Table("role_permissions").WhereIn("role_id", roleIDs).Get[models.RolePermission](r)
		if err != nil {
			return web.Fail(err)
		}
	}
	permissionIDs := make(map[int64][]int64, len(allRoles))
	for _, assignment := range assignments {
		permissionIDs[assignment.RoleID] = append(permissionIDs[assignment.RoleID], assignment.PermissionID)
	}
	roleViews := make([]RoleView, 0, len(allRoles))
	for _, role := range allRoles {
		count, err := db.Table("user_roles").WhereEq("role_id", role.ID).Count(r)
		if err != nil {
			return web.Fail(err)
		}
		roleViews = append(roleViews, RoleView{ID: role.ID, Name: role.Name, Slug: role.Slug, Description: role.Description,
			IsSystem: role.IsSystem, PermissionIDs: permissionIDs[role.ID], UserCount: count})
	}
	return inertia.Render("Roles/Index", inertia.Props{"roles": roleViews, "permissions": permissions})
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
	if err := validate(r, 0, &form); err != nil {
		return invalid(err)
	}
	role := models.Role{Name: strings.TrimSpace(form.Name), Slug: strings.ToLower(strings.TrimSpace(form.Slug)), Description: trim(form.Description), IsSystem: false}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &role); err != nil {
			return err
		}
		if err := syncPermissions(ctx, role.ID, form.PermissionIDs); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "role.created", role.ID, map[string]any{"slug": role.Slug, "permission_ids": form.PermissionIDs})
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/roles")
}

func Update(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("role")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	role, err := model.Find[models.Role](r, id)
	if err != nil {
		return web.Abort(404)
	}
	if role.IsSystem {
		return web.Invalid("role", "Role bawaan tidak dapat diubah.")
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if err := validate(r, role.ID, &form); err != nil {
		return invalid(err)
	}
	role.Name = strings.TrimSpace(form.Name)
	role.Slug = strings.ToLower(strings.TrimSpace(form.Slug))
	role.Description = trim(form.Description)
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.Role]().LockForUpdate().Find(ctx, role.ID)
		if err != nil {
			return err
		}
		if locked.IsSystem {
			return roleError{"role", "Role bawaan tidak dapat diubah."}
		}
		if err := model.Save(ctx, &role); err != nil {
			return err
		}
		if err := syncPermissions(ctx, role.ID, form.PermissionIDs); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "role.updated", role.ID, map[string]any{"slug": role.Slug, "permission_ids": form.PermissionIDs})
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return invalidOrFail(err)
	}
	return web.Redirect("/roles")
}

func Destroy(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("role")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	role, err := model.Query[models.Role]().Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.Role]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		role = locked
		if role.IsSystem {
			return roleError{"role", "Role bawaan tidak dapat dihapus."}
		}
		assigned, err := db.Table("user_roles").WhereEq("role_id", role.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if assigned {
			return roleError{"role", "Role masih digunakan. Pindahkan pengguna ke role lain terlebih dahulu."}
		}
		if err := model.Delete(ctx, &role); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "role.deleted", role.ID, map[string]any{"slug": role.Slug})
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return invalidOrFail(err)
	}
	return web.Redirect("/roles")
}

func validate(r *web.Request, roleID int64, form *Form) error {
	form.Name = strings.TrimSpace(form.Name)
	form.Slug = strings.ToLower(strings.TrimSpace(form.Slug))
	if form.Name == "" || form.Slug == "" || !slugPattern.MatchString(form.Slug) {
		return roleError{"slug", "Slug hanya boleh berisi huruf kecil, angka, dan tanda hubung."}
	}
	if form.Slug == "owner" || form.Slug == "admin" || form.Slug == "manager" || form.Slug == "cashier" || form.Slug == "warehouse" {
		return roleError{"slug", "Slug tersebut digunakan oleh role bawaan."}
	}
	duplicate, err := db.Table("roles").WhereEq("slug", form.Slug).Where("id", "!=", roleID).Exists(r)
	if err != nil {
		return err
	}
	if duplicate {
		return roleError{"slug", "Slug role sudah digunakan."}
	}
	seen := make(map[int64]bool, len(form.PermissionIDs))
	for _, id := range form.PermissionIDs {
		if id < 1 || seen[id] {
			return roleError{"permission_ids", "Izin tidak valid atau terduplikasi."}
		}
		seen[id] = true
	}
	if len(seen) > 0 {
		count, err := db.Table("permissions").WhereIn("id", form.PermissionIDs).Count(r)
		if err != nil {
			return err
		}
		if count != len(seen) {
			return roleError{"permission_ids", "Salah satu izin tidak tersedia."}
		}
	}
	return nil
}

func syncPermissions(ctx context.Context, roleID int64, permissionIDs []int64) error {
	if _, err := db.Table("role_permissions").WhereEq("role_id", roleID).Delete(ctx); err != nil {
		return err
	}
	for _, permissionID := range permissionIDs {
		if err := model.Create(ctx, &models.RolePermission{RoleID: roleID, PermissionID: permissionID}); err != nil {
			return err
		}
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
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "roles.manage")
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

func audit(ctx context.Context, userID, outletID int64, event string, roleID int64, details map[string]any) error {
	return model.Create(ctx, &models.AuditLog{UserID: &userID, OutletID: &outletID, Event: event,
		SubjectType: stringPointer("role"), SubjectID: &roleID, Details: details})
}

func trim(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func stringPointer(value string) *string { return &value }

type roleError struct{ field, message string }

func (e roleError) Error() string { return e.message }

func invalid(err error) *web.Response {
	if domain, ok := err.(roleError); ok {
		return web.Invalid(domain.field, domain.message)
	}
	return web.Fail(err)
}

func invalidOrFail(err error) *web.Response { return invalid(err) }
