package migrations

import (
	"context"
	"go.laravel.com/db"
)

func addAddressToActivitiesTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE activities ADD COLUMN street VARCHAR(180) NULL AFTER place, ADD COLUMN street_number VARCHAR(40) NULL AFTER street, ADD COLUMN neighborhood VARCHAR(180) NULL AFTER street_number`)
	return err
}
