package migrations

import (
	"context"
	"go.laravel.com/db"
)

func mobileSyncPush(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS mobile_activity_submissions (user_id BIGINT UNSIGNED NOT NULL, is_test TINYINT(1) NOT NULL, client_uuid CHAR(36) CHARACTER SET ascii COLLATE ascii_bin NOT NULL, payload_hash CHAR(64) CHARACTER SET ascii NOT NULL, activity_id BIGINT UNSIGNED NULL, captured_at DATETIME(6) NULL, created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6), PRIMARY KEY(user_id,is_test,client_uuid)) ENGINE=InnoDB`,
		`CREATE TABLE IF NOT EXISTS mobile_push_devices (token_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY, fcm_token VARCHAR(1024) CHARACTER SET ascii NOT NULL, session_id BIGINT UNSIGNED NOT NULL, user_id BIGINT UNSIGNED NOT NULL, access_hash CHAR(64) CHARACTER SET ascii NOT NULL, registered_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6), KEY push_session(session_id), KEY push_user(user_id)) ENGINE=InnoDB`,
		`CREATE TABLE IF NOT EXISTS mobile_push_deliveries (token_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL, event_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL, user_id BIGINT UNSIGNED NOT NULL, title VARCHAR(120) NOT NULL, body VARCHAR(255) NOT NULL, sent_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6), PRIMARY KEY(token_hash,event_hash), KEY push_history(user_id,sent_at)) ENGINE=InnoDB`,
	}
	for _, sql := range statements {
		if _, err := db.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}
