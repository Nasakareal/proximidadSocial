package migrations

import (
	"context"
	"fmt"
	"go.laravel.com/db"
	"strings"
)

func createPersonal(ctx context.Context) error {
	userType, err := db.SelectOne[string](ctx, `SELECT COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='users' AND COLUMN_NAME='id'`)
	if err != nil {
		return err
	}
	userType = strings.ToLower(strings.TrimSpace(userType))
	switch userType {
	case "bigint", "bigint unsigned", "int", "int unsigned":
	default:
		return fmt.Errorf("unsupported users.id column type")
	}
	q := `CREATE TABLE IF NOT EXISTS personals (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 record_key CHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
 user_id USER_ID_TYPE NULL UNIQUE,
 nombre VARCHAR(120) NOT NULL, ap_paterno VARCHAR(100) NOT NULL DEFAULT '', ap_materno VARCHAR(100) NOT NULL DEFAULT '',
 grado VARCHAR(100) NOT NULL DEFAULT '', puesto VARCHAR(150) NOT NULL DEFAULT '', area VARCHAR(150) NOT NULL DEFAULT '', turno VARCHAR(80) NOT NULL DEFAULT '',
 categoria VARCHAR(32) NOT NULL, estatus VARCHAR(32) NOT NULL,
 employee_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL UNIQUE,
 curp_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL UNIQUE,
 payload MEDIUMTEXT NOT NULL, revision BIGINT NOT NULL DEFAULT 1,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 deleted_at DATETIME NULL,
 KEY personal_status(estatus,deleted_at), KEY personal_names(ap_paterno,ap_materno,nombre),
 FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE SET NULL
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`
	if _, err = db.Exec(ctx, strings.ReplaceAll(q, "USER_ID_TYPE", userType)); err != nil {
		return err
	}
	for _, table := range []string{"personal_asignacions", "personal_contactos", "personal_documentos", "personal_domicilios", "personal_emergencias", "personal_fotos", "personal_incidencias", "personal_licencias"} {
		q = fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 personal_id BIGINT UNSIGNED NOT NULL,
 record_key CHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
 payload MEDIUMTEXT NOT NULL,
 attachment MEDIUMTEXT NULL,
 revision BIGINT NOT NULL DEFAULT 1,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 deleted_at DATETIME NULL,
 KEY personal_records(personal_id,deleted_at,id),
 FOREIGN KEY(personal_id) REFERENCES personals(id) ON DELETE RESTRICT
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`, table)
		if _, err = db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func seedPersonalPermissions(ctx context.Context) error {
	for _, p := range [][2]string{{"ver", "Consultar directorio de personal"}, {"datos_sensibles", "Consultar expediente privado"}, {"crear", "Registrar personal"}, {"editar", "Modificar expediente"}, {"archivar", "Archivar o restaurar personal"}, {"vincular", "Vincular cuenta institucional"}, {"asignaciones", "Consultar asignaciones"}, {"contactos", "Consultar contactos"}, {"domicilios", "Consultar domicilios"}, {"emergencias", "Consultar contactos de emergencia"}, {"documentos", "Consultar documentos"}, {"fotos", "Consultar fotografías"}, {"incidencias", "Consultar incidencias"}, {"licencias", "Consultar licencias"}, {"archivos", "Descargar archivos privados"}} {
		if _, err := db.Exec(ctx, `INSERT INTO permissions(name,display_name,description,module,is_active,created_at,updated_at) VALUES (?,?,?,'personal',1,NOW(),NOW()) ON DUPLICATE KEY UPDATE name=permissions.name`, "personal."+p[0], p[1], p[1]+". Requiere acceso al módulo; las modificaciones requieren permiso adicional."); err != nil {
			return err
		}
	}
	return nil
}
