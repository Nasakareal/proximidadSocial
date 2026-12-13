package activities

import (
	"app/mobilehttp"
	"app/models"
	"app/services"
	"context"
	"encoding/json"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const goalsURL = "/activities/goals"

type GoalForm struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	Metric         string `json:"metric"`
	Target         int64  `json:"target"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	Municipality   string `json:"municipality"`
	SectorID       int64  `json:"sector_id"`
	ActivityTypeID int64  `json:"activity_type_id"`
}

type GoalRow struct {
	Title          string `json:"title"`
	Description    string `json:"description"`
	Metric         string `json:"metric"`
	Target         int64  `json:"target"`
	StartDate      string `json:"start_date"`
	EndDate        string `json:"end_date"`
	Municipality   string `json:"municipality"`
	SectorID       int64  `json:"sector_id"`
	ActivityTypeID int64  `json:"activity_type_id"`
	ID             int64  `json:"id"`
	Archived       bool   `json:"archived"`
	Actual         int64  `json:"actual"`
}

func (f *GoalForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(180)), rule.Field(&f.StartDate, rule.Required), rule.Field(&f.EndDate, rule.Required))
}

func (f *GoalForm) validate() (time.Time, time.Time, error) {
	f.Title = strings.TrimSpace(f.Title)
	f.Description = strings.TrimSpace(f.Description)
	if f.Title == "" || utf8.RuneCountInString(f.Title) > 180 {
		return time.Time{}, time.Time{}, invalid("title", "Indica un título de hasta 180 caracteres.")
	}
	if utf8.RuneCountInString(f.Description) > 1000 {
		return time.Time{}, time.Time{}, invalid("description", "Máximo 1000 caracteres.")
	}
	switch f.Metric {
	case "activities", "attendees", "children", "students", "municipalities":
	default:
		return time.Time{}, time.Time{}, invalid("metric", "Selecciona un indicador válido.")
	}
	if f.Target < 1 || f.Target > 1000000000 || (f.Metric == "municipalities" && (f.Target > int64(len(municipalities)) || (f.Municipality != "" && f.Target > 1))) {
		return time.Time{}, time.Time{}, invalid("target", "La cantidad objetivo no es válida para este indicador.")
	}
	if f.Municipality != "" && !validMunicipality(f.Municipality) {
		return time.Time{}, time.Time{}, invalid("municipality", "Selecciona un municipio válido.")
	}
	if f.SectorID < 0 || f.ActivityTypeID < 0 {
		return time.Time{}, time.Time{}, invalid("sector_id", "Catálogo inválido.")
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	start, err := time.ParseInLocation("2006-01-02", f.StartDate, zone)
	if err != nil || start.Year() < 1900 || start.Year() > 9998 {
		return time.Time{}, time.Time{}, invalid("start_date", "Fecha inicial inválida.")
	}
	end, err := time.ParseInLocation("2006-01-02", f.EndDate, zone)
	if err != nil || end.Before(start) || end.Year() > 9998 {
		return time.Time{}, time.Time{}, invalid("end_date", "Fecha final inválida.")
	}
	return start.UTC(), end.AddDate(0, 0, 1).UTC(), nil
}

func goalAccess(ctx context.Context, id int64, action string) (bool, error) {
	beta, err := services.IsBetaTester(ctx, id)
	if err != nil || beta {
		return false, err
	}
	if action == "ver" {
		return services.HasPermission(ctx, id, "metas_poa.ver")
	}
	return services.HasAllPermissions(ctx, id, "metas_poa.ver", "metas_poa."+action)
}

func goalAuthorize(r *web.Request, action string) (*models.User, *web.Response) {
	actor := models.CurrentUser(r)
	if actor == nil {
		return nil, web.Abort(http.StatusUnauthorized)
	}
	allowed, err := goalAccess(r, actor.ID, action)
	if err != nil {
		return nil, web.Fail(err)
	}
	if !allowed {
		return nil, web.Abort(http.StatusForbidden)
	}
	return actor, nil
}

const goalSelect = `SELECT g.id,g.title,g.description,g.metric,g.target,DATE_FORMAT(g.start_date,'%Y-%m-%d') AS start_date,DATE_FORMAT(g.end_date,'%Y-%m-%d') AS end_date,g.municipality,COALESCE(g.sector_id,0) AS sector_id,COALESCE(g.activity_type_id,0) AS activity_type_id,(g.archived_at IS NOT NULL) AS archived`

func GoalsIndex(r *web.Request) *web.Response {
	actor, denied := goalAuthorize(r, "ver")
	if denied != nil {
		return denied
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		return web.Fail(err)
	}
	today := time.Now().In(zone)
	year := today.Year()
	if value := r.URL.Query().Get("year"); value != "" {
		year, err = strconv.Atoi(value)
		if err != nil || year < 1900 || year > 9998 {
			return web.Abort(http.StatusBadRequest)
		}
	}
	rows, err := db.Select[GoalRow](r, goalSelect+`, (SELECT CASE g.metric WHEN 'activities' THEN COUNT(*) WHEN 'attendees' THEN COALESCE(SUM(a.attendees),0) WHEN 'children' THEN COALESCE(SUM(a.children),0) WHEN 'students' THEN COALESCE(SUM(a.students),0) WHEN 'municipalities' THEN COUNT(DISTINCT a.municipality) ELSE 0 END FROM activities a WHERE a.deleted_at IS NULL AND a.is_test=0 AND a.status='realizada' AND a.activity_at>=g.start_utc AND a.activity_at<g.end_utc AND a.activity_at<=UTC_TIMESTAMP(6) AND (g.municipality='' OR a.municipality=g.municipality) AND (g.sector_id IS NULL OR a.sector_id=g.sector_id) AND (g.activity_type_id IS NULL OR a.activity_type_id=g.activity_type_id)) AS actual FROM poa_goals g WHERE g.start_date<=? AND g.end_date>=? ORDER BY g.archived_at IS NOT NULL,g.end_date,g.id DESC`, strconv.Itoa(year)+"-12-31", strconv.Itoa(year)+"-01-01")
	if err != nil {
		return web.Fail(err)
	}
	sectors, err := db.Select[CatalogOption](r, `SELECT id,name,is_active FROM activity_sectors WHERE is_test=0 ORDER BY name`)
	if err != nil {
		return web.Fail(err)
	}
	types, err := db.Select[CatalogOption](r, `SELECT id,name,is_active FROM activity_types WHERE is_test=0 ORDER BY name`)
	if err != nil {
		return web.Fail(err)
	}
	props := inertia.Props{"user": actor, "goals": rows, "year": year, "today": today.Format("2006-01-02"), "sectors": sectors, "types": types, "municipalities": municipalities}
	for _, p := range []struct{ key, perm string }{{"canCreate", "metas_poa.crear"}, {"canEdit", "metas_poa.editar"}, {"canArchive", "metas_poa.archivar"}, {"canViewSettings", "configuracion.ver"}, {"canManageSettings", "configuracion.editar"}} {
		allowed, err := services.HasPermission(r, actor.ID, p.perm)
		if err != nil {
			return web.Fail(err)
		}
		props[p.key] = allowed
	}
	return mobilehttp.View(r, "Activities/Goals", props).WithHeader("Cache-Control", "private, no-store")
}

func GoalsStore(r *web.Request) *web.Response  { return saveGoal(r, true) }
func GoalsUpdate(r *web.Request) *web.Response { return saveGoal(r, false) }
func saveGoal(r *web.Request, creating bool) *web.Response {
	action := "editar"
	if creating {
		action = "crear"
	}
	actor, denied := goalAuthorize(r, action)
	if denied != nil {
		return denied
	}
	var id int64
	var err error
	if !creating {
		id, err = r.PathInt("id")
		if err != nil || id <= 0 {
			return web.Abort(http.StatusNotFound)
		}
	}
	f, err := r.Validate[GoalForm]()
	if err != nil {
		return web.Fail(err)
	}
	start, end, err := f.validate()
	if err != nil {
		return failure(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		allowed, err := goalAccess(ctx, actor.ID, action)
		if err != nil {
			return err
		}
		if !allowed {
			return errForbidden
		}
		var old GoalRow
		if !creating {
			old, err = db.SelectOne[GoalRow](ctx, goalSelect+`, 0 AS actual FROM poa_goals g WHERE g.id=? FOR UPDATE`, id)
			if err != nil {
				return err
			}
			if old.Archived {
				return invalid("title", "La meta está archivada.")
			}
		}
		for _, item := range []struct {
			table, field string
			id, previous int64
		}{{"activity_sectors", "sector_id", f.SectorID, old.SectorID}, {"activity_types", "activity_type_id", f.ActivityTypeID, old.ActivityTypeID}} {
			if item.id == 0 {
				continue
			}
			active, err := db.SelectOne[int](ctx, `SELECT is_active FROM `+item.table+` WHERE id=? AND is_test=0 FOR UPDATE`, item.id)
			if db.IsNotFound(err) {
				return invalid(item.field, "Catálogo inexistente.")
			}
			if err != nil {
				return err
			}
			if active != 1 && item.id != item.previous {
				return invalid(item.field, "Selecciona una opción activa.")
			}
		}
		args := []any{f.Title, f.Description, f.Metric, f.Target, f.StartDate, f.EndDate, start.Format("2006-01-02 15:04:05"), end.Format("2006-01-02 15:04:05"), f.Municipality, f.SectorID, f.ActivityTypeID}
		if creating {
			res, err := db.Exec(ctx, `INSERT INTO poa_goals (title,description,metric,target,start_date,end_date,start_utc,end_utc,municipality,sector_id,activity_type_id) VALUES (?,?,?,?,?,?,?,?,?,NULLIF(?,0),NULLIF(?,0))`, args...)
			if err != nil {
				return err
			}
			id, err = res.LastInsertId()
			if err != nil {
				return err
			}
		} else {
			_, err := db.Exec(ctx, `UPDATE poa_goals SET title=?,description=?,metric=?,target=?,start_date=?,end_date=?,start_utc=?,end_utc=?,municipality=?,sector_id=NULLIF(?,0),activity_type_id=NULLIF(?,0) WHERE id=?`, append(args, id)...)
			if err != nil {
				return err
			}
		}
		var before any
		if !creating {
			v, err := json.Marshal(old)
			if err != nil {
				return err
			}
			before = string(v)
		}
		after, err := json.Marshal(f)
		if err != nil {
			return err
		}
		return goalAudit(ctx, r, actor, id, action, before, string(after))
	})
	if err != nil {
		return failure(err)
	}
	if mobilehttp.Is(r) {
		return mobilehttp.Success("Meta guardada correctamente.")
	}
	r.Session().Flash("status", "Meta guardada correctamente.")
	return web.Redirect(goalsURL + "?year=" + f.StartDate[:4])
}

func GoalsArchive(r *web.Request) *web.Response {
	actor, denied := goalAuthorize(r, "archivar")
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		allowed, err := goalAccess(ctx, actor.ID, "archivar")
		if err != nil {
			return err
		}
		if !allowed {
			return errForbidden
		}
		old, err := db.SelectOne[GoalRow](ctx, goalSelect+`, 0 AS actual FROM poa_goals g WHERE g.id=? FOR UPDATE`, id)
		if err != nil {
			return err
		}
		if old.Archived {
			return invalid("title", "La meta ya está archivada.")
		}
		_, err = db.Exec(ctx, `UPDATE poa_goals SET archived_at=UTC_TIMESTAMP() WHERE id=?`, id)
		if err != nil {
			return err
		}
		return goalAudit(ctx, r, actor, id, "archivar", `{"archived":false}`, `{"archived":true}`)
	})
	if err != nil {
		return failure(err)
	}
	if mobilehttp.Is(r) {
		return mobilehttp.Success("Meta archivada correctamente.")
	}
	r.Session().Flash("status", "Meta archivada correctamente.")
	return web.Redirect(goalsURL)
}

func goalAudit(ctx context.Context, r *web.Request, actor *models.User, id int64, action string, before, after any) error {
	_, err := db.Exec(ctx, `INSERT INTO audit_logs (user_id,actor_name,event,module,entity_type,entity_id,description,old_values,new_values,ip_address,created_at) VALUES (?,?,?,'metas_poa','PoaGoal',?,?,?,?,?,NOW())`, actor.ID, actor.Name, "metas_poa."+action, strconv.FormatInt(id, 10), "Cambio de meta institucional", before, after, r.IP())
	return err
}
