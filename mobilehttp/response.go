package mobilehttp

import (
	"app/models"
	"app/services"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Is(r *web.Request) bool { return IsPath(r.URL.Path) }

func View(r *web.Request, component string, props inertia.Props) *web.Response {
	if Is(r) {
		return web.JSON(props).WithHeader("Cache-Control", "private, no-store")
	}
	return inertia.Render(component, props)
}

func Success(message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithHeader("Cache-Control", "private, no-store")
}

func Institutional(handler func(*web.Request) *web.Response) func(*web.Request) *web.Response {
	return func(r *web.Request) *web.Response {
		user := models.CurrentUser(r)
		if user == nil || r.BearerToken() == "" {
			return web.JSON(map[string]string{"message": "No autenticado."}).WithStatus(401).WithHeader("Cache-Control", "private, no-store")
		}
		beta, err := services.IsBetaTester(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if beta {
			return web.JSON(map[string]string{"message": "No autorizado en modo de pruebas."}).WithStatus(403).WithHeader("Cache-Control", "private, no-store")
		}
		return handler(r).WithHeader("Cache-Control", "private, no-store")
	}
}
