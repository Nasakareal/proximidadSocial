package migrations

import (
	"context"

	"go.laravel.com/db"
)

func distinguishAdministratorRoleNames(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		UPDATE roles
		SET display_name = CASE name
			WHEN 'super_admin' THEN 'Superadministrador'
			WHEN 'administrativo' THEN 'Administrador'
		END,
		updated_at = NOW()
		WHERE name IN ('super_admin', 'administrativo')
	`)

	return err
}
