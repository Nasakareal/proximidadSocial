package migrations

import (
	"context"

	"go.laravel.com/db"
)

func normalizeUserTurnos(ctx context.Context) error {
	for _, table := range []string{"users", "personals"} {
		if _, err := db.Exec(ctx, `
			UPDATE `+table+`
			SET turno = CASE UPPER(TRIM(turno))
				WHEN 'A' THEN 'TURNO A'
				WHEN 'TURNO A' THEN 'TURNO A'
				WHEN 'B' THEN 'TURNO B'
				WHEN 'TURNO B' THEN 'TURNO B'
				ELSE ''
			END
		`); err != nil {
			return err
		}
	}

	return nil
}
