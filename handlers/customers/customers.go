package customers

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

type Search struct {
	Q string `json:"q"`
}

type Form struct {
	Name             string  `json:"name"`
	Email            *string `json:"email"`
	Phone            *string `json:"phone"`
	MembershipNumber *string `json:"membership_number"`
	IsActive         bool    `json:"is_active"`
}

type CustomerStats struct {
	CustomerID       int64 `json:"customer_id"`
	TransactionCount int64 `json:"transaction_count"`
	TotalSpent       int64 `json:"total_spent"`
}

type CustomerRefunds struct {
	CustomerID  int64 `json:"customer_id"`
	TotalRefund int64 `json:"total_refund"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(32)),
		rule.Field(&f.MembershipNumber, rule.Max(64)),
	)
}

func Index(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "customers.view")
	if denied != nil {
		return denied
	}
	filters, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	query := db.Table("customers").WhereEq("business_id", outlet.BusinessID)
	if term := strings.TrimSpace(filters.Q); term != "" {
		pattern := "%" + term + "%"
		query = query.WhereGroup(func(group *db.Query) *db.Query {
			return group.WhereLike("name", pattern, false).OrWhereLike("phone", pattern, false).OrWhereLike("email", pattern, false).OrWhereLike("membership_number", pattern, false)
		})
	}
	page, err := query.OrderBy("name").Paginate[models.Customer](r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	items := page.Items()
	customerIDs := make([]int64, 0, len(items))
	for _, customer := range items {
		customerIDs = append(customerIDs, customer.ID)
	}
	statsByCustomer := make(map[int64]CustomerStats, len(customerIDs))
	if len(customerIDs) > 0 {
		stats, err := db.Table("sales").WhereEq("business_id", outlet.BusinessID).WhereIn("customer_id", customerIDs).
			WhereIn("status", []string{"completed", "partially_returned", "returned"}).
			Select("customer_id").SelectRaw("count(*) as transaction_count").SelectRaw("sum(total) as total_spent").GroupBy("customer_id").Get[CustomerStats](r)
		if err != nil {
			return web.Fail(err)
		}
		for _, stat := range stats {
			statsByCustomer[stat.CustomerID] = stat
		}
		refunds, err := db.Table("sale_returns as sr").Join("sales as s", "s.id", "=", "sr.sale_id").
			WhereEq("s.business_id", outlet.BusinessID).WhereIn("s.customer_id", customerIDs).
			WhereIn("s.status", []string{"completed", "partially_returned", "returned"}).
			Select("s.customer_id as customer_id").SelectRaw("sum(sr.amount) as total_refund").GroupBy("s.customer_id").Get[CustomerRefunds](r)
		if err != nil {
			return web.Fail(err)
		}
		for _, refund := range refunds {
			stat := statsByCustomer[refund.CustomerID]
			stat.TotalSpent -= refund.TotalRefund
			if stat.TotalSpent < 0 {
				stat.TotalSpent = 0
			}
			statsByCustomer[refund.CustomerID] = stat
		}
	}
	customers := make([]map[string]any, 0, len(items))
	for _, customer := range items {
		stat := statsByCustomer[customer.ID]
		average := int64(0)
		if stat.TransactionCount > 0 {
			average = stat.TotalSpent / stat.TransactionCount
		}
		customers = append(customers, map[string]any{
			"id": customer.ID, "business_id": customer.BusinessID, "name": customer.Name, "email": customer.Email, "phone": customer.Phone,
			"membership_number": customer.MembershipNumber, "loyalty_points": customer.LoyaltyPoints, "is_active": customer.IsActive,
			"transaction_count": stat.TransactionCount, "segment": customerSegment(stat.TransactionCount),
			"total_spent": stat.TotalSpent, "average_spent": average,
		})
	}
	payload := map[string]any{"data": customers, "links": page.Links(), "total": page.Total()}
	return inertia.Render("Customers/Index", inertia.Props{"customers": payload, "search": filters.Q, "canManage": permitted(r, user.ID, outlet.ID, "customers.manage")})
}

func customerSegment(transactionCount int64) string {
	switch {
	case transactionCount == 0:
		return "prospect"
	case transactionCount == 1:
		return "new"
	default:
		return "returning"
	}
}

func Loyalty(r *web.Request) *web.Response {
	_, outlet, denied := authorize(r, "customers.view")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("customer")
	if err != nil {
		return web.Abort(404)
	}
	customer, err := db.Table("customers").WhereEq("business_id", outlet.BusinessID).Find[models.Customer](r, id)
	if err != nil {
		return web.Abort(404)
	}
	transactions, err := db.Table("loyalty_transactions").WhereEq("business_id", outlet.BusinessID).WhereEq("customer_id", customer.ID).
		OrderByDesc("created_at").Paginate[models.LoyaltyTransaction](r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Customers/Loyalty", inertia.Props{"customer": customer, "transactions": transactions})
}

func Store(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "customers.manage")
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Email, form.Phone, form.MembershipNumber = trim(form.Email), trim(form.Phone), trim(form.MembershipNumber)
	if err := ensureUnique(r, outlet.BusinessID, 0, form.Phone, form.MembershipNumber); err != nil {
		if domain, ok := err.(customerError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	customer := models.Customer{BusinessID: outlet.BusinessID, Name: form.Name, Email: form.Email, Phone: form.Phone, MembershipNumber: form.MembershipNumber, IsActive: true}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &customer); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "customer.created", SubjectType: stringPtr("customer"), SubjectID: &customer.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/customers")
}

func Update(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "customers.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("customer")
	if err != nil {
		return web.Abort(404)
	}
	customer, err := model.Query[models.Customer]().WhereEq("business_id", outlet.BusinessID).Find(r, id)
	if err != nil {
		return web.Abort(404)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Email, form.Phone, form.MembershipNumber = trim(form.Email), trim(form.Phone), trim(form.MembershipNumber)
	if err := ensureUnique(r, outlet.BusinessID, customer.ID, form.Phone, form.MembershipNumber); err != nil {
		if domain, ok := err.(customerError); ok {
			return web.Invalid(domain.field, domain.message)
		}
		return web.Fail(err)
	}
	customer.Name, customer.Email, customer.Phone, customer.MembershipNumber, customer.IsActive = form.Name, form.Email, form.Phone, form.MembershipNumber, form.IsActive
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &customer); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "customer.updated", SubjectType: stringPtr("customer"), SubjectID: &customer.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/customers")
}

func Archive(r *web.Request) *web.Response {
	user, outlet, denied := authorize(r, "customers.manage")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("customer")
	if err != nil {
		return web.Abort(404)
	}
	var customer models.Customer
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		customer, err = model.Query[models.Customer]().WhereEq("business_id", outlet.BusinessID).LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		customer.IsActive = false
		if err := model.Save(ctx, &customer); err != nil {
			return err
		}
		log := models.AuditLog{UserID: &user.ID, OutletID: &outlet.ID, Event: "customer.archived", SubjectType: stringPtr("customer"), SubjectID: &customer.ID}
		return model.Create(ctx, &log)
	})
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.Redirect("/customers")
}

func ensureUnique(ctx context.Context, businessID, customerID int64, phone, membership *string) error {
	for _, field := range []struct {
		name  string
		value *string
		label string
	}{{"phone", phone, "Nomor telepon"}, {"membership_number", membership, "Nomor member"}} {
		if field.value == nil {
			continue
		}
		existing, err := db.Table("customers").WhereEq("business_id", businessID).WhereEq(field.name, *field.value).First[models.Customer](ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if err == nil && existing.ID != customerID {
			return customerError{field.name, field.label + " sudah digunakan pelanggan lain."}
		}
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

func stringPtr(value string) *string { return &value }

type customerError struct{ field, message string }

func (e customerError) Error() string { return e.message }
