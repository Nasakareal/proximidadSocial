package migrations

import (
	"context"
	"go.laravel.com/db"
)

func createActivityPhotosTable(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE activity_photos (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    activity_id BIGINT UNSIGNED NOT NULL,
    storage_path VARCHAR(500) NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    size_bytes BIGINT UNSIGNED NOT NULL,
    created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
    PRIMARY KEY (id),
    KEY activity_photos_activity_idx (activity_id),
    CONSTRAINT activity_photos_activity_fk FOREIGN KEY (activity_id) REFERENCES activities(id) ON DELETE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`)
	return err
}
