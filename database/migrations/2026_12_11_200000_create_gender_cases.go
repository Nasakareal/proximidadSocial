package migrations

import (
	"context"
	"fmt"
	"go.laravel.com/db"
	"strings"
)

func createGenderCases(ctx context.Context) error {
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
	for _, query := range []string{
		`CREATE TABLE IF NOT EXISTS gender_cases (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 folio VARCHAR(48) NOT NULL UNIQUE,
 status ENUM('nuevo','en_seguimiento','canalizado','concluido') NOT NULL DEFAULT 'nuevo',
 urgency ENUM('sin_valorar','ordinaria','prioritaria','inmediata') NOT NULL DEFAULT 'sin_valorar',
 source ENUM('presencial','telefono','whatsapp','institucion','otro') NOT NULL,
 assigned_user_id USER_ID_TYPE NULL, created_by USER_ID_TYPE NULL,
 payload MEDIUMTEXT NOT NULL, revision INT UNSIGNED NOT NULL DEFAULT 1,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 KEY gender_cases_assigned (assigned_user_id,status,id), KEY gender_cases_status (status,id),
 FOREIGN KEY (assigned_user_id) REFERENCES users(id) ON DELETE SET NULL,
 FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS gender_case_events (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY, case_id BIGINT UNSIGNED NOT NULL,
 kind ENUM('seguimiento','canalizacion','medida','valoracion','cita','cierre','reapertura','actualizacion','asignacion') NOT NULL,
 payload MEDIUMTEXT NOT NULL, created_by USER_ID_TYPE NULL,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 KEY gender_case_events_case (case_id,id),
 FOREIGN KEY (case_id) REFERENCES gender_cases(id) ON DELETE RESTRICT,
 FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
	} {
		if _, err := db.Exec(ctx, strings.ReplaceAll(query, "USER_ID_TYPE", userType)); err != nil {
			return err
		}
	}
	return nil
}

func seedGenderPermissions(ctx context.Context) error {
	_, err := db.Exec(ctx, `INSERT INTO permissions (name,display_name,description,module,is_active,created_at,updated_at) VALUES
 ('violencia_genero.ver','Consultar expedientes asignados','Consulta folios y estados de sus casos asignados.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.ver_todos','Consultar todos los expedientes','Amplía alcance a todos los casos; requiere permiso de consulta.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.datos_sensibles','Consultar información confidencial','Permite abrir contenido cifrado de expedientes autorizados.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.crear','Registrar expediente','Requiere consulta y acceso confidencial.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.editar','Actualizar expediente','Requiere acceso confidencial y alcance del expediente.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.seguimiento','Registrar seguimiento','Permite añadir intervenciones y citas.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.canalizar','Registrar canalización','Permite añadir canalizaciones a instituciones.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.valorar','Registrar valoración y medidas','Permite registrar valoración humana y medidas emitidas.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.cerrar','Cerrar o reabrir expediente','Requiere motivo y acceso confidencial.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.asignar','Asignar responsables','Requiere consulta global y acceso confidencial.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.estadisticas','Consultar indicadores','Consulta totales agregados dentro del alcance permitido.','violencia_genero',1,NOW(),NOW()),
 ('violencia_genero.auditoria','Consultar auditoría confidencial','Consulta accesos y cambios sin contenido de expedientes.','violencia_genero',1,NOW(),NOW())
 ON DUPLICATE KEY UPDATE name=permissions.name`)
	return err
}
