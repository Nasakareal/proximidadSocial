package access

import (
	"app/mobilehttp"
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"app/models"
	"app/services"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type AccessRow struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	DisplayName   string  `json:"display_name"`
	Description   *string `json:"description"`
	Module        string  `json:"module"`
	IsActive      bool    `json:"is_active"`
	AssignedCount int     `json:"assigned_count"`
	CanManage     bool    `json:"can_manage"`
	CanAssign     bool    `json:"can_assign"`
}

type Assignment struct {
	RoleID       int64 `json:"role_id"`
	PermissionID int64 `json:"permission_id"`
}

type AccessForm struct {
	Name          string  `json:"name"`
	DisplayName   string  `json:"display_name"`
	Description   string  `json:"description"`
	IsActive      bool    `json:"is_active"`
	PermissionIDs []int64 `json:"permission_ids"`
}

func (f *AccessForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.DisplayName, rule.Required, rule.Max(150)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

var (
	rolePattern = regexp.MustCompile(
		`^[a-z][a-z0-9_]*$`,
	)

	permissionPattern = regexp.MustCompile(
		`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`,
	)

	errProtected         = errors.New("registro protegido")
	errAssigned          = errors.New("registro asignado")
	errInvalidPermission = errors.New("permiso inexistente")
	errImmutable         = errors.New("identificador protegido")
	errForbidden         = errors.New("accion no autorizada")
)

func authorize(r *web.Request, roles bool, action string) (*models.User, *web.Response) {
	user := models.CurrentUser(r)

	if user == nil {
		return nil, web.Abort(http.StatusUnauthorized)
	}

	var allowed bool
	var err error
	if roles {
		allowed, err = services.HasPermission(r, user.ID, "roles."+action)
	} else {
		allowed, err = services.IsSuperAdmin(r, user.ID)
	}

	if err != nil {
		return nil, web.Fail(err)
	}

	if !allowed {
		return nil, web.Abort(http.StatusForbidden)
	}

	return user, nil
}

func canManageRole(ctx context.Context, actorID, roleID int64) (bool, error) {
	protected, err := services.IsProtectedRole(ctx, roleID)
	if err != nil || protected {
		return false, err
	}

	own, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*) FROM role_user WHERE user_id = ? AND role_id = ?
	`, actorID, roleID)
	if err != nil || own > 0 {
		return false, err
	}

	super, err := services.IsSuperAdmin(ctx, actorID)
	if err != nil || super {
		return super && err == nil, err
	}

	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM permission_role target_pr
		INNER JOIN permissions target_p ON target_p.id = target_pr.permission_id
		WHERE target_pr.role_id = ?
		AND NOT EXISTS (
			SELECT 1 FROM role_user actor_ru
			INNER JOIN roles actor_r ON actor_r.id = actor_ru.role_id
			INNER JOIN permission_role actor_pr ON actor_pr.role_id = actor_r.id
			WHERE actor_ru.user_id = ?
			AND actor_r.is_active = 1
			AND actor_pr.permission_id = target_p.id
			AND target_p.is_active = 1
		)
	`, roleID, actorID)
	return err == nil && count == 0, err
}

func checkMutationPermission(ctx context.Context, actorID int64, roles bool, action string) error {
	var allowed bool
	var err error
	if roles {
		allowed, err = services.HasPermission(ctx, actorID, "roles."+action)
	} else {
		allowed, err = services.IsSuperAdmin(ctx, actorID)
	}
	if err != nil {
		return err
	}
	if !allowed {
		return errForbidden
	}
	return nil
}

func canAssignPermissions(ctx context.Context, actorID int64) (bool, error) {
	return services.HasPermission(ctx, actorID, "roles.asignar_permisos")
}

func revokeRoleSessions(ctx context.Context, roleID int64) error {
	_, err := db.Exec(ctx, `
		UPDATE users u
		INNER JOIN role_user ru ON ru.user_id = u.id
		SET u.remember_token = NULL
		WHERE ru.role_id = ?
	`, roleID)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		DELETE s FROM sessions s
		INNER JOIN role_user ru ON s.user_id = CAST(ru.user_id AS CHAR)
		WHERE ru.role_id = ?
	`, roleID)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		UPDATE personal_access_tokens t
		INNER JOIN role_user ru ON ru.user_id = t.user_id
		SET t.revoked_at = NOW(), t.updated_at = NOW()
		WHERE ru.role_id = ? AND t.revoked_at IS NULL
	`, roleID)
	return err
}

func revokePermissionSessions(ctx context.Context, permissionID int64) error {
	_, err := db.Exec(ctx, `
		UPDATE users u
		INNER JOIN role_user ru ON ru.user_id = u.id
		INNER JOIN permission_role pr ON pr.role_id = ru.role_id
		SET u.remember_token = NULL
		WHERE pr.permission_id = ?
	`, permissionID)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		DELETE s FROM sessions s
		INNER JOIN role_user ru ON s.user_id = CAST(ru.user_id AS CHAR)
		INNER JOIN permission_role pr ON pr.role_id = ru.role_id
		WHERE pr.permission_id = ?
	`, permissionID)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		UPDATE personal_access_tokens t
		INNER JOIN role_user ru ON ru.user_id = t.user_id
		INNER JOIN permission_role pr ON pr.role_id = ru.role_id
		SET t.revoked_at = NOW(), t.updated_at = NOW()
		WHERE pr.permission_id = ? AND t.revoked_at IS NULL
	`, permissionID)
	return err
}

func entity(roles bool) string {
	if roles {
		return "roles"
	}

	return "permissions"
}

func moduleName(roles bool) string {
	if roles {
		return "roles"
	}

	return "permisos"
}

func audit(
	ctx context.Context,
	r *web.Request,
	actor *models.User,
	roles bool,
	action string,
	id int64,
	description string,
) error {
	module := moduleName(roles)

	_, err := db.Exec(ctx, `
		INSERT INTO audit_logs (
			user_id,
			actor_name,
			event,
			module,
			entity_type,
			entity_id,
			description,
			ip_address,
			created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`,
		actor.ID,
		actor.Name,
		module+"."+action,
		module,
		entity(roles),
		strconv.FormatInt(id, 10),
		description,
		r.IP(),
	)

	return err
}

func index(r *web.Request, roles bool) *web.Response {
	actor, failure := authorize(r, roles, "ver")

	if failure != nil {
		return failure
	}

	super, err := services.IsSuperAdmin(r, actor.ID)
	if err != nil {
		return web.Fail(err)
	}
	flags := map[string]bool{}
	for _, action := range []string{"ver", "crear", "editar", "eliminar"} {
		allowed, err := services.HasPermission(r, actor.ID, "roles."+action)
		if err != nil {
			return web.Fail(err)
		}
		flags[action] = allowed
	}
	canManageSettings, err := services.HasPermission(r, actor.ID, "configuracion.ver")
	if err != nil {
		return web.Fail(err)
	}

	canAssign, err := canAssignPermissions(r, actor.ID)
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := db.Select[AccessRow](r, `
		SELECT
			p.id,
			p.name,
			p.display_name,
			p.description,
			p.module,
			p.is_active,
			(
				SELECT COUNT(*)
				FROM permission_role pr
				WHERE pr.permission_id = p.id
				AND EXISTS (SELECT 1 FROM roles ar WHERE ar.id = pr.role_id AND ar.name <> 'super_admin')
			) AS assigned_count
		FROM permissions p
		ORDER BY p.module, p.name
	`)

	if err != nil {
		return web.Fail(err)
	}

	if permissions == nil {
		permissions = []AccessRow{}
	}

	for i := range permissions {
		allowed, err := services.HasPermission(r, actor.ID, permissions[i].Name)
		if err != nil {
			return web.Fail(err)
		}
		permissions[i].CanAssign = canAssign && permissions[i].IsActive &&
			!services.IsDeletionPermission(permissions[i].Name) && (super || allowed)
		permissions[i].CanManage = super
	}

	records := permissions
	assignments := []Assignment{}

	if roles {
		records, err = db.Select[AccessRow](r, `
			SELECT
				r.id,
				r.name,
				r.display_name,
				r.description,
				'' AS module,
				r.is_active,
				(
					SELECT COUNT(*)
					FROM role_user ru
					WHERE ru.role_id = r.id
				) AS assigned_count
			FROM roles r
			WHERE r.name NOT IN ('super_admin','beta_tester')
			ORDER BY r.display_name
		`)

		if err != nil {
			return web.Fail(err)
		}

		assignments, err = db.Select[Assignment](r, `
			SELECT pr.role_id, pr.permission_id
			FROM permission_role pr
			INNER JOIN roles r ON r.id = pr.role_id
			WHERE r.name NOT IN ('super_admin','beta_tester')
		`)

		if err != nil {
			return web.Fail(err)
		}
	}

	if roles {
		for i := range records {
			allowed, err := canManageRole(r, actor.ID, records[i].ID)
			if err != nil {
				return web.Fail(err)
			}
			records[i].CanManage = allowed
		}
	}

	if records == nil {
		records = []AccessRow{}
	}

	if assignments == nil {
		assignments = []Assignment{}
	}

	canViewOwnActivities, err := services.HasPermission(r, actor.ID, "actividades.ver")
	if err != nil {
		return web.Fail(err)
	}
	canViewAllActivities, err := services.HasPermission(r, actor.ID, "actividades.ver_todas")
	if err != nil {
		return web.Fail(err)
	}
	return mobilehttp.View(r, "Settings/Access/Index", inertia.Props{
		"canViewActivities":    canViewOwnActivities || canViewAllActivities,
		"user":                 actor,
		"kind":                 entity(roles),
		"records":              records,
		"permissions":          permissions,
		"assignments":          assignments,
		"canManageSettings":    canManageSettings,
		"canCreateRecords":     (roles && flags["crear"]) || (!roles && super),
		"canEditRecords":       (roles && flags["editar"]) || (!roles && super),
		"canDeleteRecords":     (roles && flags["eliminar"]) || (!roles && super),
		"canAssignPermissions": roles && canAssign,
	})
}

func RolesIndex(r *web.Request) *web.Response {
	return index(r, true)
}

func PermissionsIndex(r *web.Request) *web.Response {
	return index(r, false)
}

func syncPermissions(
	ctx context.Context,
	actorID int64,
	roleID int64,
	permissionIDs []int64,
) error {
	seen := make(map[int64]bool)
	super, err := services.IsSuperAdmin(ctx, actorID)
	if err != nil {
		return err
	}

	for _, id := range permissionIDs {
		if id <= 0 {
			return errInvalidPermission
		}

		if seen[id] {
			continue
		}

		name, err := db.SelectOne[string](ctx, `
			SELECT name
			FROM permissions
			WHERE id = ?
			FOR UPDATE
		`, id)

		if db.IsNotFound(err) {
			return errInvalidPermission
		}

		if err != nil {
			return err
		}

		if services.IsDeletionPermission(name) {
			return errForbidden
		}

		if !super {
			allowed, err := services.HasPermission(ctx, actorID, name)
			if err != nil {
				return err
			}
			if !allowed {
				return errForbidden
			}
		}
		seen[id] = true
	}

	current, err := db.Select[Assignment](ctx, `
		SELECT role_id, permission_id FROM permission_role WHERE role_id = ?
	`, roleID)
	if err != nil {
		return err
	}
	changed := len(current) != len(seen)
	for _, assignment := range current {
		if !seen[assignment.PermissionID] {
			changed = true
			break
		}
	}
	if !changed {
		return nil
	}
	allowed, err := canAssignPermissions(ctx, actorID)
	if err != nil {
		return err
	}
	if !allowed {
		return errForbidden
	}

	_, err = db.Exec(ctx, `
		DELETE FROM permission_role
		WHERE role_id = ?
	`, roleID)

	if err != nil {
		return err
	}

	for id := range seen {
		_, err := db.Exec(ctx, `
			INSERT INTO permission_role (
				role_id,
				permission_id,
				created_at,
				updated_at
			)
			VALUES (?, ?, NOW(), NOW())
		`, roleID, id)

		if err != nil {
			return err
		}
	}

	return nil
}

func save(
	r *web.Request,
	roles bool,
	updating bool,
) *web.Response {
	action := "crear"
	if updating {
		action = "editar"
	}
	actor, failure := authorize(r, roles, action)

	if failure != nil {
		return failure
	}

	form, err := r.Validate[AccessForm]()

	if err != nil {
		return web.Fail(err)
	}

	form.Name = strings.ToLower(strings.TrimSpace(form.Name))
	form.DisplayName = strings.TrimSpace(form.DisplayName)
	form.Description = strings.TrimSpace(form.Description)

	if form.DisplayName == "" {
		return web.Invalid(
			"display_name",
			"El nombre visible es obligatorio.",
		)
	}

	if roles {
		if len(form.Name) > 100 ||
			!rolePattern.MatchString(form.Name) {
			return web.Invalid(
				"name",
				"Utiliza letras minúsculas, números y guiones bajos.",
			)
		}

		if form.Name == "super_admin" {
			return web.Invalid(
				"name",
				"El superadministrador es un rol protegido.",
			)
		}
	} else {
		if !permissionPattern.MatchString(form.Name) {
			return web.Invalid(
				"name",
				"Utiliza el formato modulo.accion.",
			)
		}

		if len(strings.SplitN(form.Name, ".", 2)[0]) > 100 {
			return web.Invalid(
				"name",
				"El nombre del módulo es demasiado largo.",
			)
		}
	}

	var id int64

	if updating {
		id, err = r.PathInt("id")

		if err != nil {
			return web.Fail(err)
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := checkMutationPermission(ctx, actor.ID, roles, action); err != nil {
			return err
		}
		if updating {
			query := `
				SELECT name
				FROM permissions
				WHERE id = ?
				FOR UPDATE
			`

			if roles {
				query = `
					SELECT name
					FROM roles
					WHERE id = ?
					FOR UPDATE
				`
			}

			currentName, err := db.SelectOne[string](
				ctx,
				query,
				id,
			)

			if err != nil {
				return err
			}

			if roles {
				if currentName == "super_admin" {
					return errProtected
				}
				allowed, err := canManageRole(ctx, actor.ID, id)
				if err != nil {
					return err
				}
				if !allowed {
					return errForbidden
				}
			}

			if currentName != form.Name {
				return errImmutable
			}

			query = `
				UPDATE permissions
				SET
					display_name = ?,
					description = ?,
					is_active = ?,
					updated_at = NOW()
				WHERE id = ?
			`

			if roles {
				query = `
					UPDATE roles
					SET
						display_name = ?,
						description = ?,
						is_active = ?,
						updated_at = NOW()
					WHERE id = ?
				`
			}

			_, err = db.Exec(
				ctx,
				query,
				form.DisplayName,
				form.Description,
				form.IsActive,
				id,
			)

			if err != nil {
				return err
			}
		} else {
			query := `
				INSERT INTO roles (
					name,
					display_name,
					description,
					is_active,
					created_at,
					updated_at
				)
				VALUES (?, ?, ?, ?, NOW(), NOW())
			`

			args := []any{
				form.Name,
				form.DisplayName,
				form.Description,
				form.IsActive,
			}

			if !roles {
				query = `
					INSERT INTO permissions (
						name,
						display_name,
						description,
						is_active,
						module,
						created_at,
						updated_at
					)
					VALUES (?, ?, ?, ?, ?, NOW(), NOW())
				`

				args = append(
					args,
					strings.SplitN(form.Name, ".", 2)[0],
				)
			}

			result, err := db.Exec(ctx, query, args...)

			if err != nil {
				return err
			}

			id, err = result.LastInsertId()

			if err != nil {
				return err
			}
		}

		if roles {
			err := syncPermissions(
				ctx,
				actor.ID,
				id,
				form.PermissionIDs,
			)

			if err != nil {
				return err
			}
		}

		if updating {
			if roles {
				if err := revokeRoleSessions(ctx, id); err != nil {
					return err
				}
			} else {
				if err := revokePermissionSessions(ctx, id); err != nil {
					return err
				}
			}
		}

		description := action + ": " + form.DisplayName

		if roles {
			description += "; permisos asignados: " +
				strconv.Itoa(len(form.PermissionIDs))
		}

		return audit(
			ctx,
			r,
			actor,
			roles,
			action,
			id,
			description,
		)
	})

	if errors.Is(err, errProtected) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, errForbidden) {
		return web.Abort(http.StatusForbidden)
	}

	if errors.Is(err, errImmutable) {
		return web.Invalid(
			"name",
			"No se puede cambiar el identificador técnico.",
		)
	}

	if errors.Is(err, errInvalidPermission) {
		return web.Invalid(
			"permission_ids",
			"Uno o más permisos ya no existen.",
		)
	}

	if db.IsUniqueViolation(err) {
		return web.Invalid(
			"name",
			"El identificador ya está registrado.",
		)
	}

	if err != nil {
		return web.Fail(err)
	}

	if mobilehttp.Is(r) {
		return mobilehttp.Success("Registro guardado correctamente.")
	}
	r.Session().Flash(
		"status",
		"Registro guardado correctamente.",
	)

	return web.Redirect("/settings/" + entity(roles))
}

func RolesStore(r *web.Request) *web.Response {
	return save(r, true, false)
}

func RolesUpdate(r *web.Request) *web.Response {
	return save(r, true, true)
}

func PermissionsStore(r *web.Request) *web.Response {
	return save(r, false, false)
}

func PermissionsUpdate(r *web.Request) *web.Response {
	return save(r, false, true)
}

func destroy(r *web.Request, roles bool) *web.Response {
	actor, failure := authorize(r, roles, "eliminar")

	if failure != nil {
		return failure
	}

	id, err := r.PathInt("id")

	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := checkMutationPermission(ctx, actor.ID, roles, "eliminar"); err != nil {
			return err
		}
		query := `
			SELECT name
			FROM permissions
			WHERE id = ?
			FOR UPDATE
		`

		if roles {
			query = `
				SELECT name
				FROM roles
				WHERE id = ?
				FOR UPDATE
			`
		}

		name, err := db.SelectOne[string](ctx, query, id)

		if err != nil {
			return err
		}

		if roles {
			if name == "super_admin" {
				return errProtected
			}
			allowed, err := canManageRole(ctx, actor.ID, id)
			if err != nil {
				return err
			}
			if !allowed {
				return errForbidden
			}
		}

		query = `
			SELECT COUNT(*)
			FROM permission_role
			WHERE permission_id = ?
		`

		if roles {
			query = `
				SELECT COUNT(*)
				FROM role_user
				WHERE role_id = ?
			`
		}

		count, err := db.SelectOne[int](ctx, query, id)

		if err != nil {
			return err
		}

		if count > 0 {
			return errAssigned
		}

		query = `DELETE FROM permissions WHERE id = ?`

		if roles {
			query = `DELETE FROM roles WHERE id = ?`
		}

		_, err = db.Exec(ctx, query, id)

		if err != nil {
			return err
		}

		return audit(
			ctx,
			r,
			actor,
			roles,
			"eliminar",
			id,
			"Eliminación de: "+name,
		)
	})

	if errors.Is(err, errProtected) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, errForbidden) {
		return web.Abort(http.StatusForbidden)
	}

	if errors.Is(err, errAssigned) {
		return web.Invalid(
			"name",
			"El registro todavía tiene asignaciones. Retíralas antes de eliminarlo.",
		)
	}

	if err != nil {
		return web.Fail(err)
	}

	if mobilehttp.Is(r) {
		return mobilehttp.Success("Registro eliminado correctamente.")
	}
	r.Session().Flash(
		"status",
		"Registro eliminado correctamente.",
	)

	return web.Redirect("/settings/" + entity(roles))
}

func RolesDestroy(r *web.Request) *web.Response {
	return destroy(r, true)
}

func PermissionsDestroy(r *web.Request) *web.Response {
	return destroy(r, false)
}
