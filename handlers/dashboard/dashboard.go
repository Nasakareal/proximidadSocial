package dashboard

import (
	"net/http"

	"app/models"
	"app/services"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}

	canViewSettings, err := services.HasPermission(r, user.ID, "configuracion.ver")

	if err != nil {
		return web.Fail(err)
	}

	canManageSettings, err := services.HasPermission(r, user.ID, "configuracion.editar")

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
	return inertia.Render("Dashboard", inertia.Props{
		"canViewActivities": canViewOwnActivities || canViewAllActivities,
		"user":              user,
		"canViewSettings":   canViewSettings,
		"canManageSettings": canManageSettings,
	})
}
