package migrations

import (
	"context"

	"go.laravel.com/db"
)

func seedBetaTestingAccess(ctx context.Context) error {
	statements := []string{
		`INSERT INTO roles (name, display_name, description, is_active, created_at, updated_at)
VALUES ('beta_tester', 'Evaluador de aplicación', 'Cuenta aislada para evaluación de tiendas móviles.', 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE display_name=VALUES(display_name), description=VALUES(description), is_active=1, updated_at=NOW()`,
		`INSERT INTO activity_sectors (name, is_active, is_test, created_at, updated_at) VALUES
('Demostración comunitaria', 1, 1, NOW(), NOW()),
('Demostración educativa', 1, 1, NOW(), NOW()),
('Demostración preventiva', 1, 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE is_active=1, is_test=1, updated_at=NOW()`,
		`INSERT INTO activity_types (name, is_active, is_test, created_at, updated_at) VALUES
('Reunión vecinal de prueba', 1, 1, NOW(), NOW()),
('Recorrido preventivo de prueba', 1, 1, NOW(), NOW()),
('Taller informativo de prueba', 1, 1, NOW(), NOW()),
('Atención ciudadana de prueba', 1, 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE is_active=1, is_test=1, updated_at=NOW()`,
		`INSERT IGNORE INTO permission_role (role_id, permission_id, created_at, updated_at)
SELECT r.id, p.id, NOW(), NOW()
FROM roles r
JOIN permissions p ON p.name IN (
'actividades.ver', 'actividades.crear', 'actividades.editar', 'actividades.eliminar',
'actividades.fecha_manual', 'actividades.ubicacion_manual', 'actividades.contacto_ver'
)
WHERE r.name='beta_tester'`,
	}

	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
