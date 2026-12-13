package settings

import (
	"app/mobilehttp"
	"net/http"

	"app/models"
	"app/services"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	canViewSettings, err := services.HasPermission(r, user.ID, "configuracion.ver")

	if err != nil {
		return web.Fail(err)
	}

	if !canViewSettings {
		return web.Abort(http.StatusForbidden)
	}

	canManageSettings, err := services.HasPermission(r, user.ID, "configuracion.editar")

	if err != nil {
		return web.Fail(err)
	}

	canViewUsers, err := services.HasPermission(r, user.ID, "usuarios.ver")

	if err != nil {
		return web.Fail(err)
	}

	canViewRoles, err := services.HasPermission(r, user.ID, "roles.ver")

	if err != nil {
		return web.Fail(err)
	}

	canViewActivityCatalogs, err := services.HasPermission(r, user.ID, "catalogos_actividades.ver")

	if err != nil {
		return web.Fail(err)
	}

	canViewOwnActivities, err := services.HasPermission(r, user.ID, "actividades.ver")
	if err != nil {
		return web.Fail(err)
	}
	canViewAllActivities, err := services.HasPermission(r, user.ID, "actividades.ver_todas")
	if err != nil {
		return web.Fail(err)
	}
	canManageBetaTesters, err := services.IsSuperAdmin(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	canViewPersonal, err := services.HasPermission(r, user.ID, "personal.ver")
	if err != nil {
		return web.Fail(err)
	}
	canViewPatrullas, err := services.HasPermission(r, user.ID, "patrullas.ver")
	if err != nil {
		return web.Fail(err)
	}
	canViewArmamentos, err := services.HasPermission(r, user.ID, "armamentos.ver")
	if err != nil {
		return web.Fail(err)
	}
	isBetaTester, err := services.IsBetaTester(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return mobilehttp.View(r, "Settings/Index", inertia.Props{
		"canViewArmamentos":       canViewArmamentos && !isBetaTester,
		"canViewPatrullas":        canViewPatrullas && !isBetaTester,
		"canViewPersonal":         canViewPersonal && !isBetaTester,
		"canViewActivities":       canViewOwnActivities || canViewAllActivities,
		"user":                    user,
		"canViewSettings":         canViewSettings,
		"canManageSettings":       canManageSettings,
		"canViewUsers":            canViewUsers,
		"canViewRoles":            canViewRoles,
		"canViewActivityCatalogs": canViewActivityCatalogs,
		"canManageBetaTesters":    canManageBetaTesters,
	})
}
