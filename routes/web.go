package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/access"
	"app/handlers/activities"
	"app/handlers/activitycatalogs"
	"app/handlers/armamentos"
	authHandler "app/handlers/auth"
	"app/handlers/betatesters"
	"app/handlers/citizenattention"
	"app/handlers/dashboard"
	"app/handlers/gendercases"
	"app/handlers/patrullas"
	"app/handlers/personal"
	"app/handlers/resguardos"
	"app/handlers/settings"
	"app/handlers/welcome"
	"app/middleware"

	usersHandler "app/handlers/users"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")
	route.Inertia("/politica-de-privacidad", "PrivacyPolicy").Name("privacy_policy")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authHandler.Show).Name("login")
		route.Post("/login", authHandler.Login).Name("login.store")
	})

	route.Middleware(auth.Authenticate{}, middleware.BlockBetaWeb()).Group(func(route *routing.Router) {
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Post("/logout", authHandler.Logout).Name("logout")

		route.Get("/settings", settings.Index).Name("settings.index")
		route.Get("/settings/beta-testers", betatesters.Index).Name("settings.beta_testers.index")
		route.Post("/settings/beta-testers", betatesters.Store).Name("settings.beta_testers.store")
		route.Put("/settings/beta-testers/{id}", betatesters.Update).Name("settings.beta_testers.update")
		route.Delete("/settings/beta-testers/{id}", betatesters.Destroy).Name("settings.beta_testers.destroy")
		route.Delete("/settings/beta-testers/{id}/records", betatesters.Clean).Name("settings.beta_testers.clean")

		route.Post("/activities/reverse-geocode", activities.ReverseGeocode).Name("activities.reverse_geocode")

		// USUARIOS RUTAS
		route.Get("/settings/users", usersHandler.Index).Name("settings.users.index")
		route.Post("/settings/users", usersHandler.Store).Name("settings.users.store")
		route.Put("/settings/users/{id}", usersHandler.Update).Name("settings.users.update")
		route.Delete("/settings/users/{id}", usersHandler.Destroy).Name("settings.users.destroy")

		// Roles
		route.Get("/settings/roles", access.RolesIndex).Name("settings.roles.index")
		route.Post("/settings/roles", access.RolesStore).Name("settings.roles.store")
		route.Put("/settings/roles/{id}", access.RolesUpdate).Name("settings.roles.update")
		route.Delete("/settings/roles/{id}", access.RolesDestroy).Name("settings.roles.destroy")

		// Permisos
		route.Get("/settings/permissions", access.PermissionsIndex).Name("settings.permissions.index")
		route.Post("/settings/permissions", access.PermissionsStore).Name("settings.permissions.store")
		route.Put("/settings/permissions/{id}", access.PermissionsUpdate).Name("settings.permissions.update")
		route.Delete("/settings/permissions/{id}", access.PermissionsDestroy).Name("settings.permissions.destroy")

		//	activity_catalogs
		route.Get("/settings/activity-catalogs", activitycatalogs.Index).Name("settings.activity_catalogs.index")
		route.Post("/settings/activity-catalogs/sectors", activitycatalogs.SectorsStore).Name("settings.activity_catalogs.sectors.store")
		route.Put("/settings/activity-catalogs/sectors/{id}", activitycatalogs.SectorsUpdate).Name("settings.activity_catalogs.sectors.update")
		route.Delete("/settings/activity-catalogs/sectors/{id}", activitycatalogs.SectorsDestroy).Name("settings.activity_catalogs.sectors.destroy")
		route.Post("/settings/activity-catalogs/types", activitycatalogs.TypesStore).Name("settings.activity_catalogs.types.store")
		route.Put("/settings/activity-catalogs/types/{id}", activitycatalogs.TypesUpdate).Name("settings.activity_catalogs.types.update")
		route.Delete("/settings/activity-catalogs/types/{id}", activitycatalogs.TypesDestroy).Name("settings.activity_catalogs.types.destroy")

		route.Get("/settings/personal", personal.Index).Name("settings.personal.index")
		route.Get("/settings/personal/list", personal.List).Name("settings.personal.list")
		route.Get("/settings/personal/accounts", personal.Accounts).Name("settings.personal.accounts")
		route.Post("/settings/personal", personal.Store).Name("settings.personal.store")
		route.Get("/settings/personal/{id}", personal.Detail).Name("settings.personal.detail")
		route.Put("/settings/personal/{id}", personal.Update).Name("settings.personal.update")
		route.Put("/settings/personal/{id}/archive", personal.Archive).Name("settings.personal.archive")
		route.Put("/settings/personal/{id}/account", personal.Link).Name("settings.personal.account")
		route.Get("/settings/personal/{id}/records/{section}", personal.Records).Name("settings.personal.records.index")
		route.Post("/settings/personal/{id}/records/{section}", personal.RecordStore).Name("settings.personal.records.store")
		route.Put("/settings/personal/{id}/records/{section}/{record}", personal.RecordUpdate).Name("settings.personal.records.update")
		route.Put("/settings/personal/{id}/records/{section}/{record}/archive", personal.RecordArchive).Name("settings.personal.records.archive")
		route.Get("/settings/personal/{id}/records/{section}/{record}/file", personal.File).Name("settings.personal.records.file")

		route.Get("/settings/patrullas", patrullas.Index).Name("settings.patrullas.index")
		route.Get("/settings/patrullas/list", patrullas.List).Name("settings.patrullas.list")
		route.Post("/settings/patrullas", patrullas.Store).Name("settings.patrullas.store")
		route.Get("/settings/patrullas/{id}", patrullas.Detail).Name("settings.patrullas.detail")
		route.Put("/settings/patrullas/{id}", patrullas.Update).Name("settings.patrullas.update")
		route.Put("/settings/patrullas/{id}/status", patrullas.Status).Name("settings.patrullas.status")
		route.Post("/settings/patrullas/{id}/files", patrullas.Upload).Name("settings.patrullas.files.store")
		route.Get("/settings/patrullas/{id}/files/{kind}/{photo}", patrullas.File).Name("settings.patrullas.files.show")
		route.Delete("/settings/patrullas/{id}/files/{kind}/{photo}", patrullas.Remove).Name("settings.patrullas.files.destroy")
		route.Get("/settings/armamentos", armamentos.Index).Name("settings.armamentos.index")
		route.Get("/settings/armamentos/list", armamentos.List).Name("settings.armamentos.list")
		route.Post("/settings/armamentos", armamentos.Store).Name("settings.armamentos.store")
		route.Get("/settings/armamentos/{id}", armamentos.Detail).Name("settings.armamentos.detail")
		route.Put("/settings/armamentos/{id}", armamentos.Update).Name("settings.armamentos.update")
		route.Put("/settings/armamentos/{id}/status", armamentos.Status).Name("settings.armamentos.status")

		route.Get("/settings/resguardos/{kind}/{scope}/{id}", resguardos.List).Name("settings.resguardos.list")
		route.Get("/settings/resguardos/{kind}/{scope}/{id}/options", resguardos.Options).Name("settings.resguardos.options")
		route.Post("/settings/resguardos/{kind}/{scope}/{id}", resguardos.Store).Name("settings.resguardos.store")
		route.Put("/settings/resguardos/{kind}/{scope}/{id}/{record}/close", resguardos.Close).Name("settings.resguardos.close")
		route.Get("/settings/resguardos/{kind}/{scope}/{id}/{record}/file", resguardos.File).Name("settings.resguardos.file")

		route.Get("/citizen-attention", citizenattention.Index).Name("citizen_attention.index")
		route.Get("/citizen-attention/list", citizenattention.List).Name("citizen_attention.list")
		route.Get("/citizen-attention/{id}", citizenattention.Detail).Name("citizen_attention.detail")
		route.Put("/citizen-attention/{id}", citizenattention.Update).Name("citizen_attention.update")
		route.Post("/citizen-attention/{id}/reply", citizenattention.Reply).Name("citizen_attention.reply")
		route.Get("/gender-cases", gendercases.Index).Name("gender_cases.index")
		route.Get("/gender-cases/list", gendercases.List).Name("gender_cases.list")
		route.Get("/gender-cases/statistics", gendercases.Stats).Name("gender_cases.statistics")
		route.Get("/gender-cases/audit", gendercases.Audit).Name("gender_cases.audit")
		route.Get("/gender-cases/staff", gendercases.StaffList).Name("gender_cases.staff")
		route.Post("/gender-cases", gendercases.Store).Name("gender_cases.store")
		route.Get("/gender-cases/{id}", gendercases.Detail).Name("gender_cases.detail")
		route.Put("/gender-cases/{id}", gendercases.Update).Name("gender_cases.update")
		route.Post("/gender-cases/{id}/events", gendercases.AddEvent).Name("gender_cases.events")
		//activities
		route.Get("/activities/goals", activities.GoalsIndex).Name("activities.goals.index")
		route.Post("/activities/goals", activities.GoalsStore).Name("activities.goals.store")
		route.Put("/activities/goals/{id}", activities.GoalsUpdate).Name("activities.goals.update")
		route.Delete("/activities/goals/{id}", activities.GoalsArchive).Name("activities.goals.archive")
		route.Get("/activities/agenda", activities.AgendaIndex).Name("activities.agenda.index")
		route.Post("/activities/agenda", activities.AgendaStore).Name("activities.agenda.store")
		route.Put("/activities/agenda/{id}", activities.AgendaUpdate).Name("activities.agenda.update")
		route.Put("/activities/agenda/{id}/complete", activities.AgendaComplete).Name("activities.agenda.complete")
		route.Get("/activities", activities.Index).Name("activities.index")
		route.Post("/activities", activities.Store).Name("activities.store")
		route.Put("/activities/{id}", activities.Update).Name("activities.update")
		route.Delete("/activities/{id}", activities.Destroy).Name("activities.destroy")
		route.Get("/activities/{id}/photos", activities.PhotosIndex).Name("activities.photos.index")
		route.Post("/activities/{id}/photos", activities.PhotoStore).Name("activities.photos.store")
		route.Get("/activities/{id}/photos/{photo}", activities.PhotoShow).Name("activities.photos.show")

		//mapa activities
		route.Post("/dashboard/feed", dashboard.Feed).Name("dashboard.feed")
		route.Get("/activities/statistics", activities.StatisticsIndex).Name("activities.statistics")
		route.Get("/activities/map", activities.MapIndex).Name("activities.map")
		route.Get("/activities/map/points", activities.MapPoints).Name("activities.map.points")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
