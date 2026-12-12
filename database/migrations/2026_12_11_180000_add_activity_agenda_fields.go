package migrations

import (
	"context"
	"go.laravel.com/db"
)

func addActivityAgendaFields(ctx context.Context) error {
	_, err := db.Exec(ctx, `ALTER TABLE activities ADD COLUMN scheduled_at DATETIME(6) NULL, ADD COLUMN agenda_note VARCHAR(500) NULL, ADD KEY activities_scheduled_idx (scheduled_at, deleted_at)`)
	return err
}
