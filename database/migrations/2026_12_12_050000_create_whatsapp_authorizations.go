package migrations

import (
	"context"
	"fmt"
	"go.laravel.com/db"
	"strings"
)

func createWhatsappAuthorizations(ctx context.Context) error {
	t, err := db.SelectOne[string](ctx, `SELECT COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='users' AND COLUMN_NAME='id'`)
	if err != nil {
		return err
	}
	t = strings.ToLower(strings.TrimSpace(t))
	switch t {
	case "bigint", "bigint unsigned", "int", "int unsigned":
	default:
		return fmt.Errorf("unsupported users.id type")
	}
	for _, q := range []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS user_whatsapp_authorizations (
 user_id %s NOT NULL PRIMARY KEY, phone VARCHAR(15) CHARACTER SET ascii COLLATE ascii_bin NOT NULL UNIQUE,
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
 FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`, t),
		`CREATE TABLE IF NOT EXISTS whatsapp_institutional_events (
 message_id VARCHAR(255) CHARACTER SET ascii COLLATE ascii_bin NOT NULL PRIMARY KEY,
 user_id BIGINT NOT NULL, command VARCHAR(32) NOT NULL, state VARCHAR(20) NOT NULL DEFAULT 'pending',
 created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP, KEY whatsapp_events_user(user_id,created_at)
 ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
		`INSERT INTO permissions(name,display_name,description,module,is_active,created_at,updated_at) VALUES
 ('usuarios.whatsapp','Autorizar teléfonos institucionales','Permite gestionar números autorizados de usuarios administrables. Requiere editar usuarios.','usuarios',1,NOW(),NOW()),
 ('whatsapp.consultar','Consultar menú institucional por WhatsApp','Habilita el menú para un número autorizado. Cada consulta exige además permisos del módulo.','whatsapp',1,NOW(),NOW())
 ON DUPLICATE KEY UPDATE name=permissions.name`,
	} {
		if _, err = db.Exec(ctx, q); err != nil {
			return err
		}
	}
	return nil
}
