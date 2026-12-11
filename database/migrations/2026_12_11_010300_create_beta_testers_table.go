package migrations

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
)

func createBetaTestersTable(ctx context.Context) error {
	userIDType, err := db.SelectOne[string](ctx, `SELECT COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='users' AND COLUMN_NAME='id'`)
	if err != nil {
		return err
	}
	userIDType = strings.ToLower(strings.TrimSpace(userIDType))
	switch userIDType {
	case "bigint", "bigint unsigned", "int", "int unsigned":
	default:
		return fmt.Errorf("unsupported users.id column type: %s", userIDType)
	}
	_, err = db.Exec(ctx, fmt.Sprintf(`CREATE TABLE beta_testers (
id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
user_id %s NOT NULL,
is_active TINYINT(1) NOT NULL DEFAULT 1,
expires_at DATETIME NOT NULL,
activity_limit INT UNSIGNED NOT NULL DEFAULT 100,
storage_limit_bytes BIGINT UNSIGNED NOT NULL DEFAULT 52428800,
created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
PRIMARY KEY(id), UNIQUE KEY beta_testers_user_unique(user_id),
KEY beta_testers_active_expiry_idx(is_active,expires_at),
CONSTRAINT beta_testers_user_fk FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`, userIDType))
	return err
}
