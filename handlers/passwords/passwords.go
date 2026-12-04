package passwords

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ForgotPassword struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type NewPassword struct {
	Token                string `json:"token"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *NewPassword) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Min(12), hash.Password),
		rule.Field(&f.PasswordConfirmation, rule.Required),
	)
}

func ShowForgotPassword(*web.Request) *web.Response {
	return inertia.Render("Auth/ForgotPassword", inertia.Props{})
}

func SendResetLink(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPassword]()
	if err != nil {
		return web.Fail(err)
	}
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	if _, err := rate.Attempt(r, "password-reset:"+form.Email+":"+r.IP(), rate.PerMinute(5)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Terlalu banyak permintaan. Coba lagi beberapa saat."))
		}
		return web.Fail(err)
	}
	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Jika email tersebut terdaftar, tautan reset akan dikirim.")
	return web.Back()
}

func ShowResetPassword(r *web.Request) *web.Response {
	token := r.PathValue("token")
	email := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("email")))
	user, err := auth.ValidateResetToken[models.User](r, email, token)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return inertia.Render("Auth/ResetExpired", inertia.Props{"email": email})
	}
	return inertia.Render("Auth/ResetPassword", inertia.Props{"token": token, "email": email})
}

func ResetPassword(r *web.Request) *web.Response {
	form, err := r.Validate[NewPassword]()
	if err != nil {
		return web.Fail(err)
	}
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	if form.Password != form.PasswordConfirmation {
		return web.Invalid("password_confirmation", "Konfirmasi password tidak cocok.")
	}
	if _, err := rate.Attempt(r, "password-reset-submit:"+form.Email+":"+r.IP(), rate.PerMinute(5)); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Terlalu banyak percobaan. Coba lagi beberapa saat."))
		}
		return web.Fail(err)
	}
	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Password berhasil diubah. Silakan masuk dengan password baru.")
	return web.RedirectRoute("login")
}
