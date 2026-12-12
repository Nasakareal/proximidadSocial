package migrations

import (
	"context"
	"go.laravel.com/db"
)

func createPoaGoals(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE IF NOT EXISTS poa_goals (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 title VARCHAR(180) NOT NULL, description VARCHAR(1000) NOT NULL DEFAULT '',
 metric ENUM('activities','attendees','children','students','municipalities') NOT NULL,
 target INT UNSIGNED NOT NULL, start_date DATE NOT NULL, end_date DATE NOT NULL,
 start_utc DATETIME NOT NULL, end_utc DATETIME NOT NULL,
 municipality VARCHAR(120) NOT NULL DEFAULT '', sector_id BIGINT UNSIGNED NULL, activity_type_id BIGINT UNSIGNED NULL,
 archived_at DATETIME NULL, created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 KEY poa_goals_period_idx (start_date,end_date),
 FOREIGN KEY (sector_id) REFERENCES activity_sectors(id) ON DELETE RESTRICT,
 FOREIGN KEY (activity_type_id) REFERENCES activity_types(id) ON DELETE RESTRICT,
 CHECK (target > 0), CHECK (end_date >= start_date)
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`)
	return err
}
