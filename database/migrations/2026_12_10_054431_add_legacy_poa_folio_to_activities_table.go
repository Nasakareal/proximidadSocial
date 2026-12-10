package migrations

import (
	"context"
	"go.laravel.com/db"
)

func addLegacyPoaFolioToActivitiesTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE activities ADD COLUMN legacy_poa_folio INT UNSIGNED NULL, ADD UNIQUE KEY activities_legacy_poa_folio_unique (legacy_poa_folio)`)
	return err
}
