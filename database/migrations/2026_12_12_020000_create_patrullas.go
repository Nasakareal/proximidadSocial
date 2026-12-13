package migrations

import (
	"context"
	"go.laravel.com/db"
)

func createPatrullas(ctx context.Context) error {
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS patrullas (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 numero_economico VARCHAR(32) NOT NULL UNIQUE,
 tipo VARCHAR(50) NOT NULL,
 marca VARCHAR(80) NOT NULL DEFAULT '', linea VARCHAR(80) NOT NULL DEFAULT '', modelo SMALLINT UNSIGNED NULL,
 placas VARCHAR(24) NULL UNIQUE, serie VARCHAR(40) NULL UNIQUE, color VARCHAR(60) NOT NULL DEFAULT '', no_motor VARCHAR(80) NOT NULL DEFAULT '',
 observaciones TEXT NOT NULL, foto MEDIUMTEXT NULL, foto_mime VARCHAR(40) NULL,
 resguardo_pdf MEDIUMTEXT NULL, resguardo_archivo VARCHAR(240) NULL, resguardo_nombre VARCHAR(200) NOT NULL DEFAULT '',
 turno VARCHAR(80) NOT NULL DEFAULT '', activa BOOLEAN NOT NULL DEFAULT TRUE,
 revision BIGINT NOT NULL DEFAULT 1,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 KEY patrullas_activa(activa,numero_economico)
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS patrulla_fotos (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 patrulla_id BIGINT UNSIGNED NOT NULL, foto MEDIUMTEXT NOT NULL, mime VARCHAR(40) NOT NULL,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 FOREIGN KEY(patrulla_id) REFERENCES patrullas(id) ON DELETE RESTRICT, KEY patrulla_galeria(patrulla_id,id)
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
	} {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func seedPatrullasPermissions(ctx context.Context) error {
	for _, p := range [][2]string{{"ver", "Consultar inventario vehicular"}, {"crear", "Registrar patrullas"}, {"editar", "Editar ficha vehicular"}, {"estatus", "Activar y desactivar patrullas"}, {"archivos", "Consultar fotografías y resguardos"}, {"gestionar_archivos", "Gestionar fotografías y resguardos"}} {
		if _, err := db.Exec(ctx, `INSERT INTO permissions(name,display_name,description,module,is_active,created_at,updated_at) VALUES (?,?,?,'patrullas',1,NOW(),NOW()) ON DUPLICATE KEY UPDATE name=permissions.name`, "patrullas."+p[0], p[1], p[1]); err != nil {
			return err
		}
	}
	return nil
}
