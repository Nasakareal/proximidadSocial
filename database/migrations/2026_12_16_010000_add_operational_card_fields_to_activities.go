package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addOperationalCardFieldsToActivities(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE activities ADD COLUMN operational_cell VARCHAR(180) NULL AFTER liaison, ADD COLUMN official_unit VARCHAR(180) NULL AFTER operational_cell`)
	return err
}
