package activities

import (
	"app/mobilehttp"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const agendaURL = "/activities/agenda"

type AgendaForm struct {
	SectorID       int64  `json:"sector_id"`
	ActivityTypeID int64  `json:"activity_type_id"`
	ScheduledAt    string `json:"scheduled_at"`
	Status         string `json:"status"`
	Municipality   string `json:"municipality"`
	Place          string `json:"place"`
	Street         string `json:"street"`
	StreetNumber   string `json:"street_number"`
	Neighborhood   string `json:"neighborhood"`
	Liaison        string `json:"liaison"`
	Description    string `json:"description"`
	AgendaNote     string `json:"agenda_note"`
}

func (f *AgendaForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Municipality, rule.Required, rule.Max(120)), rule.Field(&f.ScheduledAt, rule.Required), rule.Field(&f.Description, rule.Required), rule.Field(&f.Place, rule.Required, rule.Max(500)))
}

func (f *AgendaForm) validate(creating bool) (time.Time, error) {
	for _, item := range []struct {
		field    string
		value    *string
		max      int
		required bool
	}{
		{"municipality", &f.Municipality, 120, true}, {"place", &f.Place, 500, true}, {"street", &f.Street, 180, false}, {"street_number", &f.StreetNumber, 40, false}, {"neighborhood", &f.Neighborhood, 180, false}, {"liaison", &f.Liaison, 255, false}, {"description", &f.Description, 10000, true}, {"agenda_note", &f.AgendaNote, 500, false},
	} {
		*item.value = strings.TrimSpace(*item.value)
		if item.required && *item.value == "" {
			return time.Time{}, invalid(item.field, "Este campo es obligatorio.")
		}
		if utf8.RuneCountInString(*item.value) > item.max {
			return time.Time{}, invalid(item.field, fmt.Sprintf("Máximo %d caracteres.", item.max))
		}
	}
	if !validMunicipality(f.Municipality) {
		return time.Time{}, invalid("municipality", "Selecciona un municipio de Michoacán.")
	}
	if f.SectorID <= 0 {
		return time.Time{}, invalid("sector_id", "Selecciona un sector.")
	}
	if f.ActivityTypeID <= 0 {
		return time.Time{}, invalid("activity_type_id", "Selecciona un tipo de actividad.")
	}
	if creating && f.Status != "programada" {
		return time.Time{}, invalid("status", "Las nuevas citas se registran como programadas.")
	}
	switch f.Status {
	case "programada":
	case "cancelada", "pospuesta":
		if f.AgendaNote == "" {
			return time.Time{}, invalid("agenda_note", "Indica el motivo del cambio de estado.")
		}
	default:
		return time.Time{}, invalid("status", "Estado de agenda inválido.")
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		return time.Time{}, err
	}
	at, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(f.ScheduledAt), zone)
	if err != nil || at.Year() < 1900 || at.Year() > 9998 {
		return time.Time{}, invalid("scheduled_at", "Selecciona una fecha y hora válidas.")
	}
	if creating && at.Before(time.Now().Truncate(time.Minute)) {
		return time.Time{}, invalid("scheduled_at", "Programa una fecha y hora actual o futura.")
	}
	return at.UTC(), nil
}

func AgendaIndex(r *web.Request) *web.Response {
	actor, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	if !a.AgendaView || !a.hasView() {
		return web.Abort(http.StatusForbidden)
	}
	rows, err := activityRows(r, actor, a, 0, 0, false, true)
	if err != nil {
		return web.Fail(err)
	}
	sectors, err := db.Select[CatalogOption](r, `SELECT id,name,is_active FROM activity_sectors WHERE is_test=? ORDER BY name`, a.Beta)
	if err != nil {
		return web.Fail(err)
	}
	types, err := db.Select[CatalogOption](r, `SELECT id,name,is_active FROM activity_types WHERE is_test=? ORDER BY name`, a.Beta)
	if err != nil {
		return web.Fail(err)
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		return web.Fail(err)
	}
	return mobilehttp.View(r, "Activities/Agenda", inertia.Props{"user": actor, "activities": rows, "sectors": sectors, "types": types, "municipalities": municipalities, "today": time.Now().In(zone).Format("2006-01-02"), "nowLocal": time.Now().In(zone).Format("2006-01-02T15:04"), "canViewActivities": true, "canViewAllActivities": a.ViewAll || a.ViewTeam, "canCreateActivities": a.AgendaCreate && a.Create && a.canView(true, true), "canCancelAgenda": a.AgendaCancel, "canViewSettings": a.ViewSettings, "canManageSettings": a.EditSettings}).WithHeader("Cache-Control", "private, no-store")
}

func AgendaStore(r *web.Request) *web.Response  { return saveAgenda(r, true) }
func AgendaUpdate(r *web.Request) *web.Response { return saveAgenda(r, false) }

func saveAgenda(r *web.Request, creating bool) *web.Response {
	actor, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	if !a.AgendaView || (creating && !a.AgendaCreate) || (!creating && !a.AgendaEdit) {
		return web.Abort(http.StatusForbidden)
	}
	if creating && (!a.Create || !a.canView(true, true)) {
		return web.Abort(http.StatusForbidden)
	}
	if !creating && (!a.hasView() || !a.hasEdit()) {
		return web.Abort(http.StatusForbidden)
	}
	var id int64
	var err error
	if !creating {
		id, err = r.PathInt("id")
		if err != nil || id <= 0 {
			return web.Abort(http.StatusNotFound)
		}
	}
	form, err := r.Validate[AgendaForm]()
	if err != nil {
		return web.Fail(err)
	}
	at, err := form.validate(creating)
	if err != nil {
		return failure(err)
	}
	date := at.Format("2006-01-02 15:04:05.000000")
	err = db.Transaction(r, func(ctx context.Context) error {
		a, err := permissions(ctx, actor.ID)
		if err != nil {
			return err
		}
		if !a.AgendaView || (creating && !a.AgendaCreate) || (!creating && !a.AgendaEdit) {
			return errForbidden
		}
		var old lockedActivity
		if creating {
			if !a.Create || !a.canView(true, true) {
				return errForbidden
			}
			if a.Beta {
				if _, err := db.SelectOne[int64](ctx, `SELECT user_id FROM beta_testers WHERE user_id=? AND is_active=1 AND expires_at>NOW() FOR UPDATE`, actor.ID); err != nil {
					return err
				}
				count, err := db.SelectOne[int64](ctx, `SELECT COUNT(*) FROM activities WHERE user_id=? AND is_test=1 AND deleted_at IS NULL FOR UPDATE`, actor.ID)
				if err != nil {
					return err
				}
				if count >= a.ActivityLimit {
					return invalid("activity_limit", "Alcanzaste el límite de actividades de prueba.")
				}
			}
		} else {
			old, err = lockActivity(ctx, id, actor.ID, a)
			if err != nil {
				return err
			}
			team, err := sameTurn(ctx, actor.ID, old.UserID)
			if err != nil {
				return err
			}
			if !a.canView(old.UserID == actor.ID, team) {
				return errHidden
			}
			if !a.canEdit(old.UserID == actor.ID, team) {
				return errForbidden
			}
			if form.Status != old.Status && (form.Status == "cancelada" || old.Status == "cancelada") && !a.AgendaCancel {
				return errForbidden
			}
			if old.Status == "realizada" {
				return invalid("status", "Una actividad realizada no puede regresar a la agenda pendiente.")
			}
		}
		if err := checkCatalogs(ctx, &ActivityForm{SectorID: form.SectorID, ActivityTypeID: form.ActivityTypeID}, old, a.Beta); err != nil {
			return err
		}
		if creating {
			result, err := db.Exec(ctx, `INSERT INTO activities (user_id,is_test,sector_id,activity_type_id,activity_at,scheduled_at,status,municipality,place,street,street_number,neighborhood,liaison,description,agenda_note,created_at,updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,UTC_TIMESTAMP(6),UTC_TIMESTAMP(6))`, actor.ID, a.Beta, form.SectorID, form.ActivityTypeID, date, date, form.Status, form.Municipality, form.Place, nullable(form.Street), nullable(form.StreetNumber), nullable(form.Neighborhood), nullable(form.Liaison), form.Description, nullable(form.AgendaNote))
			if err != nil {
				return err
			}
			id, err = result.LastInsertId()
			if err != nil {
				return err
			}
			return audit(ctx, r, actor, "agenda.programar", id, "Actividad programada para "+date+" UTC")
		}
		_, err = db.Exec(ctx, `UPDATE activities SET sector_id=?,activity_type_id=?,activity_at=?,scheduled_at=?,status=?,municipality=?,place=?,street=?,street_number=?,neighborhood=?,liaison=?,description=?,agenda_note=?,updated_by=?,updated_at=UTC_TIMESTAMP(6) WHERE id=?`, form.SectorID, form.ActivityTypeID, date, date, form.Status, form.Municipality, form.Place, nullable(form.Street), nullable(form.StreetNumber), nullable(form.Neighborhood), nullable(form.Liaison), form.Description, nullable(form.AgendaNote), actor.ID, id)
		if err != nil {
			return err
		}
		return audit(ctx, r, actor, "agenda.actualizar", id, fmt.Sprintf("Estado: %s; fecha programada: %s UTC; motivo: %s", form.Status, date, form.AgendaNote))
	})
	if err != nil {
		return failure(err)
	}
	if mobilehttp.Is(r) {
		return mobilehttp.Success("Agenda actualizada correctamente.")
	}
	r.Session().Flash("status", "Agenda actualizada correctamente.")
	return web.Redirect(agendaURL)
}
