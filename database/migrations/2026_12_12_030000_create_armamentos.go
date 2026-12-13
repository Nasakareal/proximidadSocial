package migrations

import (
	"context"
	"go.laravel.com/db"
)

func createArmamentos(ctx context.Context) error {
	_, err := db.Exec(ctx, `CREATE TABLE IF NOT EXISTS armamentos (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 tipo VARCHAR(50) NOT NULL, clase VARCHAR(80) NOT NULL DEFAULT '', marca VARCHAR(80) NOT NULL DEFAULT '', modelo VARCHAR(80) NOT NULL DEFAULT '',
 matricula VARCHAR(80) NOT NULL UNIQUE, calibre VARCHAR(50) NOT NULL DEFAULT '', cargadores_cantidad INT UNSIGNED NOT NULL DEFAULT 0, cartuchos_cantidad INT UNSIGNED NOT NULL DEFAULT 0,
 estatus VARCHAR(20) NOT NULL DEFAULT 'ACTIVO', observaciones TEXT NOT NULL, revision BIGINT NOT NULL DEFAULT 1,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP, deleted_at DATETIME NULL,
 KEY armamentos_estatus(estatus,deleted_at)
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`)
	return err
}
func seedArmamentosPermissions(ctx context.Context) error {
	for _, p := range [][2]string{{"ver", "Consultar inventario de armamento"}, {"crear", "Registrar armamento"}, {"editar", "Editar ficha de armamento"}, {"estatus", "Cambiar estatus de armamento"}} {
		if _, err := db.Exec(ctx, `INSERT INTO permissions(name,display_name,description,module,is_active,created_at,updated_at) VALUES (?,?,?,'armamentos',1,NOW(),NOW()) ON DUPLICATE KEY UPDATE name=permissions.name`, "armamentos."+p[0], p[1], p[1]); err != nil {
			return err
		}
	}
	return nil
}
