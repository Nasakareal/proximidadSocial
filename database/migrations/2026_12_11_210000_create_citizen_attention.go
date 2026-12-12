package migrations

import (
	"context"
	"go.laravel.com/db"
)

func createCitizenAttention(ctx context.Context) error {
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS citizen_conversations (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 contact_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
 phone_payload TEXT NOT NULL,
 status ENUM('nueva','en_atencion','cerrada') NOT NULL DEFAULT 'nueva',
 category ENUM('general','especializada','talleres','seguimiento','personal') NOT NULL DEFAULT 'general',
 assigned_user_id BIGINT NULL,
 last_inbound BIGINT NOT NULL DEFAULT 0, last_menu BIGINT NOT NULL DEFAULT 0,
 auto_opt_out BOOLEAN NOT NULL DEFAULT FALSE,
 updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
 KEY citizen_status(status,updated_at), KEY citizen_assigned(assigned_user_id,status)
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`CREATE TABLE IF NOT EXISTS citizen_messages (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 conversation_id BIGINT UNSIGNED NOT NULL,
 external_id VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NULL UNIQUE,
 direction ENUM('in','out') NOT NULL, kind VARCHAR(32) NOT NULL,
 payload MEDIUMTEXT NOT NULL, state ENUM('received','pending','accepted','failed','uncertain') NOT NULL,
 actor_id BIGINT NULL, occurred BIGINT NOT NULL,
 KEY citizen_messages_conversation(conversation_id,id),
 FOREIGN KEY(conversation_id) REFERENCES citizen_conversations(id) ON DELETE RESTRICT
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`INSERT INTO permissions(name,display_name,description,module,is_active,created_at,updated_at) VALUES
 ('atencion_ciudadana.ver','Consultar atención ciudadana','Consulta solicitudes asignadas.','atencion_ciudadana',1,NOW(),NOW()),
 ('atencion_ciudadana.ver_todas','Consultar todas las solicitudes','Incluye solicitudes nuevas sin asignar.','atencion_ciudadana',1,NOW(),NOW()),
 ('atencion_ciudadana.datos_sensibles','Consultar conversaciones privadas','Autoriza abrir mensajes y teléfonos.','atencion_ciudadana',1,NOW(),NOW()),
 ('atencion_ciudadana.responder','Responder WhatsApp','Requiere acceso confidencial y ventana de atención.','atencion_ciudadana',1,NOW(),NOW()),
 ('atencion_ciudadana.asignar','Tomar solicitudes','Permite tomar una solicitud no asignada; requiere consulta global.','atencion_ciudadana',1,NOW(),NOW()),
 ('atencion_ciudadana.cerrar','Cerrar solicitudes','Permite concluir o reabrir solicitudes autorizadas.','atencion_ciudadana',1,NOW(),NOW())
 ON DUPLICATE KEY UPDATE name=permissions.name`,
	} {
		if _, err := db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
