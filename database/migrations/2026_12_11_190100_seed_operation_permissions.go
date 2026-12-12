package migrations

import (
	"context"
	"go.laravel.com/db"
)

func seedOperationPermissions(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, `INSERT INTO permissions (name,display_name,description,module,is_active,created_at,updated_at) VALUES
 ('actividades.mapa_ver','Consultar mapa de actividades','Requiere consulta de actividades propias o todas.','actividades',1,NOW(),NOW()),
 ('actividades.estadisticas_ver','Consultar estadísticas de actividades','Respeta el alcance de consulta de actividades.','actividades',1,NOW(),NOW()),
 ('actividades.exportar','Descargar POA','Habilita el botón de descarga del POA en el listado.','actividades',1,NOW(),NOW()),
 ('actividades.estadisticas_exportar','Exportar estadísticas','Habilita las opciones de impresión y CSV.','actividades',1,NOW(),NOW()),
 ('agenda.ver','Consultar agenda','Requiere consulta de actividades propias o todas.','agenda',1,NOW(),NOW()),
 ('agenda.programar','Programar actividades','Requiere permiso de registro de actividades.','agenda',1,NOW(),NOW()),
 ('agenda.editar','Modificar y reprogramar agenda','Respeta el alcance de edición de actividades.','agenda',1,NOW(),NOW()),
 ('agenda.cancelar','Cancelar actividades programadas','Requiere edición de agenda y motivo.','agenda',1,NOW(),NOW()),
 ('agenda.realizar','Registrar realización desde agenda','Requiere consulta y edición de la actividad.','agenda',1,NOW(),NOW()),
 ('metas_poa.ver','Consultar metas institucionales','Permite consultar indicadores globales agregados del POA.','metas_poa',1,NOW(),NOW()),
 ('metas_poa.crear','Crear metas del POA','Define nuevos objetivos institucionales.','metas_poa',1,NOW(),NOW()),
 ('metas_poa.editar','Editar metas del POA','Modifica objetivos y periodos.','metas_poa',1,NOW(),NOW()),
 ('metas_poa.archivar','Archivar metas del POA','Conserva el historial de metas.','metas_poa',1,NOW(),NOW())
 ON DUPLICATE KEY UPDATE name=permissions.name`)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `INSERT IGNORE INTO permission_role (role_id,permission_id,created_at,updated_at)
 SELECT pr.role_id, newp.id, NOW(), NOW() FROM permission_role pr JOIN permissions oldp ON oldp.id=pr.permission_id AND oldp.is_active=1
 JOIN roles r ON r.id=pr.role_id
 JOIN permissions newp ON (
 (oldp.name IN ('actividades.ver','actividades.ver_todas') AND newp.name IN ('actividades.mapa_ver','actividades.estadisticas_ver','actividades.exportar','actividades.estadisticas_exportar','agenda.ver')) OR
 (oldp.name='actividades.crear' AND newp.name='agenda.programar') OR
 (oldp.name IN ('actividades.editar','actividades.editar_todas') AND newp.name IN ('agenda.editar','agenda.cancelar','agenda.realizar')))
 WHERE r.name <> 'super_admin' AND (r.name <> 'beta_tester' OR newp.name='actividades.mapa_ver')`)
		return err
	})
}
