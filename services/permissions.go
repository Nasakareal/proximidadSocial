package services

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

func HasPermission(
	ctx context.Context,
	userID int64,
	permission string,
) (bool, error) {
	permission = strings.TrimSpace(permission)

	if userID <= 0 || permission == "" {
		return false, nil
	}

	if IsDeletionPermission(permission) {
		return IsSuperAdmin(ctx, userID)
	}

	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM role_user ru
		INNER JOIN roles r
			ON r.id = ru.role_id
		WHERE ru.user_id = ?
		AND r.is_active = 1
		AND (
			r.name = 'super_admin'
			OR EXISTS (
				SELECT 1
				FROM permission_role pr
				INNER JOIN permissions p
					ON p.id = pr.permission_id
				WHERE pr.role_id = r.id
				AND p.name = ?
				AND p.is_active = 1
			)
		)
	`, userID, permission)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func IsDeletionPermission(permission string) bool {
	parts := strings.SplitN(strings.TrimSpace(permission), ".", 2)
	if len(parts) != 2 {
		return false
	}

	return parts[1] == "eliminar" || strings.HasPrefix(parts[1], "eliminar_")
}

func HasAnyPermission(
	ctx context.Context,
	userID int64,
	permissions ...string,
) (bool, error) {
	if userID <= 0 || len(permissions) == 0 {
		return false, nil
	}

	for _, permission := range permissions {
		allowed, err := HasPermission(
			ctx,
			userID,
			permission,
		)

		if err != nil {
			return false, err
		}

		if allowed {
			return true, nil
		}
	}

	return false, nil
}

func HasAllPermissions(
	ctx context.Context,
	userID int64,
	permissions ...string,
) (bool, error) {
	if userID <= 0 || len(permissions) == 0 {
		return false, nil
	}

	for _, permission := range permissions {
		allowed, err := HasPermission(
			ctx,
			userID,
			permission,
		)

		if err != nil {
			return false, err
		}

		if !allowed {
			return false, nil
		}
	}

	return true, nil
}
