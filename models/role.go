package models

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.laravel.com/db"
)

type Role struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Permission struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Key         string    `json:"key"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserRole struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	RoleID    int64     `json:"role_id"`
	OutletID  *int64    `json:"outlet_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type RolePermission struct {
	ID           int64     `json:"id"`
	RoleID       int64     `json:"role_id"`
	PermissionID int64     `json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UserOutlet struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	OutletID  int64     `json:"outlet_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func HasAnyPermission(ctx context.Context, userID int64, key string) (bool, error) {
	return db.Table("user_roles as ur").
		Join("role_permissions as rp", "rp.role_id", "=", "ur.role_id").
		Join("permissions as p", "p.id", "=", "rp.permission_id").
		WhereEq("ur.user_id", userID).
		WhereEq("p.key", key).
		Exists(ctx)
}

func HasPermissionAtOutlet(ctx context.Context, userID, outletID int64, key string) (bool, error) {
	query := func() *db.Query {
		return db.Table("user_roles as ur").
			Join("role_permissions as rp", "rp.role_id", "=", "ur.role_id").
			Join("permissions as p", "p.id", "=", "rp.permission_id").
			WhereEq("ur.user_id", userID).
			WhereEq("p.key", key)
	}

	global, err := query().WhereNull("ur.outlet_id").Exists(ctx)
	if err != nil || global {
		return global, err
	}

	scoped, err := query().WhereEq("ur.outlet_id", outletID).Exists(ctx)
	return scoped, err
}

func CanAccessOutlet(ctx context.Context, userID, outletID int64) (bool, error) {
	global, err := db.Table("user_roles").WhereEq("user_id", userID).WhereNull("outlet_id").Exists(ctx)
	if err != nil || global {
		return global, err
	}

	allowed, err := db.Table("user_outlets").WhereEq("user_id", userID).WhereEq("outlet_id", outletID).Exists(ctx)
	return allowed, err
}

func AccessibleOutlets(ctx context.Context, userID int64) ([]Outlet, error) {
	global, err := db.Table("user_roles").WhereEq("user_id", userID).WhereNull("outlet_id").Exists(ctx)
	if err != nil {
		return nil, err
	}

	query := db.Table("outlets").WhereEq("is_active", true)
	if !global {
		query = query.Join("user_outlets", "user_outlets.outlet_id", "=", "outlets.id").
			WhereEq("user_outlets.user_id", userID).
			Select(
				"outlets.id as id",
				"outlets.business_id as business_id",
				"outlets.code as code",
				"outlets.name as name",
				"outlets.phone as phone",
				"outlets.address as address",
				"outlets.is_active as is_active",
				"outlets.created_at as created_at",
				"outlets.updated_at as updated_at",
			)
	}

	return query.OrderBy("outlets.name").Get[Outlet](ctx)
}

func PermissionKeys(ctx context.Context, userID int64) ([]string, error) {
	type permissionKey struct {
		Key string `json:"key"`
	}

	rows, err := db.Table("user_roles as ur").
		Join("role_permissions as rp", "rp.role_id", "=", "ur.role_id").
		Join("permissions as p", "p.id", "=", "rp.permission_id").
		WhereEq("ur.user_id", userID).
		Select("p.key as key").
		Get[permissionKey](ctx)
	if err != nil {
		return nil, err
	}

	keys := make([]string, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	for _, row := range rows {
		if _, ok := seen[row.Key]; ok {
			continue
		}
		seen[row.Key] = struct{}{}
		keys = append(keys, row.Key)
	}
	slices.Sort(keys)

	return keys, nil
}

func OutletForUser(ctx context.Context, userID, requestedID int64) (Outlet, error) {
	rows, err := AccessibleOutlets(ctx, userID)
	if err != nil {
		return Outlet{}, err
	}
	if len(rows) == 0 {
		return Outlet{}, errors.New("user has no accessible outlet")
	}
	for _, outlet := range rows {
		if outlet.ID == requestedID {
			return outlet, nil
		}
	}
	return rows[0], nil
}
