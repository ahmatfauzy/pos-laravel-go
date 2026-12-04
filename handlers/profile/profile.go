package profile

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/sessions"
	"app/models"
)

type Form struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.CurrentPassword, rule.Max(255)),
		rule.Field(&f.NewPassword, rule.Max(255)),
		rule.Field(&f.ConfirmPassword, rule.Max(255)),
	)
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}
	devices, sessionManagementAvailable, err := sessions.ForUser(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Profile/Index", inertia.Props{
		"user":     map[string]string{"name": user.Name, "email": user.Email},
		"sessions": devices, "sessionManagementAvailable": sessionManagementAvailable,
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	existing, err := db.Table("users").WhereEq("email", form.Email).First[models.User](r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil && existing.ID != user.ID {
		return web.Invalid("email", "Email tersebut sudah digunakan.")
	}
	if form.NewPassword != "" {
		if !hash.Check(form.CurrentPassword, user.Password) {
			return web.Invalid("current_password", "Password saat ini tidak cocok.")
		}
		if len(form.NewPassword) < 12 {
			return web.Invalid("new_password", "Password baru harus memiliki minimal 12 karakter.")
		}
		if form.NewPassword != form.ConfirmPassword {
			return web.Invalid("confirm_password", "Konfirmasi password tidak cocok.")
		}
	} else if form.CurrentPassword != "" || form.ConfirmPassword != "" {
		return web.Invalid("new_password", "Isi password baru untuk mengubah password.")
	}
	updatedPassword := user.Password
	if form.NewPassword != "" {
		updatedPassword, err = hash.Make(r, form.NewPassword)
		if err != nil {
			return web.Fail(err)
		}
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		locked, err := model.Query[models.User]().LockForUpdate().Find(ctx, user.ID)
		if err != nil {
			return err
		}
		locked.Name = form.Name
		locked.Email = form.Email
		locked.Password = updatedPassword
		if err := model.Save(ctx, &locked); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, Event: "profile.updated", SubjectType: stringPtr("user"), SubjectID: &user.ID,
			Details: map[string]any{"password_changed": form.NewPassword != ""}}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	if form.NewPassword != "" {
		r.Session().DestroyOtherSessions(strconv.FormatInt(user.ID, 10))
	}
	return web.Redirect("/profile")
}

func stringPtr(value string) *string { return &value }
