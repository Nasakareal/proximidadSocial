package services

import (
	"context"

	"go.laravel.com/db"
)

func IsSuperAdmin(ctx context.Context, userID int64) (bool, error) {
	if userID <= 0 {
		return false, nil
	}

	allowed, err := db.Table("role_user").
		Join("roles", "roles.id", "=", "role_user.role_id").
		Where("role_user.user_id", "=", userID).
		WhereIn("roles.name", []any{"super_admin", BetaTesterRole}).
		Where("roles.is_active", "=", true).
		Exists(ctx)

	if err != nil {
		return false, err
	}

	return allowed, nil
}

func IsProtectedUser(ctx context.Context, userID int64) (bool, error) {
	if userID <= 0 {
		return false, nil
	}

	protected, err := db.Table("role_user").
		Join("roles", "roles.id", "=", "role_user.role_id").
		Where("role_user.user_id", "=", userID).
		Where("roles.name", "=", "super_admin").
		Exists(ctx)

	if err != nil {
		return false, err
	}

	return protected, nil
}

func IsProtectedRole(ctx context.Context, roleID int64) (bool, error) {
	if roleID <= 0 {
		return false, nil
	}

	protected, err := db.Table("roles").
		Where("id", "=", roleID).
		WhereIn("name", []any{"super_admin", BetaTesterRole}).
		Exists(ctx)

	if err != nil {
		return false, err
	}

	return protected, nil
}
