package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addTurnoToUsers(ctx context.Context) error {
	if _, err := db.Exec(ctx, `
		ALTER TABLE users
		ADD COLUMN turno VARCHAR(80) NOT NULL DEFAULT '' AFTER email,
		ADD KEY users_turno_idx (turno)
	`); err != nil {
		return err
	}

	_, err := db.Exec(ctx, `
		UPDATE users u
		INNER JOIN personals p ON p.user_id = u.id AND p.deleted_at IS NULL
		SET u.turno = p.turno
		WHERE p.turno <> ''
	`)
	return err
}
