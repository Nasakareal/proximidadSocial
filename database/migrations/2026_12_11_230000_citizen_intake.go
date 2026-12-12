package migrations

import (
	"context"
	"go.laravel.com/db"
)

func citizenIntake(ctx context.Context) error {
	n, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name='citizen_conversations' AND column_name='submitted'`)
	if err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	_, err = db.Exec(ctx, `ALTER TABLE citizen_conversations ADD COLUMN submitted BOOLEAN NOT NULL DEFAULT TRUE, ADD INDEX citizen_intake(submitted,status,updated_at)`)
	return err
}
