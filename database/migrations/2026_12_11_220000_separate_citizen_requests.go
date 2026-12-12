package migrations

import (
	"context"
	"go.laravel.com/db"
)

func separateCitizenRequests(ctx context.Context) error {
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS citizen_contacts (
            contact_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL PRIMARY KEY,
            auto_opt_out BOOLEAN NOT NULL DEFAULT FALSE
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`INSERT IGNORE INTO citizen_contacts(contact_hash,auto_opt_out)
         SELECT contact_hash,MAX(auto_opt_out) FROM citizen_conversations GROUP BY contact_hash`,
	} {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	n, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema=DATABASE() AND table_name='citizen_conversations' AND index_name='contact_hash' AND non_unique=0`)
	if err != nil {
		return err
	}
	if n > 0 {
		_, err = db.Exec(ctx, `ALTER TABLE citizen_conversations DROP INDEX contact_hash, ADD INDEX citizen_contact_history(contact_hash,id), ADD COLUMN active_contact_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin GENERATED ALWAYS AS (CASE WHEN status='cerrada' THEN NULL ELSE contact_hash END) STORED, ADD UNIQUE INDEX citizen_one_open(active_contact_hash)`)
		if err != nil {
			return err
		}
	}
	return nil
}
