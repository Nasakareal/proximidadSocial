package dashboard

import (
	"app/models"

	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Dashboard", inertia.Props{
		"user": user,
	})
}
