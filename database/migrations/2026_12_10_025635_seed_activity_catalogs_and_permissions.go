package migrations

import (
	"context"
	"go.laravel.com/db"
)

func seedActivityCatalogsAndPermissions(ctx context.Context) error {
	statements := []string{
		`INSERT INTO activity_sectors (name) VALUES
('Social'),
('Empresarial'),
('Educativo'),
('Salud'),
('Gubernamental'),
('Religioso')
ON DUPLICATE KEY UPDATE name = activity_sectors.name`,
		`INSERT INTO activity_types (name) VALUES
('Proximidad e inteligencia social'),
('Reunión de trabajo'),
('Conferencia'),
('Plática'),
('Stand informativo'),
('Campaña Ponte en Guardia'),
('Apoyo social y/o comunitario'),
('Tardes de danzón'),
('Conferencia (2a Jornada Proximidad Violeta)'),
('Campaña Proximidad Violeta'),
('Jornada de Seguridad y Justicia'),
('Campaña Prevención que Educa Seguridad que Protege'),
('Campaña Ponte en Guardia contra la Extorsión'),
('Capacitación'),
('Arranque de campaña (2a Jornada Proximidad Violeta)'),
('Campaña Conociendo a mi Policía'),
('Taller'),
('Tercera Jornada de Seguridad y Justicia'),
('Línea Violeta'),
('Taller informativo'),
('Mesa de trabajo'),
('Campaña Conectando'),
('Campaña Día Naranja'),
('Impulso de la Campaña Ponte en Guardia contra la Trata'),
('Campaña Ponte en Guardia contra la Trata'),
('Campaña Reforestemos Nuestro Futuro'),
('Convención Estatal Las Mujeres Podemos'),
('Entrevista'),
('Arranque de Campaña Prevención que Educa Seguridad que Protege')
ON DUPLICATE KEY UPDATE name = activity_types.name`,
		`INSERT INTO permissions (name, display_name, description, module, is_active, created_at, updated_at) VALUES
('actividades.ver', 'Consultar actividades propias', 'Consultar las actividades registradas por la cuenta autenticada.', 'actividades', 1, NOW(), NOW()),
('actividades.ver_todas', 'Consultar todas las actividades', 'Amplía el alcance de consulta a todas las cuentas.', 'actividades', 1, NOW(), NOW()),
('actividades.crear', 'Registrar actividades', 'Registrar actividades propias.', 'actividades', 1, NOW(), NOW()),
('actividades.editar', 'Editar actividades propias', 'Modificar actividades registradas por la cuenta autenticada.', 'actividades', 1, NOW(), NOW()),
('actividades.editar_todas', 'Editar todas las actividades', 'Amplía el alcance de edición a todas las cuentas.', 'actividades', 1, NOW(), NOW()),
('actividades.eliminar', 'Eliminar actividades', 'Eliminar lógicamente actividades autorizadas y registrar el motivo.', 'actividades', 1, NOW(), NOW()),
('actividades.fecha_manual', 'Capturar fecha y hora manualmente', 'Autoriza una fecha de actividad distinta de la fecha del servidor.', 'actividades', 1, NOW(), NOW()),
('actividades.ubicacion_manual', 'Capturar coordenadas manualmente', 'Autoriza establecer o corregir coordenadas manualmente.', 'actividades', 1, NOW(), NOW()),
('actividades.contacto_ver', 'Consultar información de contacto', 'Autoriza consultar información de contacto dentro del alcance de actividades permitido.', 'actividades', 1, NOW(), NOW()),
('catalogos_actividades.ver', 'Consultar catálogos de actividades', 'Acceder a la administración de sectores y tipos de actividad.', 'catalogos_actividades', 1, NOW(), NOW()),
('catalogos_actividades.crear', 'Crear opciones de catálogo', 'Registrar sectores y tipos de actividad.', 'catalogos_actividades', 1, NOW(), NOW()),
('catalogos_actividades.editar', 'Editar opciones de catálogo', 'Modificar o desactivar sectores y tipos de actividad.', 'catalogos_actividades', 1, NOW(), NOW()),
('catalogos_actividades.eliminar', 'Eliminar opciones de catálogo', 'Eliminar opciones sin actividades asociadas.', 'catalogos_actividades', 1, NOW(), NOW())
ON DUPLICATE KEY UPDATE name = permissions.name`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(ctx, statement); err != nil {
			return err
		}
	}
	return nil
}
