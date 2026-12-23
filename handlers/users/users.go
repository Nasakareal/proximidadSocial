package users

import (
	"app/mobilehttp"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"app/models"
	"app/services"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type UserRow struct {
	ID            int64      `json:"id"`
	Name          string     `json:"name"`
	Email         string     `json:"email"`
	RoleNames     string     `json:"role_names"`
	RoleCount     int        `json:"role_count"`
	SuperAdmin    bool       `json:"super_admin"`
	CreatedAt     *time.Time `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at"`
	RoleID        int64      `json:"role_id"`
	CanManage     bool       `json:"can_manage"`
	WhatsappPhone string     `json:"whatsapp_phone"`
	Turno         string     `json:"turno"`
}

type RoleOption struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	IsActive    bool   `json:"is_active"`
}

type UserForm struct {
	Name          string `json:"name"`
	Email         string `json:"email" transform:"lowercase"`
	Password      string `json:"password"`
	RoleID        int64  `json:"role_id"`
	Action        string `json:"action"`
	WhatsappPhone string `json:"whatsapp_phone"`
	Turno         string `json:"turno"`
}

func (f *UserForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Turno, rule.In("", "TURNO A", "TURNO B").Message("Selecciona Turno A, Turno B o Sin turno.")),
	)
}

var errProtectedUser = errors.New("usuario protegido")

func authorize(r *web.Request, permission string) (*models.User, *web.Response) {
	user := models.CurrentUser(r)

	if user == nil {
		return nil, web.Abort(http.StatusUnauthorized)
	}

	allowed, err := services.HasPermission(r, user.ID, permission)

	if err != nil {
		return nil, web.Fail(err)
	}

	if !allowed {
		return nil, web.Abort(http.StatusForbidden)
	}

	return user, nil
}

func audit(
	ctx context.Context,
	r *web.Request,
	actor *models.User,
	event string,
	targetID int64,
	description string,
) error {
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
		event,
		"usuarios",
		"User",
		strconv.FormatInt(targetID, 10),
		description,
		r.IP(),
	)

	return err
}

func canManageTarget(ctx context.Context, actorID, targetID int64) (bool, error) {
	betaTester, err := userHasRole(ctx, targetID, services.BetaTesterRole)
	if err != nil || betaTester {
		return false, err
	}

	super, err := services.IsSuperAdmin(ctx, actorID)
	if err != nil || super {
		return super && err == nil, err
	}

	targetSuper, err := services.IsSuperAdmin(ctx, targetID)
	if err != nil || targetSuper {
		return false, err
	}

	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM role_user target_ru
		INNER JOIN permission_role target_pr ON target_pr.role_id = target_ru.role_id
		INNER JOIN permissions target_p ON target_p.id = target_pr.permission_id
		WHERE target_ru.user_id = ?
		AND NOT EXISTS (
			SELECT 1
			FROM role_user actor_ru
			INNER JOIN roles actor_r ON actor_r.id = actor_ru.role_id
			INNER JOIN permission_role actor_pr ON actor_pr.role_id = actor_r.id
			WHERE actor_ru.user_id = ?
			AND actor_r.is_active = 1
			AND actor_pr.permission_id = target_p.id
			AND target_p.is_active = 1
		)
	`, targetID, actorID)
	return err == nil && count == 0, err
}

func userHasRole(ctx context.Context, userID int64, role string) (bool, error) {
	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM role_user ru
		INNER JOIN roles r ON r.id = ru.role_id
		WHERE ru.user_id = ? AND r.name = ?
	`, userID, role)
	return err == nil && count > 0, err
}

func canAssignTargetRole(ctx context.Context, actorID, roleID int64) (bool, error) {
	super, err := services.IsSuperAdmin(ctx, actorID)
	if err != nil {
		return false, err
	}

	roleName, err := db.SelectOne[string](ctx, `
		SELECT name FROM roles WHERE id = ? AND is_active = 1
	`, roleID)
	if db.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if roleName == services.BetaTesterRole {
		return false, nil
	}
	if roleName == "super_admin" {
		return super, nil
	}
	if super {
		return true, nil
	}

	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM permission_role target_pr
		INNER JOIN permissions target_p ON target_p.id = target_pr.permission_id
		WHERE target_pr.role_id = ?
		AND NOT EXISTS (
			SELECT 1
			FROM role_user actor_ru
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

var errForbiddenAction = errors.New("accion no autorizada")

var errInvalidRole = errors.New("rol no valido")
var errWhatsappRole = errors.New("rol sin permiso de whatsapp")

func assignRole(
	ctx context.Context,
	actorID int64,
	userID int64,
	roleID int64,
) error {
	if roleID <= 0 {
		return errInvalidRole
	}

	roleName, err := db.SelectOne[string](ctx, `
		SELECT name
		FROM roles
		WHERE id = ?
		AND is_active = 1
		FOR UPDATE
	`, roleID)

	if db.IsNotFound(err) {
		return errInvalidRole
	}

	if err != nil {
		return err
	}
	if roleName == services.BetaTesterRole {
		return errInvalidRole
	}

	allowed, err := canAssignTargetRole(ctx, actorID, roleID)
	if err != nil {
		return err
	}
	if !allowed {
		return errForbiddenAction
	}

	_, err = db.Exec(ctx, `
		DELETE FROM role_user
		WHERE user_id = ?
	`, userID)

	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, `
		INSERT INTO role_user (
			user_id,
			role_id,
			created_at,
			updated_at
		)
		VALUES (?, ?, NOW(), NOW())
	`, userID, roleID)

	return err
}

func Index(r *web.Request) *web.Response {
	actor, failure := authorize(r, "usuarios.ver")

	if failure != nil {
		return failure
	}

	permissions := map[string]bool{}
	for _, permission := range []string{
		"configuracion.ver", "usuarios.crear", "usuarios.editar", "usuarios.eliminar",
		"usuarios.asignar_roles", "usuarios.restablecer_password", "usuarios.whatsapp",
	} {
		allowed, err := services.HasPermission(r, actor.ID, permission)
		if err != nil {
			return web.Fail(err)
		}
		permissions[permission] = allowed
	}

	actorSuper, err := services.IsSuperAdmin(r, actor.ID)
	if err != nil {
		return web.Fail(err)
	}

	users, err := db.Select[UserRow](r, `
		SELECT
			u.id,
			u.name,
			u.email,
			u.turno,
			u.created_at,
			u.updated_at,
			COALESCE(roles.id, 0) AS role_id,
			COALESCE(CASE roles.name
				WHEN 'super_admin' THEN 'Superadministrador'
				WHEN 'administrativo' THEN 'Administrador'
				ELSE roles.display_name
			END, '') AS role_names,
			CASE WHEN roles.id IS NULL THEN 0 ELSE 1 END AS role_count,
			CASE WHEN roles.name = 'super_admin' THEN 1 ELSE 0 END AS super_admin
		FROM users u
		LEFT JOIN role_user ru ON ru.user_id = u.id
		LEFT JOIN roles ON roles.id = ru.role_id
		WHERE NOT EXISTS (
			SELECT 1 FROM role_user protected_ru
			INNER JOIN roles protected_r ON protected_r.id = protected_ru.role_id
			WHERE protected_ru.user_id = u.id AND protected_r.name = 'beta_tester'
		)
		AND (? = 1 OR NOT EXISTS (
			SELECT 1 FROM role_user super_ru
			INNER JOIN roles super_r ON super_r.id = super_ru.role_id
			WHERE super_ru.user_id = u.id AND super_r.name = 'super_admin'
		))
		ORDER BY u.id DESC
	`, actorSuper)

	if err != nil {
		return web.Fail(err)
	}

	if users == nil {
		users = []UserRow{}
	}

	for i := range users {
		allowed, err := canManageTarget(r, actor.ID, users[i].ID)
		if err != nil {
			return web.Fail(err)
		}
		users[i].CanManage = allowed
		if allowed && permissions["usuarios.whatsapp"] && permissions["usuarios.editar"] {
			phone, err := db.SelectOne[string](r, `SELECT COALESCE((SELECT phone FROM user_whatsapp_authorizations WHERE user_id=?),'')`, users[i].ID)
			if err != nil {
				return web.Fail(err)
			}
			users[i].WhatsappPhone = phone
		}
	}

	roles, err := db.Select[RoleOption](r, `
		SELECT
			id,
			name,
			CASE name
				WHEN 'super_admin' THEN 'Superadministrador'
				WHEN 'administrativo' THEN 'Administrador'
				ELSE display_name
			END AS display_name,
			is_active
		FROM roles
		WHERE name <> 'beta_tester'
		AND (? = 1 OR name <> 'super_admin')
		AND is_active = 1
		ORDER BY display_name
	`, actorSuper)

	if err != nil {
		return web.Fail(err)
	}

	assignableRoles := []RoleOption{}
	if permissions["usuarios.asignar_roles"] {
		for _, role := range roles {
			allowed, err := canAssignTargetRole(r, actor.ID, role.ID)
			if err != nil {
				return web.Fail(err)
			}
			if allowed {
				assignableRoles = append(assignableRoles, role)
			}
		}
	}

	canViewOwnActivities, err := services.HasPermission(r, actor.ID, "actividades.ver")
	if err != nil {
		return web.Fail(err)
	}
	canViewAllActivities, err := services.HasPermission(r, actor.ID, "actividades.ver_todas")
	if err != nil {
		return web.Fail(err)
	}
	return mobilehttp.View(r, "Settings/Users/Index", inertia.Props{
		"canViewActivities": canViewOwnActivities || canViewAllActivities,
		"user":              actor,
		"users":             users,
		"roles":             assignableRoles,
		"canManageSettings": permissions["configuracion.ver"],
		"canCreateUsers":    permissions["usuarios.crear"] && permissions["usuarios.asignar_roles"] && len(assignableRoles) > 0,
		"canEditUsers":      permissions["usuarios.editar"],
		"canDeleteUsers":    permissions["usuarios.eliminar"],
		"canAssignRoles":    permissions["usuarios.asignar_roles"],
		"canResetPasswords": permissions["usuarios.restablecer_password"],
		"canManageWhatsapp": permissions["usuarios.whatsapp"] && permissions["usuarios.editar"],
	}).WithHeader("Cache-Control", "private, no-store")
}

func Store(r *web.Request) *web.Response {
	actor, failure := authorize(r, "usuarios.crear")

	if failure != nil {
		return failure
	}

	allowed, err := services.HasPermission(r, actor.ID, "usuarios.asignar_roles")
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[UserForm]()

	if err != nil {
		return web.Fail(err)
	}

	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	form.Turno = strings.Join(strings.Fields(form.Turno), " ")

	if form.Name == "" {
		return web.Invalid("name", "El nombre es obligatorio.")
	}

	if form.RoleID <= 0 {
		return web.Invalid("role_id", "Debes seleccionar un rol.")
	}

	if len(form.Password) < 12 || len(form.Password) > 72 {
		return web.Invalid(
			"password",
			"La contraseña debe tener entre 12 y 72 bytes.",
		)
	}

	password, err := hash.Make(r, form.Password)

	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		allowed, err := services.HasAllPermissions(ctx, actor.ID, "usuarios.crear", "usuarios.asignar_roles")
		if err != nil {
			return err
		}
		if !allowed {
			return errForbiddenAction
		}
		result, err := db.Exec(ctx, `
			INSERT INTO users (
				name,
				email,
				password,
				turno,
				created_at,
				updated_at
			)
			VALUES (?, ?, ?, ?, NOW(), NOW())
		`, form.Name, form.Email, password, form.Turno)

		if err != nil {
			return err
		}

		id, err := result.LastInsertId()

		if err != nil {
			return err
		}

		if err := assignRole(ctx, actor.ID, id, form.RoleID); err != nil {
			return err
		}

		return audit(
			ctx,
			r,
			actor,
			"usuarios.crear",
			id,
			"Creación de usuario: "+form.Name+
				"; rol asignado: "+strconv.FormatInt(form.RoleID, 10),
		)
	})

	if errors.Is(err, errForbiddenAction) {
		return web.Abort(http.StatusForbidden)
	}
	if errors.Is(err, errInvalidRole) {
		return web.Invalid(
			"role_id",
			"Debes seleccionar un rol activo y válido.",
		)
	}

	if db.IsUniqueViolation(err) {
		return web.Invalid("email", "El correo ya está registrado.")
	}

	if err != nil {
		return web.Fail(err)
	}

	if mobilehttp.Is(r) {
		return mobilehttp.Success("Usuario creado correctamente.")
	}
	r.Session().Flash("status", "Usuario creado correctamente.")

	return web.Redirect("/settings/users")
}

func Update(r *web.Request) *web.Response {
	actor := models.CurrentUser(r)
	if actor == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UserForm]()
	if err != nil {
		return web.Fail(err)
	}

	var permission string
	switch form.Action {
	case "edit":
		permission = "usuarios.editar"
	case "role":
		permission = "usuarios.asignar_roles"
	case "password":
		permission = "usuarios.restablecer_password"
	case "whatsapp":
		permission = "usuarios.whatsapp"
	default:
		return web.Invalid("action", "Acción no válida.")
	}

	allowed, err := services.HasPermission(r, actor.ID, permission)
	if err != nil {
		return web.Fail(err)
	}
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	form.Turno = strings.Join(strings.Fields(form.Turno), " ")
	if form.Action == "edit" && form.Name == "" {
		return web.Invalid("name", "El nombre es obligatorio.")
	}
	if form.Action == "role" && form.RoleID <= 0 {
		return web.Invalid("role_id", "Debes seleccionar un rol.")
	}

	if form.Action == "whatsapp" {
		if strings.TrimSpace(form.WhatsappPhone) != "" {
			phone, ok := services.NormalizeWhatsappPhone(form.WhatsappPhone)
			if !ok {
				return web.Invalid("whatsapp_phone", "Ingresa un número mexicano válido de 10 dígitos, con o sin +52.")
			}
			form.WhatsappPhone = phone
		} else {
			form.WhatsappPhone = ""
		}
	}
	password := ""
	if form.Action == "password" {
		if len(form.Password) < 12 || len(form.Password) > 72 {
			return web.Invalid("password", "La contraseña debe tener entre 12 y 72 bytes.")
		}
		password, err = hash.Make(r, form.Password)
		if err != nil {
			return web.Fail(err)
		}
	}

	revokeSessions := false
	err = db.Transaction(r, func(ctx context.Context) error {
		name, err := db.SelectOne[string](ctx, `
			SELECT name FROM users WHERE id = ? FOR UPDATE
		`, id)
		if err != nil {
			return err
		}

		protected, err := userHasRole(ctx, id, services.BetaTesterRole)
		if err != nil {
			return err
		}
		if protected {
			return errProtectedUser
		}
		if id == actor.ID && form.Action == "role" {
			return errForbiddenAction
		}
		allowed, err := services.HasPermission(ctx, actor.ID, permission)
		if err != nil {
			return err
		}
		if !allowed {
			return errForbiddenAction
		}
		allowed, err = canManageTarget(ctx, actor.ID, id)
		if err != nil {
			return err
		}
		if !allowed {
			return errForbiddenAction
		}

		var description string
		switch form.Action {
		case "whatsapp":
			ordinary, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM role_user ru JOIN roles ro ON ro.id=ru.role_id WHERE ru.user_id=? AND ro.is_active=1 AND ro.name NOT IN ('super_admin','beta_tester')`, id)
			if err != nil {
				return err
			}
			if ordinary != 1 && form.WhatsappPhone != "" {
				return errWhatsappRole
			}
			ok, err := services.HasPermission(ctx, actor.ID, "usuarios.editar")
			if err != nil {
				return err
			}
			if !ok {
				return errForbiddenAction
			}
			if form.WhatsappPhone == "" {
				_, err = db.Exec(ctx, `DELETE FROM user_whatsapp_authorizations WHERE user_id=?`, id)
				description = "Revocación de teléfono institucional"
			} else {
				ok, err = services.HasPermission(ctx, id, "whatsapp.consultar")
				if err != nil {
					return err
				}
				if !ok {
					return errWhatsappRole
				}
				_, err = db.Exec(ctx, `DELETE FROM user_whatsapp_authorizations WHERE user_id=?`, id)
				if err != nil {
					return err
				}
				_, err = db.Exec(ctx, `INSERT INTO user_whatsapp_authorizations(user_id,phone) VALUES (?,?)`, id, form.WhatsappPhone)
				if err != nil {
					return err
				}
				description = "Autorización de teléfono institucional"
			}
			if err != nil {
				return err
			}

		case "edit":
			oldEmail, err := db.SelectOne[string](ctx, `SELECT email FROM users WHERE id = ?`, id)
			if err != nil {
				return err
			}
			revokeSessions = oldEmail != form.Email
			_, err = db.Exec(ctx, `
				UPDATE users SET name = ?,
					email_verified_at = CASE WHEN email = ? THEN email_verified_at ELSE NULL END,
					email = ?, turno = ?, updated_at = NOW()
				WHERE id = ?
			`, form.Name, form.Email, form.Email, form.Turno, id)
			if err != nil {
				return err
			}
			if _, err = db.Exec(ctx, `UPDATE personals SET turno = ?, revision = revision + 1 WHERE user_id = ? AND deleted_at IS NULL`, form.Turno, id); err != nil {
				return err
			}
			description = "Actualización de usuario: " + form.Name
		case "role":
			oldRoleID, err := db.SelectOne[int64](ctx, `
				SELECT COALESCE(MAX(role_id), 0) FROM role_user WHERE user_id = ?
			`, id)
			if err != nil {
				return err
			}
			if oldRoleID == form.RoleID {
				return nil
			}
			if err := assignRole(ctx, actor.ID, id, form.RoleID); err != nil {
				return err
			}
			_, err = db.Exec(ctx, `UPDATE users SET updated_at = NOW() WHERE id = ?`, id)
			if err != nil {
				return err
			}
			revokeSessions = true
			description = "Cambio de rol de usuario: " + name + "; " +
				strconv.FormatInt(oldRoleID, 10) + " -> " + strconv.FormatInt(form.RoleID, 10)
		case "password":
			_, err = db.Exec(ctx, `
				UPDATE users SET password = ?, updated_at = NOW() WHERE id = ?
			`, password, id)
			revokeSessions = true
			description = "Restablecimiento de contraseña de usuario: " + name
		}
		if err != nil {
			return err
		}

		if revokeSessions {
			if err := services.RevokeAllMobileTokens(ctx, id); err != nil {
				return err
			}
			_, err = db.Exec(ctx, `UPDATE users SET remember_token = NULL WHERE id = ?`, id)
			if err != nil {
				return err
			}
			_, err = db.Exec(ctx, `DELETE FROM sessions WHERE user_id = ?`, strconv.FormatInt(id, 10))
			if err != nil {
				return err
			}
		}

		return audit(ctx, r, actor, permission, id, description)
	})

	if errors.Is(err, errWhatsappRole) {
		return web.Invalid("whatsapp_phone", "El rol del usuario debe tener el permiso whatsapp.consultar.")
	}
	if errors.Is(err, errForbiddenAction) {
		return web.Abort(http.StatusForbidden)
	}
	if errors.Is(err, errInvalidRole) {
		return web.Invalid("role_id", "Debes seleccionar un rol activo y válido.")
	}
	if errors.Is(err, errProtectedUser) {
		return web.Abort(http.StatusNotFound)
	}
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if db.IsUniqueViolation(err) {
		if form.Action == "whatsapp" {
			return web.Invalid("whatsapp_phone", "El teléfono ya está autorizado para otra cuenta.")
		}
		return web.Invalid("email", "El correo ya está registrado.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if mobilehttp.Is(r) && id == actor.ID && revokeSessions {
		return web.JSON(map[string]any{"message": "Usuario actualizado correctamente.", "reauthenticate": true}).WithHeader("Cache-Control", "private, no-store")
	}
	if id == actor.ID && revokeSessions {
		if err := auth.Logout(r); err != nil {
			return web.Fail(err)
		}
		inertia.ClearHistory(r)
		return web.Redirect("/login")
	}

	if mobilehttp.Is(r) {
		return mobilehttp.Success("Usuario actualizado correctamente.")
	}
	r.Session().Flash("status", "Usuario actualizado correctamente.")
	return web.Redirect("/settings/users")
}

func Destroy(r *web.Request) *web.Response {
	actor, failure := authorize(r, "usuarios.eliminar")

	if failure != nil {
		return failure
	}

	id, err := r.PathInt("id")

	if err != nil {
		return web.Fail(err)
	}

	if id == actor.ID {
		return web.Invalid("user", "No puedes eliminar tu propia cuenta.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		name, err := db.SelectOne[string](ctx, `
			SELECT name
			FROM users
			WHERE id = ?
			FOR UPDATE
		`, id)

		if err != nil {
			return err
		}

		protected, err := services.IsProtectedUser(ctx, id)

		if err != nil {
			return err
		}

		if protected {
			return errProtectedUser
		}
		allowed, err := services.HasPermission(ctx, actor.ID, "usuarios.eliminar")
		if err != nil {
			return err
		}
		if !allowed {
			return errForbiddenAction
		}
		allowed, err = canManageTarget(ctx, actor.ID, id)
		if err != nil {
			return err
		}
		if !allowed {
			return errForbiddenAction
		}

		_, err = db.Exec(ctx, `
			DELETE FROM sessions
			WHERE user_id = ?
		`, strconv.FormatInt(id, 10))

		if err != nil {
			return err
		}

		_, err = db.Exec(ctx, `
			DELETE FROM users
			WHERE id = ?
		`, id)

		if err != nil {
			return err
		}

		return audit(
			ctx,
			r,
			actor,
			"usuarios.eliminar",
			id,
			"Eliminación de usuario: "+name,
		)
	})

	if errors.Is(err, errForbiddenAction) {
		return web.Abort(http.StatusForbidden)
	}
	if errors.Is(err, errProtectedUser) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}

	if err != nil {
		return web.Fail(err)
	}

	if mobilehttp.Is(r) {
		return mobilehttp.Success("Usuario eliminado correctamente.")
	}
	r.Session().Flash("status", "Usuario eliminado correctamente.")

	return web.Redirect("/settings/users")
}
