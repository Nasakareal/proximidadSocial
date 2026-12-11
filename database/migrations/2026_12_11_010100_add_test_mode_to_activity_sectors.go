package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addTestModeToActivitySectors(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE activity_sectors
ADD COLUMN is_test TINYINT(1) NOT NULL DEFAULT 0 AFTER is_active,
ADD KEY activity_sectors_test_active_idx (is_test, is_active)`)
	return err
}
