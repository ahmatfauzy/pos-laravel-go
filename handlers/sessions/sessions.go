package sessions

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Device struct {
	ID           string    `json:"-"`
	IPAddress    *string   `json:"ip_address"`
	UserAgent    *string   `json:"user_agent"`
	LastActivity time.Time `json:"last_activity"`
	Current      bool      `json:"current"`
}

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Terlalu banyak percobaan masuk. Coba lagi nanti."))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		if _, failed := errors.AsType[*web.InputError](err); failed {
			if hitErr := rate.Hit(r, key, limit); hitErr != nil {
				return web.Fail(hitErr)
			}
		}

		return web.Fail(err)
	}

	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.RedirectRoute("login")
}

func ForUser(r *web.Request, userID int64) ([]Device, bool, error) {
	sessionConfig := config.From(r).Session
	if sessionConfig.Driver != "database" {
		return []Device{}, false, nil
	}
	table := sessionConfig.Table
	if table == "" {
		table = "sessions"
	}
	ctx := r.Context()
	if sessionConfig.Connection != "" {
		ctx = db.Connection(ctx, sessionConfig.Connection)
	}
	devices, err := db.Table(table).WhereEq("user_id", userID).
		Where("last_activity", ">", date.Now(r).Add(-sessionConfig.Lifetime)).
		Select("id", "ip_address", "user_agent", "last_activity").OrderByDesc("last_activity").Limit(20).Get[Device](ctx)
	if err != nil {
		return nil, false, err
	}
	currentID := r.Session().ID()
	for i := range devices {
		devices[i].Current = devices[i].ID == currentID
		devices[i].ID = ""
	}
	return devices, true, nil
}

func DestroyOthers(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(401)
	}
	if config.From(r).Session.Driver != "database" {
		return web.Invalid("sessions", "Gunakan SESSION_DRIVER=database untuk mengelola perangkat yang masuk.")
	}
	r.Session().DestroyOtherSessions(strconv.FormatInt(user.ID, 10))
	r.Session().Flash("status", "Sesi di perangkat lain telah diakhiri.")
	return web.Redirect("/profile")
}
