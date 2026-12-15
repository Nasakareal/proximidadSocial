package migrations

import (
	"context"

	"go.laravel.com/db"
)

func seedInstitutionalRoles(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := seedCoreAccessCatalog(ctx); err != nil {
			return err
		}

		if err := seedInstitutionalRoleCatalog(ctx); err != nil {
			return err
		}

		if err := replaceInstitutionalRolePermissions(ctx); err != nil {
			return err
		}

		_, err := db.Exec(ctx, `
			DELETE pr
			FROM permission_role pr
			INNER JOIN roles r ON r.id = pr.role_id
			INNER JOIN permissions p ON p.id = pr.permission_id
			WHERE r.name <> 'super_admin'
			AND (
				SUBSTRING_INDEX(p.name, '.', -1) = 'eliminar'
				OR SUBSTRING_INDEX(p.name, '.', -1) LIKE 'eliminar\_%'
			)
		`)

		return err
	})
}

func seedCoreAccessCatalog(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		INSERT INTO permissions (
			name, display_name, description, module, is_active, created_at, updated_at
		) VALUES
		('configuracion.ver', 'Consultar configuración', 'Acceder a los módulos de configuración autorizados.', 'configuracion', 1, NOW(), NOW()),
		('configuracion.editar', 'Modificar configuración', 'Modificar opciones institucionales autorizadas.', 'configuracion', 1, NOW(), NOW()),
		('usuarios.ver', 'Consultar usuarios', 'Consultar cuentas institucionales.', 'usuarios', 1, NOW(), NOW()),
		('usuarios.crear', 'Crear usuarios', 'Registrar nuevas cuentas institucionales.', 'usuarios', 1, NOW(), NOW()),
		('usuarios.editar', 'Editar usuarios', 'Modificar datos de cuentas institucionales autorizadas.', 'usuarios', 1, NOW(), NOW()),
		('usuarios.eliminar', 'Eliminar usuarios', 'Eliminar cuentas institucionales autorizadas.', 'usuarios', 1, NOW(), NOW()),
		('usuarios.asignar_roles', 'Asignar roles', 'Cambiar el rol de cuentas institucionales autorizadas.', 'usuarios', 1, NOW(), NOW()),
		('usuarios.restablecer_password', 'Restablecer contraseñas', 'Restablecer contraseñas de cuentas autorizadas.', 'usuarios', 1, NOW(), NOW()),
		('roles.ver', 'Consultar roles', 'Consultar roles y su matriz de permisos.', 'roles', 1, NOW(), NOW()),
		('roles.crear', 'Crear roles', 'Crear roles institucionales.', 'roles', 1, NOW(), NOW()),
		('roles.editar', 'Editar roles', 'Modificar roles institucionales.', 'roles', 1, NOW(), NOW()),
		('roles.eliminar', 'Eliminar roles', 'Eliminar roles institucionales sin usuarios.', 'roles', 1, NOW(), NOW()),
		('roles.asignar_permisos', 'Asignar permisos a roles', 'Modificar la matriz de permisos de roles autorizados.', 'roles', 1, NOW(), NOW()),
		('actividades.ver_equipo', 'Consultar actividades del equipo', 'Amplía la consulta al personal vinculado al mismo turno.', 'actividades', 1, NOW(), NOW()),
		('actividades.editar_equipo', 'Editar actividades del equipo', 'Amplía la edición al personal vinculado al mismo turno.', 'actividades', 1, NOW(), NOW()),
		('patrullas.eliminar_archivos', 'Eliminar archivos de patrullas', 'Retirar fotografías y documentos del inventario vehicular.', 'patrullas', 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE name = permissions.name
	`)

	return err
}

func seedInstitutionalRoleCatalog(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		INSERT INTO roles (
			name, display_name, description, is_active, created_at, updated_at
		) VALUES
		('super_admin', 'Administrador', 'Control total de la plataforma, incluyendo operaciones de eliminación.', 1, NOW(), NOW()),
		('administrativo', 'Administrativo', 'Gestión institucional amplia sin alta de usuarios, administración de accesos ni eliminaciones.', 1, NOW(), NOW()),
		('operativo', 'Operativo', 'Registro y seguimiento de actividades propias y agenda operativa.', 1, NOW(), NOW()),
		('comandante_turno', 'Jefe de grupo / Comandante de turno', 'Supervisión de las actividades del personal vinculado al mismo turno.', 1, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			display_name = VALUES(display_name),
			description = VALUES(description),
			is_active = 1,
			updated_at = NOW()
	`)

	return err
}

func replaceInstitutionalRolePermissions(ctx context.Context) error {
	if _, err := db.Exec(ctx, `
		DELETE pr
		FROM permission_role pr
		INNER JOIN roles r ON r.id = pr.role_id
		WHERE r.name IN ('administrativo', 'operativo', 'comandante_turno')
	`); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		INSERT INTO permission_role (role_id, permission_id, created_at, updated_at)
		SELECT r.id, p.id, NOW(), NOW()
		FROM roles r
		INNER JOIN permissions p ON p.is_active = 1
		WHERE r.name = 'administrativo'
		AND p.name NOT IN (
			'usuarios.crear', 'usuarios.editar', 'usuarios.eliminar',
			'usuarios.asignar_roles', 'usuarios.restablecer_password', 'usuarios.whatsapp',
			'roles.crear', 'roles.editar', 'roles.eliminar', 'roles.asignar_permisos'
		)
		AND SUBSTRING_INDEX(p.name, '.', -1) <> 'eliminar'
		AND SUBSTRING_INDEX(p.name, '.', -1) NOT LIKE 'eliminar\_%'
	`); err != nil {
		return err
	}

	if _, err := assignRolePermissions(ctx, "operativo", []string{
		"actividades.ver", "actividades.crear", "actividades.editar",
		"actividades.fecha_manual", "actividades.ubicacion_manual",
		"actividades.contacto_ver", "actividades.mapa_ver",
		"agenda.ver", "agenda.programar", "agenda.editar",
		"agenda.cancelar", "agenda.realizar", "whatsapp.consultar",
	}); err != nil {
		return err
	}

	_, err := assignRolePermissions(ctx, "comandante_turno", []string{
		"actividades.ver", "actividades.ver_equipo", "actividades.crear",
		"actividades.editar", "actividades.editar_equipo",
		"actividades.fecha_manual", "actividades.ubicacion_manual",
		"actividades.contacto_ver", "actividades.mapa_ver",
		"actividades.estadisticas_ver", "actividades.exportar",
		"actividades.estadisticas_exportar", "agenda.ver", "agenda.programar",
		"agenda.editar", "agenda.cancelar", "agenda.realizar",
		"metas_poa.ver", "metas_poa.crear", "metas_poa.editar", "metas_poa.archivar",
		"violencia_genero.ver", "violencia_genero.ver_todos",
		"violencia_genero.datos_sensibles", "violencia_genero.crear",
		"violencia_genero.editar", "violencia_genero.seguimiento",
		"violencia_genero.canalizar", "violencia_genero.valorar",
		"violencia_genero.cerrar", "violencia_genero.asignar",
		"violencia_genero.estadisticas", "violencia_genero.auditoria",
		"atencion_ciudadana.ver", "atencion_ciudadana.ver_todas",
		"atencion_ciudadana.datos_sensibles", "atencion_ciudadana.responder",
		"atencion_ciudadana.asignar", "atencion_ciudadana.cerrar",
		"configuracion.ver", "personal.ver", "personal.asignaciones",
		"patrullas.ver", "patrullas.archivos", "armamentos.ver",
		"resguardos.ver", "resguardos.archivos", "whatsapp.consultar",
	})

	return err
}

func assignRolePermissions(ctx context.Context, role string, permissions []string) (int64, error) {
	result, err := db.Exec(ctx, `
		INSERT INTO permission_role (role_id, permission_id, created_at, updated_at)
		SELECT r.id, p.id, NOW(), NOW()
		FROM roles r
		INNER JOIN permissions p ON p.name IN (?) AND p.is_active = 1
		WHERE r.name = ?
	`, db.In(permissions), role)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}
