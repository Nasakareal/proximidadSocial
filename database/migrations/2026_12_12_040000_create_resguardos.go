package migrations

import (
	"context"
	"fmt"
	"go.laravel.com/db"
)

func createResguardos(ctx context.Context) error {
	for _, t := range [][3]string{{"patrulla_asignaciones", "patrulla_id", "patrullas"}, {"armamento_asignaciones", "armamento_id", "armamentos"}} {
		q := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
   id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
   %s BIGINT UNSIGNED NOT NULL,
   personal_id BIGINT UNSIGNED NOT NULL,
   fecha_asignacion DATE NOT NULL, fecha_devolucion DATE NULL,
   folio VARCHAR(120) NOT NULL DEFAULT '', observaciones TEXT NOT NULL, observaciones_devolucion TEXT NULL,
   nombre_resguardante VARCHAR(340) NOT NULL,
   documento_nombre VARCHAR(240) NULL, documento_pdf MEDIUMTEXT NULL,
   activo_id BIGINT UNSIGNED GENERATED ALWAYS AS (IF(fecha_devolucion IS NULL,%s,NULL)) STORED,
   created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
   UNIQUE KEY resguardo_vigente(activo_id), KEY resguardo_personal(personal_id,fecha_devolucion,id), KEY resguardo_bien(%s,id),
   FOREIGN KEY (%s) REFERENCES %s(id) ON DELETE RESTRICT,
   FOREIGN KEY (personal_id) REFERENCES personals(id) ON DELETE RESTRICT
   ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`, t[0], t[1], t[1], t[1], t[1], t[2])
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func seedResguardosPermissions(ctx context.Context) error {
	for _, p := range [][2]string{{"ver", "Consultar historial de resguardos"}, {"gestionar", "Registrar y cerrar resguardos administrativos"}, {"archivos", "Consultar documentos de resguardo"}} {
		if _, err := db.Exec(ctx, `INSERT INTO permissions(name,display_name,description,module,is_active,created_at,updated_at) VALUES (?,?,?,'resguardos',1,NOW(),NOW()) ON DUPLICATE KEY UPDATE name=permissions.name`, "resguardos."+p[0], p[1], p[1]); err != nil {
			return err
		}
	}
	return nil
}
