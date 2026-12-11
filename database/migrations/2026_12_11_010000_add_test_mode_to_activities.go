package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addTestModeToActivities(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE activities
ADD COLUMN is_test TINYINT(1) NOT NULL DEFAULT 0 AFTER user_id,
ADD KEY activities_test_owner_date_idx (is_test, user_id, deleted_at, activity_at)`)
	return err
}
