package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addTestModeToActivityTypes(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE activity_types
ADD COLUMN is_test TINYINT(1) NOT NULL DEFAULT 0 AFTER is_active,
ADD KEY activity_types_test_active_idx (is_test, is_active)`)
	return err
}
