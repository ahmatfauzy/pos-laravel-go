package settings

import (
	"context"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type BusinessForm struct {
	Name       string `json:"name"`
	TaxEnabled bool   `json:"tax_enabled"`
	TaxRate    string `json:"tax_rate"`
}

func (f *BusinessForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.TaxRate, rule.Required, rule.Numeric, rule.Min(0), rule.Max(100)),
	)
}

type PaymentMethodForm struct {
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type LoyaltyForm struct {
	IsEnabled  bool  `json:"is_enabled"`
	EarnAmount int64 `json:"earn_amount"`
	PointValue int64 `json:"point_value"`
}

func (f *LoyaltyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EarnAmount, rule.Required, rule.Min(1), rule.Max(1000000000)),
		rule.Field(&f.PointValue, rule.Required, rule.Min(1), rule.Max(1000000)),
	)
}

func (f *PaymentMethodForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(80)))
}

var codeCharacters = regexp.MustCompile(`[^a-z0-9]+`)
var taxRatePattern = regexp.MustCompile(`^(?:\d{1,2}(?:\.\d{1,2})?|100(?:\.0{1,2})?)$`)

func Show(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	business, err := model.Find[models.Business](r, outlet.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	methods, err := db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).OrderBy("name").Get[models.PaymentMethod](r)
	if err != nil {
		return web.Fail(err)
	}
	loyalty, err := models.EnsureLoyaltySettings(r, outlet.BusinessID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Settings/Index", inertia.Props{"business": business, "paymentMethods": methods, "loyalty": loyalty})
}

func UpdateLoyalty(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[LoyaltyForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Find[models.Business](ctx, outlet.BusinessID); err != nil {
			return err
		}
		loyalty, err := models.EnsureLoyaltySettings(ctx, outlet.BusinessID)
		if err != nil {
			return err
		}
		loyalty, err = model.Query[models.LoyaltySettings]().LockForUpdate().Find(ctx, loyalty.ID)
		if err != nil {
			return err
		}
		loyalty.IsEnabled, loyalty.EarnAmount, loyalty.PointValue = form.IsEnabled, form.EarnAmount, form.PointValue
		if err := model.Save(ctx, &loyalty); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "loyalty_settings", "settings.loyalty_updated", loyalty.ID,
			map[string]any{"is_enabled": loyalty.IsEnabled, "earn_amount": loyalty.EarnAmount, "point_value": loyalty.PointValue})
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings")
}

func UpdateBusiness(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[BusinessForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	form.TaxRate = strings.TrimSpace(form.TaxRate)
	if form.Name == "" {
		return web.Invalid("name", "Nama bisnis wajib diisi.")
	}
	if !taxRatePattern.MatchString(form.TaxRate) {
		return web.Invalid("tax_rate", "Tarif pajak harus 0 sampai 100 dengan maksimal 2 angka desimal.")
	}
	taxRate, err := numeric.Parse(form.TaxRate)
	if err != nil || taxRate.Sign() < 0 || taxRate.Cmp(numeric.FromInt(100)) > 0 {
		return web.Invalid("tax_rate", "Tarif pajak harus 0 sampai 100 dengan maksimal 2 angka desimal.")
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		business, err := model.Query[models.Business]().LockForUpdate().Find(ctx, outlet.BusinessID)
		if err != nil {
			return err
		}
		business.Name = form.Name
		business.TaxEnabled = form.TaxEnabled
		business.TaxRate = taxRate
		if err := model.Save(ctx, &business); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "business", "settings.business_updated", business.ID,
			map[string]any{"name": business.Name, "tax_enabled": business.TaxEnabled, "tax_rate": business.TaxRate.String()})
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings")
}

func StorePaymentMethod(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[PaymentMethodForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	if form.Name == "" {
		return web.Invalid("name", "Nama metode pembayaran wajib diisi.")
	}
	code := paymentCode(form.Name)
	if code == "" {
		return web.Invalid("name", "Nama metode harus memiliki huruf atau angka.")
	}
	if len(code) > 32 {
		code = strings.TrimRight(code[:32], "-")
	}
	method := models.PaymentMethod{BusinessID: outlet.BusinessID, Code: code, Name: form.Name, Kind: "manual", IsActive: form.IsActive}
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.Business]().LockForUpdate().Find(ctx, outlet.BusinessID); err != nil {
			return err
		}
		duplicate, err := db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).WhereEq("code", code).Exists(ctx)
		if err != nil {
			return err
		}
		if duplicate {
			return settingsError{"name", "Nama ini menghasilkan kode metode yang sudah digunakan. Ubah nama atau aktifkan kembali metode tersebut."}
		}
		if !form.IsActive {
			activeCount, err := db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).Count(ctx)
			if err != nil {
				return err
			}
			if activeCount == 0 {
				return settingsError{"is_active", "Minimal satu metode pembayaran harus tetap aktif."}
			}
		}
		if err := model.Create(ctx, &method); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "payment_method", "settings.payment_method_created", method.ID,
			map[string]any{"code": method.Code, "name": method.Name, "kind": method.Kind})
	})
	if err != nil {
		if domain, ok := err.(settingsError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	return web.Redirect("/settings")
}

func UpdatePaymentMethod(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("method")
	if err != nil || id < 1 {
		return web.Abort(404)
	}
	form, err := r.Validate[PaymentMethodForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	if form.Name == "" {
		return web.Invalid("name", "Nama metode pembayaran wajib diisi.")
	}
	var method models.PaymentMethod
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.Business]().LockForUpdate().Find(ctx, outlet.BusinessID); err != nil {
			return err
		}
		method, err = db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).LockForUpdate().Find[models.PaymentMethod](ctx, id)
		if err != nil {
			return err
		}
		if !form.IsActive && method.IsActive {
			otherActive, err := db.Table("payment_methods").WhereEq("business_id", outlet.BusinessID).
				WhereEq("is_active", true).Where("id", "!=", method.ID).Exists(ctx)
			if err != nil {
				return err
			}
			if !otherActive {
				return settingsError{"is_active", "Minimal satu metode pembayaran harus tetap aktif."}
			}
		}
		method.Name = form.Name
		method.IsActive = form.IsActive
		if err := model.Save(ctx, &method); err != nil {
			return err
		}
		return audit(ctx, user.ID, outlet.ID, "payment_method", "settings.payment_method_updated", method.ID,
			map[string]any{"code": method.Code, "name": method.Name, "is_active": method.IsActive})
	})
	if err != nil {
		if domain, ok := err.(settingsError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.Redirect("/settings")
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
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "settings.manage")
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

func audit(ctx context.Context, userID, outletID int64, subjectType, event string, subjectID int64, details map[string]any) error {
	return model.Create(ctx, &models.AuditLog{UserID: &userID, OutletID: &outletID, Event: event,
		SubjectType: stringPointer(subjectType), SubjectID: &subjectID, Details: details})
}

func paymentCode(name string) string {
	code := codeCharacters.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-")
	return strings.Trim(code, "-")
}

func stringPointer(value string) *string { return &value }

type settingsError struct{ field, message string }

func (e settingsError) Error() string { return e.message }
