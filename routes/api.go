package routes

import (
	"app/handlers/activities"
	"app/handlers/api"
	"app/handlers/citizenattention"
	"app/handlers/dashboard"
	"app/middleware"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/whatsapp/webhook", citizenattention.Verify).Name("whatsapp.verify")
	route.Post("/whatsapp/webhook", citizenattention.Receive).Name("whatsapp.receive")

	v1 := route.Prefix("/v1")

	v1.Post("/login", api.Login).
		Name("api.v1.login")

	protected := v1.Middleware(middleware.MobileAuth())

	protected.Get("/me", api.Me).
		Name("api.v1.me")

	protected.Post("/logout", api.Logout).
		Name("api.v1.logout")

	protected.Get("/dashboard", dashboard.APIShow).Name("api.v1.dashboard")
	protected.Post("/dashboard/feed", dashboard.Feed).Name("api.v1.dashboard.feed")

	protected.Get("/catalogs", activities.APICatalogs).Name("api.v1.catalogs")
	protected.Get("/activities/map", activities.APIMapIndex).Name("api.v1.activities.map")
	protected.Get("/activities/map/points", activities.MapPoints).Name("api.v1.activities.map.points")
	protected.Post("/activities/reverse-geocode", activities.ReverseGeocode).Name("api.v1.activities.reverse_geocode")

	protected.Get("/activities", activities.APIIndex).Name("api.v1.activities.index")
	protected.Post("/activities", activities.APIStore).Name("api.v1.activities.store")
	protected.Get("/activities/{id}", activities.APIShow).Name("api.v1.activities.show")
	protected.Put("/activities/{id}", activities.APIUpdate).Name("api.v1.activities.update")
	protected.Delete("/activities/{id}", activities.APIDestroy).Name("api.v1.activities.destroy")
	protected.Get("/activities/{id}/photos", activities.PhotosIndex).Name("api.v1.activities.photos.index")
	protected.Post("/activities/{id}/photos", activities.PhotoStore).Name("api.v1.activities.photos.store")
	protected.Get("/activities/{id}/photos/{photo}", activities.PhotoShow).Name("api.v1.activities.photos.show")
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{
		"laravel": laravel.Version,
	})
}
