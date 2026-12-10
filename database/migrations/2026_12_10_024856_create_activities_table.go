package migrations

import (
	"context"
	"fmt"
	"go.laravel.com/db"
	"strings"
)

func createActivitiesTable(ctx context.Context) error {
	userIDType, err := db.SelectOne[string](ctx, `SELECT COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND COLUMN_NAME = 'id'`)
	if err != nil {
		return err
	}
	userIDType = strings.ToLower(strings.TrimSpace(userIDType))
	switch userIDType {
	case "bigint", "bigint unsigned", "int", "int unsigned":
	default:
		return fmt.Errorf("unsupported users.id column type: %s", userIDType)
	}
	_, err = db.Exec(ctx, fmt.Sprintf(`CREATE TABLE activities (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    user_id %s NOT NULL,
    updated_by %s NULL,
    deleted_by %s NULL,
    sector_id BIGINT UNSIGNED NOT NULL,
    activity_type_id BIGINT UNSIGNED NOT NULL,
    activity_at DATETIME(6) NOT NULL,
    status ENUM('programada', 'realizada', 'cancelada', 'pospuesta') NOT NULL DEFAULT 'realizada',
    municipality VARCHAR(120) NOT NULL,
    place VARCHAR(500) NOT NULL,
    liaison VARCHAR(255) NULL,
    description TEXT NOT NULL,
    attendees INT UNSIGNED NULL,
    children INT UNSIGNED NULL,
    students INT UNSIGNED NULL,
    attendance_notes TEXT NULL,
    agreements TEXT NULL,
    contact TEXT NULL,
    latitude DECIMAL(9,6) NULL,
    longitude DECIMAL(9,6) NULL,
    location_source ENUM('gps', 'manual') NULL,
    location_accuracy_m DECIMAL(10,2) NULL,
    date_override_reason VARCHAR(500) NULL,
    location_override_reason VARCHAR(500) NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
    deleted_at DATETIME(6) NULL,
    deletion_reason VARCHAR(500) NULL,
    PRIMARY KEY (id),
    KEY activities_owner_date_idx (user_id, deleted_at, activity_at),
    KEY activities_date_idx (deleted_at, activity_at),
    KEY activities_sector_idx (sector_id),
    KEY activities_type_idx (activity_type_id),
    KEY activities_municipality_idx (municipality),
    KEY activities_status_idx (status),
    CONSTRAINT activities_user_fk FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT activities_updated_by_fk FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT activities_deleted_by_fk FOREIGN KEY (deleted_by) REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT activities_sector_fk FOREIGN KEY (sector_id) REFERENCES activity_sectors(id) ON DELETE RESTRICT,
    CONSTRAINT activities_type_fk FOREIGN KEY (activity_type_id) REFERENCES activity_types(id) ON DELETE RESTRICT,
    CONSTRAINT activities_lat_chk CHECK (latitude BETWEEN -90 AND 90),
    CONSTRAINT activities_lon_chk CHECK (longitude BETWEEN -180 AND 180),
    CONSTRAINT activities_location_pair_chk CHECK ((latitude IS NULL AND longitude IS NULL AND location_source IS NULL AND location_accuracy_m IS NULL) OR (latitude IS NOT NULL AND longitude IS NOT NULL AND location_source IS NOT NULL)),
    CONSTRAINT activities_accuracy_chk CHECK (location_accuracy_m >= 0),
    CONSTRAINT activities_deleted_chk CHECK ((deleted_at IS NULL AND deletion_reason IS NULL) OR (deleted_at IS NOT NULL AND deletion_reason IS NOT NULL))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`, userIDType, userIDType, userIDType))
	return err
}
