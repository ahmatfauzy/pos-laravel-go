package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

func database(ctx context.Context) error {
	return SeedBase(ctx)
}

func SeedBase(ctx context.Context) error {
	permissions := []models.Permission{
		{Name: "View dashboard", Key: "dashboard.view"},
		{Name: "Use point of sale", Key: "pos.sell"},
		{Name: "View sales", Key: "sales.view"},
		{Name: "Apply manual sales discounts", Key: "sales.discount"},
		{Name: "Refund sales", Key: "sales.refund"},
		{Name: "Void sales", Key: "sales.void"},
		{Name: "View products", Key: "products.view"},
		{Name: "Manage products", Key: "products.manage"},
		{Name: "Manage categories", Key: "categories.manage"},
		{Name: "View inventory", Key: "inventory.view"},
		{Name: "Manage inventory", Key: "inventory.manage"},
		{Name: "View purchasing", Key: "purchasing.view"},
		{Name: "Manage purchasing", Key: "purchasing.manage"},
		{Name: "Receive goods", Key: "purchasing.receive"},
		{Name: "View suppliers", Key: "suppliers.view"},
		{Name: "Manage suppliers", Key: "suppliers.manage"},
		{Name: "Manage customers", Key: "customers.manage"},
		{Name: "View customers", Key: "customers.view"},
		{Name: "Manage promotions", Key: "promotions.manage"},
		{Name: "Manage cashier shifts", Key: "shifts.manage"},
		{Name: "Manage cash movements", Key: "cash.manage"},
		{Name: "View operational expenses", Key: "expenses.view"},
		{Name: "Request operational expenses", Key: "expenses.manage"},
		{Name: "Approve operational expenses", Key: "expenses.approve"},
		{Name: "View outlets", Key: "outlets.view"},
		{Name: "Manage outlets", Key: "outlets.manage"},
		{Name: "View users", Key: "users.view"},
		{Name: "Manage users", Key: "users.manage"},
		{Name: "Manage roles and permissions", Key: "roles.manage"},
		{Name: "View reports", Key: "reports.view"},
		{Name: "Manage settings", Key: "settings.manage"},
		{Name: "View audit log", Key: "audit.view"},
	}

	permissionIDs := make(map[string]int64, len(permissions))
	for _, permission := range permissions {
		found, err := model.Query[models.Permission]().WhereEq("key", permission.Key).First(ctx)
		if err == nil {
			permissionIDs[permission.Key] = found.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		if err := model.Create(ctx, &permission); err != nil {
			return err
		}
		permissionIDs[permission.Key] = permission.ID
	}

	all := make([]string, 0, len(permissions))
	for _, permission := range permissions {
		all = append(all, permission.Key)
	}

	roles := []struct {
		role        models.Role
		permissions []string
	}{
		{models.Role{Name: "Owner", Slug: "owner", IsSystem: true}, all},
		{models.Role{Name: "Admin", Slug: "admin", IsSystem: true}, all},
		{models.Role{Name: "Manager", Slug: "manager", IsSystem: true}, []string{
			"dashboard.view", "sales.view", "sales.discount", "sales.refund", "products.view", "inventory.view", "purchasing.view",
			"purchasing.receive", "suppliers.view", "customers.manage", "shifts.manage", "cash.manage", "expenses.view", "expenses.manage", "expenses.approve", "outlets.view",
			"customers.view", "users.view", "reports.view", "audit.view",
		}},
		{models.Role{Name: "Cashier", Slug: "cashier", IsSystem: true}, []string{
			"dashboard.view", "pos.sell", "sales.view", "customers.view", "shifts.manage", "expenses.view", "expenses.manage",
		}},
		{models.Role{Name: "Warehouse Staff", Slug: "warehouse", IsSystem: true}, []string{
			"products.view", "inventory.view", "inventory.manage", "purchasing.view", "purchasing.receive", "suppliers.view",
		}},
	}

	for _, item := range roles {
		role, err := model.Query[models.Role]().WhereEq("slug", item.role.Slug).First(ctx)
		if err != nil && !db.IsNotFound(err) {
			return err
		}
		if db.IsNotFound(err) {
			role = item.role
			if err := model.Create(ctx, &role); err != nil {
				return err
			}
		}

		for _, key := range item.permissions {
			permissionID := permissionIDs[key]
			exists, err := db.Table("role_permissions").
				WhereEq("role_id", role.ID).
				WhereEq("permission_id", permissionID).
				Exists(ctx)
			if err != nil {
				return err
			}
			if exists {
				continue
			}
			relation := models.RolePermission{RoleID: role.ID, PermissionID: permissionID}
			if err := model.Create(ctx, &relation); err != nil {
				return err
			}
		}
	}

	return nil
}
