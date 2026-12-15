package migrations

import (
	"context"
	"errors"

	"go.laravel.com/db"
)

func enforceSingleUserRole(ctx context.Context) error {
	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM (
			SELECT user_id
			FROM role_user
			GROUP BY user_id
			HAVING COUNT(*) > 1
		) AS duplicates
	`)

	if err != nil {
		return err
	}

	if count > 0 {
		return errors.New("existen usuarios con multiples roles")
	}

	_, err = db.Exec(ctx, `
		ALTER TABLE role_user
		ADD CONSTRAINT role_user_user_id_unique
		UNIQUE (user_id)
	`)

	return err
}
