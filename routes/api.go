package routes

import (
	"app/handlers/access"
	"app/handlers/activitycatalogs"
	"app/handlers/armamentos"
	"app/handlers/gendercases"
	"app/handlers/patrullas"
	"app/handlers/personal"
	"app/handlers/resguardos"
	"app/handlers/settings"
	usersHandler "app/handlers/users"
	"app/mobilehttp"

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

	protected.Post("/push/register", api.RegisterPush).Name("api.v1.push.register")
	protected.Get("/notifications", api.Notifications).Name("api.v1.notifications")
	protected.Get("/dashboard", dashboard.APIShow).Name("api.v1.dashboard")
	protected.Post("/dashboard/feed", dashboard.Feed).Name("api.v1.dashboard.feed")

	protected.Get("/catalogs", activities.APICatalogs).Name("api.v1.catalogs")
	protected.Get("/activities/map", activities.APIMapIndex).Name("api.v1.activities.map")
	protected.Get("/activities/map/points", activities.MapPoints).Name("api.v1.activities.map.points")
	protected.Post("/activities/reverse-geocode", activities.ReverseGeocode).Name("api.v1.activities.reverse_geocode")

	protected.Get("/settings", mobilehttp.Institutional(settings.Index)).Name("api.v1.settings.index")
	protected.Get("/settings/users", mobilehttp.Institutional(usersHandler.Index)).Name("api.v1.settings.users.index")
	protected.Post("/settings/users", mobilehttp.Institutional(usersHandler.Store)).Name("api.v1.settings.users.store")
	protected.Put("/settings/users/{id}", mobilehttp.Institutional(usersHandler.Update)).Name("api.v1.settings.users.update")
	protected.Delete("/settings/users/{id}", mobilehttp.Institutional(usersHandler.Destroy)).Name("api.v1.settings.users.destroy")
	protected.Get("/settings/roles", mobilehttp.Institutional(access.RolesIndex)).Name("api.v1.settings.roles.index")
	protected.Post("/settings/roles", mobilehttp.Institutional(access.RolesStore)).Name("api.v1.settings.roles.store")
	protected.Put("/settings/roles/{id}", mobilehttp.Institutional(access.RolesUpdate)).Name("api.v1.settings.roles.update")
	protected.Delete("/settings/roles/{id}", mobilehttp.Institutional(access.RolesDestroy)).Name("api.v1.settings.roles.destroy")
	protected.Get("/settings/permissions", mobilehttp.Institutional(access.PermissionsIndex)).Name("api.v1.settings.permissions.index")
	protected.Post("/settings/permissions", mobilehttp.Institutional(access.PermissionsStore)).Name("api.v1.settings.permissions.store")
	protected.Put("/settings/permissions/{id}", mobilehttp.Institutional(access.PermissionsUpdate)).Name("api.v1.settings.permissions.update")
	protected.Delete("/settings/permissions/{id}", mobilehttp.Institutional(access.PermissionsDestroy)).Name("api.v1.settings.permissions.destroy")
	protected.Get("/settings/activity-catalogs", mobilehttp.Institutional(activitycatalogs.Index)).Name("api.v1.settings.activity_catalogs.index")
	protected.Post("/settings/activity-catalogs/sectors", mobilehttp.Institutional(activitycatalogs.SectorsStore)).Name("api.v1.settings.activity_catalogs.sectors.store")
	protected.Put("/settings/activity-catalogs/sectors/{id}", mobilehttp.Institutional(activitycatalogs.SectorsUpdate)).Name("api.v1.settings.activity_catalogs.sectors.update")
	protected.Delete("/settings/activity-catalogs/sectors/{id}", mobilehttp.Institutional(activitycatalogs.SectorsDestroy)).Name("api.v1.settings.activity_catalogs.sectors.destroy")
	protected.Post("/settings/activity-catalogs/types", mobilehttp.Institutional(activitycatalogs.TypesStore)).Name("api.v1.settings.activity_catalogs.types.store")
	protected.Put("/settings/activity-catalogs/types/{id}", mobilehttp.Institutional(activitycatalogs.TypesUpdate)).Name("api.v1.settings.activity_catalogs.types.update")
	protected.Delete("/settings/activity-catalogs/types/{id}", mobilehttp.Institutional(activitycatalogs.TypesDestroy)).Name("api.v1.settings.activity_catalogs.types.destroy")
	protected.Get("/settings/personal", mobilehttp.Institutional(personal.Index)).Name("api.v1.settings.personal.index")
	protected.Get("/settings/personal/list", mobilehttp.Institutional(personal.List)).Name("api.v1.settings.personal.list")
	protected.Get("/settings/personal/accounts", mobilehttp.Institutional(personal.Accounts)).Name("api.v1.settings.personal.accounts")
	protected.Post("/settings/personal", mobilehttp.Institutional(personal.Store)).Name("api.v1.settings.personal.store")
	protected.Get("/settings/personal/{id}", mobilehttp.Institutional(personal.Detail)).Name("api.v1.settings.personal.detail")
	protected.Put("/settings/personal/{id}", mobilehttp.Institutional(personal.Update)).Name("api.v1.settings.personal.update")
	protected.Put("/settings/personal/{id}/archive", mobilehttp.Institutional(personal.Archive)).Name("api.v1.settings.personal.archive")
	protected.Put("/settings/personal/{id}/account", mobilehttp.Institutional(personal.Link)).Name("api.v1.settings.personal.account")
	protected.Get("/settings/personal/{id}/records/{section}", mobilehttp.Institutional(personal.Records)).Name("api.v1.settings.personal.records.index")
	protected.Post("/settings/personal/{id}/records/{section}", mobilehttp.Institutional(personal.RecordStore)).Name("api.v1.settings.personal.records.store")
	protected.Put("/settings/personal/{id}/records/{section}/{record}", mobilehttp.Institutional(personal.RecordUpdate)).Name("api.v1.settings.personal.records.update")
	protected.Put("/settings/personal/{id}/records/{section}/{record}/archive", mobilehttp.Institutional(personal.RecordArchive)).Name("api.v1.settings.personal.records.archive")
	protected.Get("/settings/personal/{id}/records/{section}/{record}/file", mobilehttp.Institutional(personal.File)).Name("api.v1.settings.personal.records.file")
	protected.Get("/settings/patrullas", mobilehttp.Institutional(patrullas.Index)).Name("api.v1.settings.patrullas.index")
	protected.Get("/settings/patrullas/list", mobilehttp.Institutional(patrullas.List)).Name("api.v1.settings.patrullas.list")
	protected.Post("/settings/patrullas", mobilehttp.Institutional(patrullas.Store)).Name("api.v1.settings.patrullas.store")
	protected.Get("/settings/patrullas/{id}", mobilehttp.Institutional(patrullas.Detail)).Name("api.v1.settings.patrullas.detail")
	protected.Put("/settings/patrullas/{id}", mobilehttp.Institutional(patrullas.Update)).Name("api.v1.settings.patrullas.update")
	protected.Put("/settings/patrullas/{id}/status", mobilehttp.Institutional(patrullas.Status)).Name("api.v1.settings.patrullas.status")
	protected.Post("/settings/patrullas/{id}/files", mobilehttp.Institutional(patrullas.Upload)).Name("api.v1.settings.patrullas.files.store")
	protected.Get("/settings/patrullas/{id}/files/{kind}/{photo}", mobilehttp.Institutional(patrullas.File)).Name("api.v1.settings.patrullas.files.show")
	protected.Delete("/settings/patrullas/{id}/files/{kind}/{photo}", mobilehttp.Institutional(patrullas.Remove)).Name("api.v1.settings.patrullas.files.destroy")
	protected.Get("/settings/armamentos", mobilehttp.Institutional(armamentos.Index)).Name("api.v1.settings.armamentos.index")
	protected.Get("/settings/armamentos/list", mobilehttp.Institutional(armamentos.List)).Name("api.v1.settings.armamentos.list")
	protected.Post("/settings/armamentos", mobilehttp.Institutional(armamentos.Store)).Name("api.v1.settings.armamentos.store")
	protected.Get("/settings/armamentos/{id}", mobilehttp.Institutional(armamentos.Detail)).Name("api.v1.settings.armamentos.detail")
	protected.Put("/settings/armamentos/{id}", mobilehttp.Institutional(armamentos.Update)).Name("api.v1.settings.armamentos.update")
	protected.Put("/settings/armamentos/{id}/status", mobilehttp.Institutional(armamentos.Status)).Name("api.v1.settings.armamentos.status")
	protected.Get("/settings/resguardos/{kind}/{scope}/{id}", mobilehttp.Institutional(resguardos.List)).Name("api.v1.settings.resguardos.list")
	protected.Get("/settings/resguardos/{kind}/{scope}/{id}/options", mobilehttp.Institutional(resguardos.Options)).Name("api.v1.settings.resguardos.options")
	protected.Post("/settings/resguardos/{kind}/{scope}/{id}", mobilehttp.Institutional(resguardos.Store)).Name("api.v1.settings.resguardos.store")
	protected.Put("/settings/resguardos/{kind}/{scope}/{id}/{record}/close", mobilehttp.Institutional(resguardos.Close)).Name("api.v1.settings.resguardos.close")
	protected.Get("/settings/resguardos/{kind}/{scope}/{id}/{record}/file", mobilehttp.Institutional(resguardos.File)).Name("api.v1.settings.resguardos.file")
	protected.Get("/citizen-attention", mobilehttp.Institutional(citizenattention.Index)).Name("api.v1.citizen_attention.index")
	protected.Get("/citizen-attention/list", mobilehttp.Institutional(citizenattention.List)).Name("api.v1.citizen_attention.list")
	protected.Get("/citizen-attention/{id}", mobilehttp.Institutional(citizenattention.Detail)).Name("api.v1.citizen_attention.detail")
	protected.Put("/citizen-attention/{id}", mobilehttp.Institutional(citizenattention.Update)).Name("api.v1.citizen_attention.update")
	protected.Post("/citizen-attention/{id}/reply", mobilehttp.Institutional(citizenattention.Reply)).Name("api.v1.citizen_attention.reply")
	protected.Get("/gender-cases", mobilehttp.Institutional(gendercases.Index)).Name("api.v1.gender_cases.index")
	protected.Get("/gender-cases/list", mobilehttp.Institutional(gendercases.List)).Name("api.v1.gender_cases.list")
	protected.Get("/gender-cases/statistics", mobilehttp.Institutional(gendercases.Stats)).Name("api.v1.gender_cases.statistics")
	protected.Get("/gender-cases/audit", mobilehttp.Institutional(gendercases.Audit)).Name("api.v1.gender_cases.audit")
	protected.Get("/gender-cases/staff", mobilehttp.Institutional(gendercases.StaffList)).Name("api.v1.gender_cases.staff")
	protected.Post("/gender-cases", mobilehttp.Institutional(gendercases.Store)).Name("api.v1.gender_cases.store")
	protected.Get("/gender-cases/{id}", mobilehttp.Institutional(gendercases.Detail)).Name("api.v1.gender_cases.detail")
	protected.Put("/gender-cases/{id}", mobilehttp.Institutional(gendercases.Update)).Name("api.v1.gender_cases.update")
	protected.Post("/gender-cases/{id}/events", mobilehttp.Institutional(gendercases.AddEvent)).Name("api.v1.gender_cases.events")
	protected.Get("/activities/goals", mobilehttp.Institutional(activities.GoalsIndex)).Name("api.v1.activities.goals.index")
	protected.Post("/activities/goals", mobilehttp.Institutional(activities.GoalsStore)).Name("api.v1.activities.goals.store")
	protected.Put("/activities/goals/{id}", mobilehttp.Institutional(activities.GoalsUpdate)).Name("api.v1.activities.goals.update")
	protected.Delete("/activities/goals/{id}", mobilehttp.Institutional(activities.GoalsArchive)).Name("api.v1.activities.goals.archive")
	protected.Get("/activities/agenda", mobilehttp.Institutional(activities.AgendaIndex)).Name("api.v1.activities.agenda.index")
	protected.Post("/activities/agenda", mobilehttp.Institutional(activities.AgendaStore)).Name("api.v1.activities.agenda.store")
	protected.Put("/activities/agenda/{id}", mobilehttp.Institutional(activities.AgendaUpdate)).Name("api.v1.activities.agenda.update")
	protected.Put("/activities/agenda/{id}/complete", mobilehttp.Institutional(activities.APIAgendaComplete)).Name("api.v1.activities.agenda.complete")
	protected.Get("/activities/statistics", mobilehttp.Institutional(activities.StatisticsIndex)).Name("api.v1.activities.statistics")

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
