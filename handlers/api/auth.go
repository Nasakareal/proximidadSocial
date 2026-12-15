package api

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"app/models"
	"app/services"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type LoginForm struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
	DeviceID   string `json:"device_id"`
	Platform   string `json:"platform"`
	AppVersion string `json:"app_version"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.DeviceName, rule.Required, rule.Max(150)),
		rule.Field(&f.DeviceID, rule.Required, rule.Max(150)),
		rule.Field(&f.Platform, rule.Required, rule.Max(20)),
		rule.Field(&f.AppVersion, rule.Max(30)),
	)
}

type MobileRole struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
}

type PermissionRow struct {
	Name string `json:"name"`
}

func response(data any, status int) *web.Response {
	return web.JSON(data).
		WithStatus(status).
		WithHeader("Cache-Control", "private, no-store")
}

func message(value string, status int) *web.Response {
	return response(map[string]string{
		"message": value,
	}, status)
}

func Login(r *web.Request) *web.Response {
	if _, err := rate.Attempt(
		r,
		"mobile-login-ip:"+r.IP(),
		rate.PerMinute(30),
	); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[LoginForm]()

	if err != nil {
		return web.Fail(err)
	}

	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	form.Platform = strings.ToLower(strings.TrimSpace(form.Platform))

	if len(form.Password) > 72 {
		return message("Credenciales incorrectas.", http.StatusUnauthorized)
	}

	if form.Platform != "android" && form.Platform != "ios" {
		return message("Plataforma no válida.", http.StatusUnprocessableEntity)
	}

	key := "mobile-login:" + form.Email + "|" + r.IP()

	if _, err := rate.Attempt(r, key, rate.PerMinute(5)); err != nil {
		return web.Fail(err)
	}

	user, err := db.SelectOne[models.User](r, `
		SELECT *
		FROM users
		WHERE email = ?
		LIMIT 1
	`, form.Email)

	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	if !hash.From(r).CheckLogin(form.Password, user.Password) {
		return message("Credenciales incorrectas.", http.StatusUnauthorized)
	}

	if user.ID <= 0 {
		return message("Credenciales incorrectas.", http.StatusUnauthorized)
	}

	var token string

	err = db.Transaction(r, func(ctx context.Context) error {
		current, err := db.SelectOne[models.User](ctx, `
			SELECT *
			FROM users
			WHERE id = ?
			FOR UPDATE
		`, user.ID)

		if err != nil {
			return err
		}

		if current.Password != user.Password ||
			current.Email != user.Email {
			return services.ErrMobileAccessDenied
		}

		token, err = services.CreateMobileToken(
			ctx,
			user.ID,
			services.MobileDevice{
				Name:       form.DeviceName,
				DeviceID:   form.DeviceID,
				Platform:   form.Platform,
				AppVersion: form.AppVersion,
				IPAddress:  r.IP(),
				UserAgent:  r.UserAgent(),
			},
		)

		if err != nil {
			return err
		}

		_, err = db.Exec(ctx, `
			INSERT INTO audit_logs (
				user_id,
				actor_name,
				event,
				module,
				description,
				ip_address,
				created_at
			)
			VALUES (?, ?, ?, ?, ?, ?, NOW())
		`,
			user.ID,
			user.Name,
			"auth.mobile_login",
			"auth",
			"Inicio de sesión móvil: "+form.DeviceName,
			r.IP(),
		)

		return err
	})

	if errors.Is(err, services.ErrMobileAccessDenied) ||
		db.IsNotFound(err) {
		return message("Acceso no autorizado.", http.StatusForbidden)
	}

	if errors.Is(err, services.ErrInvalidDevice) {
		return message("Dispositivo inválido.", http.StatusUnprocessableEntity)
	}

	if err != nil {
		return web.Fail(err)
	}

	_ = rate.Clear(r, key)

	return response(map[string]any{
		"message":      "Inicio de sesión correcto.",
		"access_token": token,
		"token_type":   "Bearer",
		"expires_in":   services.MobileTokenLifetime,
		"user": map[string]any{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	}, http.StatusOK)
}

func Me(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user == nil {
		return message("No autenticado.", http.StatusUnauthorized)
	}

	role, err := db.SelectOne[MobileRole](r, `
		SELECT r.id, r.name, r.display_name
		FROM role_user ru
		INNER JOIN roles r ON r.id = ru.role_id
		WHERE ru.user_id = ?
		AND r.is_active = 1
		LIMIT 1
	`, user.ID)

	if db.IsNotFound(err) {
		return message("Acceso no autorizado.", http.StatusForbidden)
	}

	if err != nil {
		return web.Fail(err)
	}

	superAdmin, err := services.IsSuperAdmin(r, user.ID)

	if err != nil {
		return web.Fail(err)
	}
	demoMode := role.Name == services.BetaTesterRole

	permissions, err := db.Select[PermissionRow](r, `
		SELECT DISTINCT p.name
		FROM permissions p
		WHERE p.is_active = 1
		AND (
			? = 1
			OR EXISTS (
				SELECT 1
				FROM permission_role pr
				WHERE pr.permission_id = p.id
				AND pr.role_id = ?
			)
		)
		ORDER BY p.name
	`, superAdmin, role.ID)

	if err != nil {
		return web.Fail(err)
	}

	names := make([]string, 0, len(permissions))

	for _, permission := range permissions {
		names = append(names, permission.Name)
	}

	accessVersion, err := services.PushAccessHash(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return response(map[string]any{
		"access_version":      accessVersion,
		"mobile_sync_version": 1,
		"user": map[string]any{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
		"role":        role,
		"super_admin": superAdmin,
		"demo_mode":   demoMode,
		"demo_label":  map[bool]string{true: "MODO DE PRUEBAS", false: ""}[demoMode],
		"permissions": names,
	}, http.StatusOK)
}

func Logout(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user == nil {
		return message("No autenticado.", http.StatusUnauthorized)
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `DELETE d FROM mobile_push_devices d JOIN personal_access_tokens t ON t.id=d.session_id WHERE t.user_id=? AND t.token=?`, user.ID, services.HashToken(r.BearerToken())); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `
            UPDATE personal_access_tokens
			SET revoked_at = NOW(),
				updated_at = NOW()
			WHERE user_id = ?
			AND token = ?
			AND revoked_at IS NULL
		`, user.ID, services.HashToken(r.BearerToken()))

		if err != nil {
			return err
		}

		_, err = db.Exec(ctx, `
			INSERT INTO audit_logs (
				user_id,
				actor_name,
				event,
				module,
				description,
				ip_address,
				created_at
			)
			VALUES (?, ?, ?, ?, ?, ?, NOW())
		`,
			user.ID,
			user.Name,
			"auth.mobile_logout",
			"auth",
			"Cierre de sesión móvil.",
			r.IP(),
		)

		return err
	})

	if err != nil {
		return web.Fail(err)
	}

	return message("Sesión cerrada correctamente.", http.StatusOK)
}
