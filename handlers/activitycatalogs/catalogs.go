package activitycatalogs

import (
	"app/mobilehttp"
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"app/models"
	"app/services"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type CatalogRow struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	IsActive      bool   `json:"is_active"`
	AssignedCount int    `json:"assigned_count"`
}

type CatalogForm struct {
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
	ReturnTo string `json:"return_to"`
}

func (f *CatalogForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(180)))
}

type catalog struct {
	table      string
	foreignKey string
	maxName    int
}

var sectors = catalog{"activity_sectors", "sector_id", 150}
var types = catalog{"activity_types", "activity_type_id", 180}
var errForbidden = errors.New("accion no autorizada")
var errAssigned = errors.New("opcion de catalogo en uso")

const baseURL = "/settings/activity-catalogs"

func actionAllowed(ctx context.Context, actorID int64, action string) (bool, error) {
	if action == "ver" || action == "crear" {
		return services.HasPermission(ctx, actorID, "catalogos_actividades."+action)
	}
	return services.HasAllPermissions(ctx, actorID, "catalogos_actividades.ver", "catalogos_actividades."+action)
}

func authorize(r *web.Request, action string) (*models.User, *web.Response) {
	actor := models.CurrentUser(r)
	if actor == nil {
		return nil, web.Abort(http.StatusUnauthorized)
	}
	allowed, err := actionAllowed(r, actor.ID, action)
	if err != nil {
		return nil, web.Fail(err)
	}
	if !allowed {
		return nil, web.Abort(http.StatusForbidden)
	}
	return actor, nil
}

func checkMutation(ctx context.Context, actorID int64, action string) error {
	allowed, err := actionAllowed(ctx, actorID, action)
	if err != nil {
		return err
	}
	if !allowed {
		return errForbidden
	}
	return nil
}

func rows(ctx context.Context, c catalog) ([]CatalogRow, error) {
	items, err := db.Select[CatalogRow](ctx, `SELECT c.id, c.name, c.is_active,
		(SELECT COUNT(*) FROM activities a WHERE a.`+c.foreignKey+` = c.id AND a.is_test=0) AS assigned_count
		FROM `+c.table+` c WHERE c.is_test=0 ORDER BY c.name, c.id`)
	if items == nil {
		items = []CatalogRow{}
	}
	return items, err
}

func Index(r *web.Request) *web.Response {
	actor, failure := authorize(r, "ver")
	if failure != nil {
		return failure
	}
	permissions := map[string]bool{}
	for _, permission := range []string{"configuracion.ver", "configuracion.editar", "catalogos_actividades.crear", "catalogos_actividades.editar", "catalogos_actividades.eliminar"} {
		allowed, err := services.HasPermission(r, actor.ID, permission)
		if err != nil {
			return web.Fail(err)
		}
		permissions[permission] = allowed
	}
	sectorRows, err := rows(r, sectors)
	if err != nil {
		return web.Fail(err)
	}
	typeRows, err := rows(r, types)
	if err != nil {
		return web.Fail(err)
	}
	canViewOwnActivities, err := services.HasPermission(r, actor.ID, "actividades.ver")
	if err != nil {
		return web.Fail(err)
	}
	canViewAllActivities, err := services.HasPermission(r, actor.ID, "actividades.ver_todas")
	if err != nil {
		return web.Fail(err)
	}
	return mobilehttp.View(r, "Settings/ActivityCatalogs/Index", inertia.Props{
		"canViewActivities": canViewOwnActivities || canViewAllActivities,
		"user":              actor,
		"sectors":           sectorRows,
		"types":             typeRows,
		"canViewSettings":   permissions["configuracion.ver"],
		"canManageSettings": permissions["configuracion.editar"],
		"canCreate":         permissions["catalogos_actividades.crear"],
		"canEdit":           permissions["catalogos_actividades.editar"],
		"canDelete":         permissions["catalogos_actividades.eliminar"],
	})
}

func audit(ctx context.Context, r *web.Request, actor *models.User, c catalog, action string, id int64, description string) error {
	_, err := db.Exec(ctx, `INSERT INTO audit_logs (user_id, actor_name, event, module, entity_type, entity_id, description, ip_address, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())`, actor.ID, actor.Name, "catalogos_actividades."+action, "catalogos_actividades", c.table, strconv.FormatInt(id, 10), description, r.IP())
	return err
}

func save(r *web.Request, c catalog, updating bool) *web.Response {
	action := "crear"
	if updating {
		action = "editar"
	}
	actor, failure := authorize(r, action)
	if failure != nil {
		return failure
	}
	form, err := r.Validate[CatalogForm]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.Join(strings.Fields(form.Name), " ")
	if form.Name == "" || utf8.RuneCountInString(form.Name) > c.maxName {
		return web.Invalid("name", "Escribe un nombre de hasta "+strconv.Itoa(c.maxName)+" caracteres.")
	}
	var id int64
	if updating {
		id, err = r.PathInt("id")
		if err != nil || id <= 0 {
			return web.Abort(http.StatusNotFound)
		}
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := checkMutation(ctx, actor.ID, action); err != nil {
			return err
		}
		description := "Creación: " + form.Name
		if updating {
			old, err := db.SelectOne[CatalogRow](ctx, `SELECT id, name, is_active, 0 AS assigned_count FROM `+c.table+` WHERE id = ? AND is_test=0 FOR UPDATE`, id)
			if err != nil {
				return err
			}
			if old.Name == form.Name && old.IsActive == form.IsActive {
				return nil
			}
			_, err = db.Exec(ctx, `UPDATE `+c.table+` SET name = ?, is_active = ?, updated_at = NOW() WHERE id = ? AND is_test=0`, form.Name, form.IsActive, id)
			if err != nil {
				return err
			}
			description = "Actualización: " + old.Name + " -> " + form.Name + "; activo: " + strconv.FormatBool(old.IsActive) + " -> " + strconv.FormatBool(form.IsActive)
		} else {
			result, err := db.Exec(ctx, `INSERT INTO `+c.table+` (name, is_active, is_test) VALUES (?, ?, 0)`, form.Name, form.IsActive)
			if err != nil {
				return err
			}
			id, err = result.LastInsertId()
			if err != nil {
				return err
			}
			description += "; activo: " + strconv.FormatBool(form.IsActive)
		}
		return audit(ctx, r, actor, c, action, id, description)
	})
	if errors.Is(err, errForbidden) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		if db.IsUniqueViolation(err) {
			return web.Invalid("name", "Ya existe una opción con ese nombre.")
		}
		return web.Fail(err)
	}
	if mobilehttp.Is(r) {
		return mobilehttp.Success("Opción guardada correctamente.")
	}
	r.Session().Flash("status", "Opción guardada correctamente.")
	if !updating && (form.ReturnTo == "/activities" || form.ReturnTo == "/activities/agenda") {
		return web.Redirect(form.ReturnTo)
	}
	return web.Redirect(baseURL)
}

func destroy(r *web.Request, c catalog) *web.Response {
	actor, failure := authorize(r, "eliminar")
	if failure != nil {
		return failure
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := checkMutation(ctx, actor.ID, "eliminar"); err != nil {
			return err
		}
		name, err := db.SelectOne[string](ctx, `SELECT name FROM `+c.table+` WHERE id = ? AND is_test=0 FOR UPDATE`, id)
		if err != nil {
			return err
		}
		count, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM activities WHERE `+c.foreignKey+` = ? AND is_test=0`, id)
		if err != nil {
			return err
		}
		if count > 0 {
			return errAssigned
		}
		_, err = db.Exec(ctx, `DELETE FROM `+c.table+` WHERE id = ? AND is_test=0`, id)
		if err != nil {
			return err
		}
		return audit(ctx, r, actor, c, "eliminar", id, "Eliminación: "+name)
	})
	if errors.Is(err, errForbidden) {
		return web.Abort(http.StatusForbidden)
	}
	if errors.Is(err, errAssigned) {
		return web.Invalid("name", "Esta opción tiene actividades asociadas. Desactívala en lugar de eliminarla.")
	}
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if mobilehttp.Is(r) {
		return mobilehttp.Success("Opción eliminada correctamente.")
	}
	r.Session().Flash("status", "Opción eliminada correctamente.")
	return web.Redirect(baseURL)
}

func SectorsStore(r *web.Request) *web.Response   { return save(r, sectors, false) }
func SectorsUpdate(r *web.Request) *web.Response  { return save(r, sectors, true) }
func SectorsDestroy(r *web.Request) *web.Response { return destroy(r, sectors) }
func TypesStore(r *web.Request) *web.Response     { return save(r, types, false) }
func TypesUpdate(r *web.Request) *web.Response    { return save(r, types, true) }
func TypesDestroy(r *web.Request) *web.Response   { return destroy(r, types) }
