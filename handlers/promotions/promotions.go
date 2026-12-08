package promotions

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Form struct {
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	Kind            string  `json:"kind"`
	DiscountType    string  `json:"discount_type"`
	DiscountValue   int64   `json:"discount_value"`
	MinimumSubtotal int64   `json:"minimum_subtotal"`
	CategoryID      *int64  `json:"category_id"`
	CustomerOnly    bool    `json:"customer_only"`
	BuyQuantity     int64   `json:"buy_quantity"`
	FreeQuantity    int64   `json:"free_quantity"`
	MaximumUses     *int64  `json:"maximum_uses"`
	OutletID        *int64  `json:"outlet_id"`
	StartsAt        *string `json:"starts_at"`
	EndsAt          *string `json:"ends_at"`
	IsActive        bool    `json:"is_active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Min(3), rule.Max(40)),
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.Kind, rule.Required, rule.In("discount", "bogo")),
		rule.Field(&f.DiscountType, rule.Required, rule.In("fixed", "percent")),
		rule.Field(&f.DiscountValue, rule.Required, rule.Min(1)),
		rule.Field(&f.MinimumSubtotal, rule.Min(0)),
		rule.Field(&f.BuyQuantity, rule.Min(0)),
		rule.Field(&f.FreeQuantity, rule.Min(0)),
		rule.Field(&f.MaximumUses, rule.Min(1)),
		rule.Field(&f.StartsAt, rule.DateFormat("2006-01-02T15:04")),
		rule.Field(&f.EndsAt, rule.DateFormat("2006-01-02T15:04")),
	)
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	promotions, err := db.Table("promotions").WhereEq("business_id", outlet.BusinessID).OrderByDesc("created_at").Limit(100).Get[models.Promotion](r)
	if err != nil {
		return web.Fail(err)
	}
	categories, err := db.Table("categories").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).OrderBy("name").Get[models.Category](r)
	if err != nil {
		return web.Fail(err)
	}
	outlets, err := models.AccessibleOutlets(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Promotions/Index", inertia.Props{"promotions": promotions, "outlets": outlets, "categories": categories})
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
	promotion, response := makePromotion(r, form, user, outlet, 0)
	if response != nil {
		return response
	}
	if err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &promotion); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "promotion.created", SubjectType: stringPtr("promotion"), SubjectID: &promotion.ID,
			Details: map[string]any{"code": promotion.Code, "discount_type": promotion.DiscountType, "discount_value": promotion.DiscountValue}}
		return model.Create(ctx, &log)
	}); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/promotions")
}

func Update(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("promotion")
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	promotion, response := makePromotion(r, form, user, outlet, id)
	if response != nil {
		return response
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := db.Table("promotions").WhereEq("id", id).WhereEq("business_id", outlet.BusinessID).LockForUpdate().First[models.Promotion](ctx)
		if err != nil {
			return err
		}
		if exists, err := db.Table("promotion_usages").WhereEq("promotion_id", current.ID).Exists(ctx); err != nil {
			return err
		} else if exists && (current.DiscountType != promotion.DiscountType || current.DiscountValue != promotion.DiscountValue || current.Code != promotion.Code ||
			current.Kind != promotion.Kind || !sameOptionalInt64(current.CategoryID, promotion.CategoryID) || current.CustomerOnly != promotion.CustomerOnly ||
			current.BuyQuantity != promotion.BuyQuantity || current.FreeQuantity != promotion.FreeQuantity) {
			return promotionError{"code", "Aturan promo tidak dapat diubah setelah digunakan. Nonaktifkan lalu buat promo baru."}
		}
		current.Code, current.Name, current.DiscountType, current.Kind, current.DiscountValue = promotion.Code, promotion.Name, promotion.DiscountType, promotion.Kind, promotion.DiscountValue
		current.MinimumSubtotal, current.MaximumUses, current.OutletID = promotion.MinimumSubtotal, promotion.MaximumUses, promotion.OutletID
		current.CategoryID, current.CustomerOnly = promotion.CategoryID, promotion.CustomerOnly
		current.BuyQuantity, current.FreeQuantity = promotion.BuyQuantity, promotion.FreeQuantity
		current.StartsAt, current.EndsAt, current.IsActive = promotion.StartsAt, promotion.EndsAt, promotion.IsActive
		if err := model.Save(ctx, &current); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "promotion.updated", SubjectType: stringPtr("promotion"), SubjectID: &current.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if domain, ok := err.(promotionError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.Redirect("/promotions")
}

func makePromotion(r *web.Request, form Form, user *models.User, outlet models.Outlet, id int64) (models.Promotion, *web.Response) {
	form.Code = strings.ToUpper(strings.TrimSpace(form.Code))
	form.Name = strings.TrimSpace(form.Name)
	if form.DiscountType == "percent" && form.DiscountValue > 99 {
		return models.Promotion{}, web.Invalid("discount_value", "Diskon persentase maksimal 99%.")
	}
	if form.DiscountType == "fixed" && form.DiscountValue >= 1_000_000_000_000_000 {
		return models.Promotion{}, web.Invalid("discount_value", "Nominal diskon terlalu besar.")
	}
	if form.Kind == "bogo" {
		if form.BuyQuantity < 1 || form.FreeQuantity < 1 || form.BuyQuantity > 1_000_000 || form.FreeQuantity > 1_000_000 {
			return models.Promotion{}, web.Invalid("buy_quantity", "Jumlah beli dan gratis harus antara 1 dan 1.000.000 unit.")
		}
		form.DiscountValue = 1
	} else {
		form.BuyQuantity, form.FreeQuantity = 0, 0
		form.CategoryID = nil
		form.CustomerOnly = false
	}
	if form.CategoryID != nil && *form.CategoryID > 0 {
		valid, err := db.Table("categories").WhereEq("id", *form.CategoryID).WhereEq("business_id", outlet.BusinessID).Exists(r)
		if err != nil {
			return models.Promotion{}, web.Fail(err)
		}
		if !valid {
			return models.Promotion{}, web.Invalid("category_id", "Kategori promo tidak tersedia.")
		}
	} else {
		form.CategoryID = nil
	}
	if form.OutletID != nil && *form.OutletID > 0 {
		valid, err := db.Table("outlets").WhereEq("id", *form.OutletID).WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).Exists(r)
		if err != nil {
			return models.Promotion{}, web.Fail(err)
		}
		if !valid {
			return models.Promotion{}, web.Invalid("outlet_id", "Outlet promo tidak tersedia.")
		}
		allowed, err := models.HasPermissionAtOutlet(r, user.ID, *form.OutletID, "promotions.manage")
		if err != nil {
			return models.Promotion{}, web.Fail(err)
		}
		if !allowed {
			return models.Promotion{}, web.Invalid("outlet_id", "Anda tidak memiliki izin mengelola promosi pada outlet tersebut.")
		}
	} else {
		form.OutletID = nil
		outlets, err := db.Table("outlets").WhereEq("business_id", outlet.BusinessID).WhereEq("is_active", true).Get[models.Outlet](r)
		if err != nil {
			return models.Promotion{}, web.Fail(err)
		}
		for _, candidate := range outlets {
			allowed, err := models.HasPermissionAtOutlet(r, user.ID, candidate.ID, "promotions.manage")
			if err != nil {
				return models.Promotion{}, web.Fail(err)
			}
			if !allowed {
				return models.Promotion{}, web.Invalid("outlet_id", "Promosi semua outlet memerlukan izin mengelola promosi pada setiap outlet aktif.")
			}
		}
	}
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		location = time.FixedZone("Asia/Jakarta", 7*60*60)
	}
	startsAt, err := parseDateTime(form.StartsAt, location)
	if err != nil {
		return models.Promotion{}, web.Invalid("starts_at", "Tanggal mulai tidak valid.")
	}
	endsAt, err := parseDateTime(form.EndsAt, location)
	if err != nil {
		return models.Promotion{}, web.Invalid("ends_at", "Tanggal akhir tidak valid.")
	}
	if startsAt != nil && endsAt != nil && endsAt.Before(*startsAt) {
		return models.Promotion{}, web.Invalid("ends_at", "Tanggal akhir harus setelah tanggal mulai.")
	}
	duplicate := db.Table("promotions").WhereEq("business_id", outlet.BusinessID).WhereEq("code", form.Code)
	if id > 0 {
		duplicate = duplicate.Where("id", "<>", id)
	}
	if exists, err := duplicate.Exists(r); err != nil {
		return models.Promotion{}, web.Fail(err)
	} else if exists {
		return models.Promotion{}, web.Invalid("code", "Kode promo sudah digunakan di bisnis ini.")
	}
	return models.Promotion{BusinessID: outlet.BusinessID, OutletID: form.OutletID, CreatedBy: user.ID,
		Code: form.Code, Name: form.Name, DiscountType: form.DiscountType, Kind: form.Kind, DiscountValue: form.DiscountValue,
		MinimumSubtotal: form.MinimumSubtotal, CategoryID: form.CategoryID, CustomerOnly: form.CustomerOnly,
		BuyQuantity: form.BuyQuantity, FreeQuantity: form.FreeQuantity, MaximumUses: form.MaximumUses,
		StartsAt: startsAt, EndsAt: endsAt, IsActive: form.IsActive}, nil
}

func sameOptionalInt64(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func parseDateTime(value *string, location *time.Location) (*time.Time, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	parsed, err := time.ParseInLocation("2006-01-02T15:04", *value, location)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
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
	allowed, err := models.HasPermissionAtOutlet(r, user.ID, outlet.ID, "promotions.manage")
	if err != nil {
		return nil, models.Outlet{}, web.Fail(err)
	}
	if !allowed {
		return nil, models.Outlet{}, web.Abort(403)
	}
	return user, outlet, nil
}

func stringPtr(value string) *string { return &value }

type promotionError struct{ field, message string }

func (e promotionError) Error() string { return e.message }
