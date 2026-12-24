package activities

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"app/models"
	"app/services"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const baseURL = "/activities"

var errForbidden = errors.New("accion no autorizada")
var errHidden = errors.New("actividad no disponible")

type fieldError struct{ field, message string }

func (e *fieldError) Error() string       { return e.message }
func invalid(field, message string) error { return &fieldError{field, message} }

type access struct {
	ViewOwn, ViewTeam, ViewAll, Create, EditOwn, EditTeam, EditAll, Delete, ManualDate, ManualLocation, ViewContact, ViewSettings, EditSettings, CatalogCreate bool
	Map, Statistics, Export, StatisticsExport, AgendaView, AgendaCreate, AgendaEdit, AgendaCancel, AgendaComplete                                              bool
	Beta                                                                                                                                                       bool
	ActivityLimit                                                                                                                                              int64
	StorageLimitBytes                                                                                                                                          int64
}

func permissions(ctx context.Context, id int64) (access, error) {
	var a access
	tester, err := services.BetaTesterForUser(ctx, id)
	if err != nil {
		return access{}, err
	}
	if tester != nil {
		if _, err := services.ActiveBetaTester(ctx, id); err != nil {
			return access{}, err
		}
		a.Beta = true
		a.ActivityLimit = tester.ActivityLimit
		a.StorageLimitBytes = tester.StorageLimitBytes
	}
	for _, p := range []struct {
		name   string
		target *bool
	}{
		{"actividades.ver", &a.ViewOwn}, {"actividades.ver_equipo", &a.ViewTeam}, {"actividades.ver_todas", &a.ViewAll},
		{"actividades.crear", &a.Create}, {"actividades.editar", &a.EditOwn}, {"actividades.editar_equipo", &a.EditTeam}, {"actividades.editar_todas", &a.EditAll},
		{"actividades.eliminar", &a.Delete}, {"actividades.fecha_manual", &a.ManualDate},
		{"actividades.ubicacion_manual", &a.ManualLocation}, {"actividades.contacto_ver", &a.ViewContact},
		{"actividades.mapa_ver", &a.Map}, {"actividades.estadisticas_ver", &a.Statistics}, {"actividades.exportar", &a.Export}, {"actividades.estadisticas_exportar", &a.StatisticsExport},
		{"agenda.ver", &a.AgendaView}, {"agenda.programar", &a.AgendaCreate}, {"agenda.editar", &a.AgendaEdit}, {"agenda.cancelar", &a.AgendaCancel}, {"agenda.realizar", &a.AgendaComplete},
		{"configuracion.ver", &a.ViewSettings}, {"configuracion.editar", &a.EditSettings},
		{"catalogos_actividades.crear", &a.CatalogCreate},
	} {
		allowed, err := services.HasPermission(ctx, id, p.name)
		if err != nil {
			return access{}, err
		}
		*p.target = allowed
	}
	if a.Beta {
		a.ViewTeam = false
		a.ViewAll = false
		a.EditTeam = false
		a.EditAll = false
		a.ViewSettings = false
		a.EditSettings = false
	}
	return a, nil
}
func (a access) hasView() bool { return a.ViewOwn || a.ViewTeam || a.ViewAll }
func (a access) hasEdit() bool { return a.EditOwn || a.EditTeam || a.EditAll }
func (a access) canView(own, team bool) bool {
	return a.ViewAll || (team && a.ViewTeam) || (own && a.ViewOwn)
}
func (a access) canEdit(own, team bool) bool {
	return a.canView(own, team) && (a.EditAll || (team && a.EditTeam) || (own && a.EditOwn))
}

func sameTurn(ctx context.Context, actorID, ownerID int64) (bool, error) {
	if actorID <= 0 || ownerID <= 0 || actorID == ownerID {
		return actorID == ownerID && actorID > 0, nil
	}

	count, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*)
		FROM users actor_user
		INNER JOIN users owner_user ON owner_user.turno = actor_user.turno
		WHERE actor_user.id = ?
		AND owner_user.id = ?
		AND actor_user.turno <> ''
	`, actorID, ownerID)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func authorize(r *web.Request) (*models.User, access, *web.Response) {
	actor := models.CurrentUser(r)
	if actor == nil {
		return nil, access{}, web.Abort(http.StatusUnauthorized)
	}
	a, err := permissions(r, actor.ID)
	if err != nil {
		return nil, access{}, web.Fail(err)
	}
	if a.Beta {
		if _, err := rate.Attempt(r, "beta-api:"+strconv.FormatInt(actor.ID, 10), rate.PerMinute(120)); err != nil {
			return nil, access{}, web.Fail(err)
		}
	}
	return actor, a, nil
}

type CatalogOption struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

var municipalities = []string{"Acuitzio", "Aguililla", "Álvaro Obregón", "Angamacutiro", "Angangueo", "Apatzingán", "Aporo", "Aquila", "Ario", "Arteaga", "Briseñas", "Buenavista", "Carácuaro", "Coahuayana", "Coalcomán de Vázquez Pallares", "Coeneo", "Contepec", "Copándaro", "Cotija", "Cuitzeo", "Charapan", "Charo", "Chavinda", "Cherán", "Chilchota", "Chinicuila", "Chucándiro", "Churintzio", "Churumuco", "Ecuandureo", "Epitacio Huerta", "Erongarícuaro", "Gabriel Zamora", "Hidalgo", "La Huacana", "Huandacareo", "Huaniqueo", "Huetamo", "Huiramba", "Indaparapeo", "Irimbo", "Ixtlán", "Jacona", "Jiménez", "Jiquilpan", "Juárez", "Jungapeo", "Lagunillas", "Madero", "Maravatío", "Marcos Castellanos", "Lázaro Cárdenas", "Morelia", "Morelos", "Múgica", "Nahuatzen", "Nocupétaro", "Nuevo Parangaricutiro", "Nuevo Urecho", "Numarán", "Ocampo", "Pajacuarán", "Panindícuaro", "Parácuaro", "Paracho", "Pátzcuaro", "Penjamillo", "Peribán", "La Piedad", "Purépero", "Puruándiro", "Queréndaro", "Quiroga", "Cojumatlán de Régules", "Los Reyes", "Sahuayo", "San Lucas", "Santa Ana Maya", "Salvador Escalante", "Senguio", "Susupuato", "Tacámbaro", "Tancítaro", "Tangamandapio", "Tangancícuaro", "Tanhuato", "Taretan", "Tarímbaro", "Tepalcatepec", "Tingambato", "Tingüindín", "Tiquicheo de Nicolás Romero", "Tlalpujahua", "Tlazazalca", "Tocumbo", "Tumbiscatío", "Turicato", "Tuxpan", "Tuzantla", "Tzintzuntzan", "Tzitzio", "Uruapan", "Venustiano Carranza", "Villamar", "Vista Hermosa", "Yurécuaro", "Zacapu", "Zamora", "Zináparo", "Zinapécuaro", "Ziracuaretiro", "Zitácuaro", "José Sixto Verduzco"}

func validMunicipality(value string) bool {
	for _, name := range municipalities {
		if value == name {
			return true
		}
	}
	return false
}

type ActivityRow struct {
	ScheduledAt       *string  `json:"scheduled_at"`
	AgendaNote        *string  `json:"agenda_note"`
	LegacyPoaFolio    *int64   `json:"legacy_poa_folio,omitempty"`
	PhotoCount        int64    `json:"photo_count"`
	Street            *string  `json:"street"`
	StreetNumber      *string  `json:"street_number"`
	Neighborhood      *string  `json:"neighborhood"`
	ID                int64    `json:"id"`
	OwnerName         string   `json:"owner_name"`
	IsOwn             bool     `json:"is_own"`
	IsTeam            bool     `json:"is_team"`
	SectorID          int64    `json:"sector_id"`
	SectorName        string   `json:"sector_name"`
	ActivityTypeID    int64    `json:"activity_type_id"`
	ActivityTypeName  string   `json:"activity_type_name"`
	ActivityAt        string   `json:"activity_at"`
	Status            string   `json:"status"`
	Municipality      string   `json:"municipality"`
	Place             string   `json:"place"`
	Liaison           *string  `json:"liaison"`
	OperationalCell   *string  `json:"operational_cell"`
	OfficialUnit      *string  `json:"official_unit"`
	Description       string   `json:"description"`
	Attendees         *int64   `json:"attendees"`
	Children          *int64   `json:"children"`
	Students          *int64   `json:"students"`
	AttendanceNotes   *string  `json:"attendance_notes"`
	Agreements        *string  `json:"agreements"`
	Contact           *string  `json:"contact,omitempty"`
	Latitude          *float64 `json:"latitude"`
	Longitude         *float64 `json:"longitude"`
	LocationSource    *string  `json:"location_source"`
	LocationAccuracyM *float64 `json:"location_accuracy_m"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
	CanComplete       bool     `json:"can_complete"`
	CanEdit           bool     `json:"can_edit"`
	CanDelete         bool     `json:"can_delete"`
}

type ActivityForm struct {
	ClientUUID             string   `json:"client_uuid"`
	CapturedAt             string   `json:"captured_at"`
	Street                 string   `json:"street"`
	StreetNumber           string   `json:"street_number"`
	Neighborhood           string   `json:"neighborhood"`
	SectorID               int64    `json:"sector_id"`
	ActivityTypeID         int64    `json:"activity_type_id"`
	ActivityAt             string   `json:"activity_at"`
	Status                 string   `json:"status"`
	Municipality           string   `json:"municipality"`
	Place                  string   `json:"place"`
	Liaison                string   `json:"liaison"`
	OperationalCell        string   `json:"operational_cell"`
	OfficialUnit           string   `json:"official_unit"`
	Description            string   `json:"description"`
	Attendees              *int64   `json:"attendees"`
	Children               *int64   `json:"children"`
	Students               *int64   `json:"students"`
	AttendanceNotes        string   `json:"attendance_notes"`
	Agreements             string   `json:"agreements"`
	Contact                string   `json:"contact"`
	Latitude               *float64 `json:"latitude"`
	Longitude              *float64 `json:"longitude"`
	LocationSource         string   `json:"location_source"`
	LocationAccuracyM      *float64 `json:"location_accuracy_m"`
	DateOverrideReason     string   `json:"date_override_reason"`
	LocationOverrideReason string   `json:"location_override_reason"`
}

func (f *ActivityForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Municipality, rule.Required, rule.Max(120)), rule.Field(&f.Street, rule.Required, rule.Max(180)), rule.Field(&f.StreetNumber, rule.Required, rule.Max(40)), rule.Field(&f.Neighborhood, rule.Required, rule.Max(180)), rule.Field(&f.Description, rule.Required))
}

type DeleteForm struct {
	DeletionReason string `json:"deletion_reason"`
}

func (f *DeleteForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.DeletionReason, rule.Required, rule.Max(500)))
}

func activityRows(r *web.Request, actor *models.User, a access, id, before int64, mobile, agenda bool) ([]ActivityRow, error) {
	query := `SELECT a.id, a.legacy_poa_folio, DATE_FORMAT(COALESCE(a.scheduled_at, IF(a.status<>'realizada',a.activity_at,NULL)), '%Y-%m-%dT%H:%i:%sZ') AS scheduled_at, a.agenda_note,
 (SELECT COUNT(*) FROM activity_photos p WHERE p.activity_id=a.id) AS photo_count,
 CASE WHEN EXISTS (SELECT 1 FROM role_user ru JOIN roles rr ON rr.id=ru.role_id WHERE ru.user_id=a.user_id AND rr.name='super_admin') THEN 'Cuenta institucional' ELSE u.name END AS owner_name,
 (a.user_id = ?) AS is_own,
 EXISTS (
  SELECT 1 FROM users actor_user
  INNER JOIN users owner_user ON owner_user.turno=actor_user.turno
  WHERE actor_user.id=? AND owner_user.id=a.user_id
  AND actor_user.turno<>''
 ) AS is_team,
 a.sector_id, s.name AS sector_name, a.activity_type_id, t.name AS activity_type_name,
 DATE_FORMAT(a.activity_at, '%Y-%m-%dT%H:%i:%sZ') AS activity_at,
 a.status, a.municipality, a.place, a.street, a.street_number, a.neighborhood, a.liaison, a.operational_cell, a.official_unit, a.description, a.attendees, a.children, a.students, a.attendance_notes, a.agreements,
 CASE WHEN ? THEN a.contact ELSE NULL END AS contact,
 a.latitude, a.longitude, a.location_source, a.location_accuracy_m,
 DATE_FORMAT(a.created_at, '%Y-%m-%dT%H:%i:%sZ') AS created_at, DATE_FORMAT(a.updated_at, '%Y-%m-%dT%H:%i:%sZ') AS updated_at
 FROM activities a JOIN users u ON u.id=a.user_id JOIN activity_sectors s ON s.id=a.sector_id JOIN activity_types t ON t.id=a.activity_type_id
 WHERE a.deleted_at IS NULL AND a.is_test=?
 AND (? OR a.user_id=? OR (? AND EXISTS (
  SELECT 1 FROM users actor_scope
  INNER JOIN users owner_scope ON owner_scope.turno=actor_scope.turno
  WHERE actor_scope.id=? AND owner_scope.id=a.user_id
  AND actor_scope.turno<>''
 )))`
	args := []any{actor.ID, actor.ID, a.ViewContact, a.Beta, a.ViewAll, actor.ID, a.ViewTeam, actor.ID}
	if agenda {
		query += ` AND (a.scheduled_at IS NOT NULL OR a.status<>'realizada')`
	} else {
		query += ` AND a.status='realizada'`
	}
	if id > 0 {
		query += ` AND a.id = ?`
		args = append(args, id)
	}
	if before > 0 {
		query += ` AND a.id < ?`
		args = append(args, before)
	}
	if mobile {
		query += ` ORDER BY a.id DESC LIMIT 51`
	} else {
		query += ` ORDER BY a.activity_at DESC, a.id DESC`
	}
	rows, err := db.Select[ActivityRow](r, query, args...)
	if err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []ActivityRow{}
	}
	for i := range rows {
		rows[i].CanEdit = a.canEdit(rows[i].IsOwn, rows[i].IsTeam) && (!agenda || a.AgendaEdit)
		rows[i].CanComplete = agenda && a.AgendaComplete && a.canEdit(rows[i].IsOwn, rows[i].IsTeam)
		rows[i].CanDelete = a.Delete && a.canView(rows[i].IsOwn, rows[i].IsTeam)
	}
	return rows, nil
}

func APIIndex(r *web.Request) *web.Response { return index(r, true) }
func Index(r *web.Request) *web.Response    { return index(r, false) }

func APIShow(r *web.Request) *web.Response {
	actor, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	if !a.hasView() {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	rows, err := activityRows(r, actor, a, id, 0, true, false)
	if err != nil {
		return web.Fail(err)
	}
	if len(rows) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	return web.JSON(map[string]any{"activity": rows[0]}).WithHeader("Cache-Control", "private, no-store")
}

func index(r *web.Request, mobile bool) *web.Response {
	actor, a, failure := authorize(r)
	if failure != nil {
		return failure
	}
	if !a.hasView() {
		return web.Abort(http.StatusForbidden)
	}
	var before int64
	if mobile {
		if value := r.URL.Query().Get("before"); value != "" {
			var err error
			before, err = strconv.ParseInt(value, 10, 64)
			if err != nil || before <= 0 {
				return web.JSON(map[string]string{"message": "Cursor inválido."}).WithStatus(http.StatusBadRequest)
			}
		}
	}
	rows, err := activityRows(r, actor, a, 0, before, mobile, false)
	if err != nil {
		return web.Fail(err)
	}
	var nextBefore int64
	if mobile && len(rows) > 50 {
		rows = rows[:50]
		nextBefore = rows[len(rows)-1].ID
	}
	sectors, err := db.Select[CatalogOption](r, `SELECT id, name, is_active FROM activity_sectors WHERE is_test=? ORDER BY name`, a.Beta)
	if err != nil {
		return web.Fail(err)
	}
	types, err := db.Select[CatalogOption](r, `SELECT id, name, is_active FROM activity_types WHERE is_test=? ORDER BY name`, a.Beta)
	if err != nil {
		return web.Fail(err)
	}
	if sectors == nil {
		sectors = []CatalogOption{}
	}
	if types == nil {
		types = []CatalogOption{}
	}
	props := inertia.Props{
		"user": actor, "activities": rows, "sectors": sectors, "types": types, "municipalities": municipalities, "reverseGeocodingEnabled": strings.TrimSpace(os.Getenv("ACTIVITY_GEOCODER_URL")) != "",
		"canViewActivities": a.hasView(), "canViewAllActivities": a.ViewAll || a.ViewTeam,
		"canCreateActivities": a.Create && a.canView(true, true), "canAttachOnCreate": a.canEdit(true, true), "canEditOwnActivities": a.EditOwn, "canEditAllActivities": a.EditAll || a.EditTeam,
		"canDeleteActivities": a.Delete, "canManualDate": a.ManualDate, "canManualLocation": a.ManualLocation,
		"canExportActivities": a.Export, "canViewContact": a.ViewContact, "canViewSettings": a.ViewSettings, "canManageSettings": a.EditSettings,
		"canCreateActivityCatalogs": a.CatalogCreate && !a.Beta,
	}
	if mobile {
		props["next_before"] = nextBefore
		return web.JSON(props).WithHeader("Cache-Control", "private, no-store")
	}
	if value := r.URL.Query().Get("complete_activity"); value != "" {
		if !a.AgendaView || !a.AgendaComplete {
			return web.Abort(http.StatusForbidden)
		}
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			return web.Abort(http.StatusNotFound)
		}
		pending, err := activityRows(r, actor, a, id, 0, false, true)
		if err != nil {
			return web.Fail(err)
		}
		if len(pending) == 0 || (pending[0].Status != "programada" && pending[0].Status != "pospuesta") {
			return web.Abort(http.StatusNotFound)
		}
		if !pending[0].CanComplete {
			return web.Abort(http.StatusForbidden)
		}
		pending[0].CanEdit = true
		props["completion"] = pending[0]
	}
	return inertia.Render("Activities/Index", props).WithHeader("Cache-Control", "private, no-store")
}

func (f *ActivityForm) validate() error {
	for _, item := range []struct {
		field    string
		value    *string
		max      int
		required bool
	}{
		{"municipality", &f.Municipality, 120, true}, {"street", &f.Street, 180, true}, {"street_number", &f.StreetNumber, 40, true}, {"neighborhood", &f.Neighborhood, 180, true}, {"liaison", &f.Liaison, 255, false},
		{"operational_cell", &f.OperationalCell, 180, false}, {"official_unit", &f.OfficialUnit, 180, false},
		{"description", &f.Description, 10000, true}, {"attendance_notes", &f.AttendanceNotes, 10000, false}, {"agreements", &f.Agreements, 10000, false}, {"contact", &f.Contact, 4000, false},
	} {
		*item.value = strings.TrimSpace(*item.value)
		if item.required && *item.value == "" {
			return invalid(item.field, "Este campo es obligatorio.")
		}
		if utf8.RuneCountInString(*item.value) > item.max {
			return invalid(item.field, fmt.Sprintf("Máximo %d caracteres.", item.max))
		}
	}
	if !validMunicipality(f.Municipality) {
		return invalid("municipality", "Selecciona un municipio de Michoacán.")
	}
	f.Place = f.Street + " " + f.StreetNumber + ", " + f.Neighborhood
	if f.Attendees == nil || *f.Attendees < 1 {
		return invalid("attendees", "Registra al menos un asistente.")
	}
	if f.SectorID <= 0 {
		return invalid("sector_id", "Selecciona un sector.")
	}
	if f.ActivityTypeID <= 0 {
		return invalid("activity_type_id", "Selecciona un tipo de actividad.")
	}
	switch f.Status {
	case "realizada":
	default:
		return invalid("status", "Las actividades programadas, pospuestas y canceladas se gestionan desde la agenda.")
	}
	for _, item := range []struct {
		field string
		value *int64
	}{{"attendees", f.Attendees}, {"children", f.Children}, {"students", f.Students}} {
		if item.value != nil && (*item.value < 0 || *item.value > 4294967295) {
			return invalid(item.field, "La cantidad debe ser un entero no negativo dentro del rango permitido.")
		}
	}
	return nil
}

func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func manualDate(f *ActivityForm, a access) (any, any, error) {
	if !a.ManualDate || strings.TrimSpace(f.ActivityAt) == "" {
		return nil, nil, nil
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		return nil, nil, err
	}
	date, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(f.ActivityAt), zone)
	if err != nil || date.Year() < 1000 || date.Year() > 9998 {
		return nil, nil, invalid("activity_at", "Escribe una fecha y hora válidas.")
	}
	if date.After(time.Now()) {
		return nil, nil, invalid("activity_at", "La fecha de realización no puede estar en el futuro.")
	}
	reason := strings.TrimSpace(f.DateOverrideReason)
	if reason == "" || utf8.RuneCountInString(reason) > 500 {
		return nil, nil, invalid("date_override_reason", "Indica el motivo de la fecha manual (hasta 500 caracteres).")
	}
	return date.UTC().Format("2006-01-02 15:04:05.000000"), reason, nil
}

func location(f *ActivityForm, a access, creating bool) (bool, any, any, any, any, any, error) {
	if !creating && (!a.ManualLocation || f.LocationSource == "") {
		return false, nil, nil, nil, nil, nil, nil
	}
	if f.LocationSource != "gps" && f.LocationSource != "manual" {
		return false, nil, nil, nil, nil, nil, invalid("location_source", "Obtén la ubicación de la actividad.")
	}
	if f.LocationSource == "manual" && !a.ManualLocation {
		return false, nil, nil, nil, nil, nil, errForbidden
	}
	if f.Latitude == nil || math.IsNaN(*f.Latitude) || math.IsInf(*f.Latitude, 0) || *f.Latitude < -90 || *f.Latitude > 90 {
		return false, nil, nil, nil, nil, nil, invalid("latitude", "Latitud inválida.")
	}
	if f.Longitude == nil || math.IsNaN(*f.Longitude) || math.IsInf(*f.Longitude, 0) || *f.Longitude < -180 || *f.Longitude > 180 {
		return false, nil, nil, nil, nil, nil, invalid("longitude", "Longitud inválida.")
	}
	var accuracy any
	if f.LocationSource == "gps" {
		if f.LocationAccuracyM == nil || math.IsNaN(*f.LocationAccuracyM) || math.IsInf(*f.LocationAccuracyM, 0) || *f.LocationAccuracyM < 0 || *f.LocationAccuracyM > 99999999.99 {
			return false, nil, nil, nil, nil, nil, invalid("location_accuracy_m", "Precisión GPS inválida. Obtén nuevamente la ubicación.")
		}
		accuracy = *f.LocationAccuracyM
	}
	var reason any
	if f.LocationSource == "manual" || !creating {
		text := strings.TrimSpace(f.LocationOverrideReason)
		if text == "" || utf8.RuneCountInString(text) > 500 {
			return false, nil, nil, nil, nil, nil, invalid("location_override_reason", "Indica el motivo de la ubicación manual o de su corrección (hasta 500 caracteres).")
		}
		reason = text
	}
	return true, *f.Latitude, *f.Longitude, f.LocationSource, accuracy, reason, nil
}

type lockedActivity struct {
	Status         string `json:"status"`
	UserID         int64  `json:"user_id"`
	SectorID       int64  `json:"sector_id"`
	ActivityTypeID int64  `json:"activity_type_id"`
	IsTest         bool   `json:"is_test"`
}

func lockActivity(ctx context.Context, id, userID int64, a access) (lockedActivity, error) {
	return db.SelectOne[lockedActivity](ctx, `SELECT user_id, sector_id, activity_type_id, is_test, status FROM activities WHERE id=? AND deleted_at IS NULL AND is_test=? AND (?=0 OR user_id=?) FOR UPDATE`, id, a.Beta, a.Beta, userID)
}

func checkCatalogs(ctx context.Context, f *ActivityForm, old lockedActivity, beta bool) error {
	for _, item := range []struct {
		table, field string
		id, previous int64
	}{{"activity_sectors", "sector_id", f.SectorID, old.SectorID}, {"activity_types", "activity_type_id", f.ActivityTypeID, old.ActivityTypeID}} {
		active, err := db.SelectOne[int](ctx, `SELECT is_active FROM `+item.table+` WHERE id=? AND is_test=? FOR UPDATE`, item.id, beta)
		if db.IsNotFound(err) {
			return invalid(item.field, "La opción ya no existe.")
		}
		if err != nil {
			return err
		}
		if active != 1 && item.id != item.previous {
			return invalid(item.field, "Selecciona una opción activa.")
		}
	}
	return nil
}

func audit(ctx context.Context, r *web.Request, actor *models.User, event string, id int64, description string) error {
	_, err := db.Exec(ctx, `INSERT INTO audit_logs (user_id, actor_name, event, module, entity_type, entity_id, description, ip_address, created_at) VALUES (?, ?, ?, 'actividades', 'Activity', ?, ?, ?, NOW())`, actor.ID, actor.Name, event, strconv.FormatInt(id, 10), description, r.IP())
	return err
}

func failure(err error) *web.Response {
	var e *fieldError
	if errors.As(err, &e) {
		return web.Invalid(e.field, e.message)
	}
	if errors.Is(err, errForbidden) {
		return web.Abort(http.StatusForbidden)
	}
	if errors.Is(err, errHidden) || db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	return web.Fail(err)
}

func Store(r *web.Request) *web.Response     { return save(r, true, false, false) }
func Update(r *web.Request) *web.Response    { return save(r, false, false, false) }
func APIStore(r *web.Request) *web.Response  { return save(r, true, true, false) }
func APIUpdate(r *web.Request) *web.Response { return save(r, false, true, false) }

func AgendaComplete(r *web.Request) *web.Response    { return save(r, false, false, true) }
func APIAgendaComplete(r *web.Request) *web.Response { return save(r, false, true, true) }

var clientUUIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func save(r *web.Request, creating, mobile, completing bool) *web.Response {
	actor, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	if completing && (!a.AgendaView || !a.AgendaComplete) {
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
	form, err := r.Validate[ActivityForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := form.validate(); err != nil {
		return failure(err)
	}
	uuid := strings.ToLower(strings.TrimSpace(form.ClientUUID))
	var captured *time.Time
	var payloadHash string
	if uuid != "" {
		if !mobile || !creating || !clientUUIDPattern.MatchString(uuid) {
			return web.Invalid("client_uuid", "Identificador de alta inválido.")
		}
		form.ClientUUID = uuid
		if form.CapturedAt != "" {
			t, e := time.Parse(time.RFC3339Nano, form.CapturedAt)
			if e != nil || t.After(time.Now().Add(5*time.Minute)) {
				return web.Invalid("captured_at", "Fecha de captura inválida. Revisa el reloj del dispositivo.")
			}
			utc := t.UTC()
			captured = &utc
			form.CapturedAt = utc.Format(time.RFC3339Nano)
		}
		encoded, e := json.Marshal(form)
		if e != nil {
			return web.Fail(e)
		}
		hash := sha256.Sum256(encoded)
		payloadHash = hex.EncodeToString(hash[:])
	} else if form.CapturedAt != "" {
		return web.Invalid("client_uuid", "La captura diferida requiere un UUID.")
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		a, err := permissions(ctx, actor.ID)
		if err != nil {
			return err
		}
		if completing && (!a.AgendaView || !a.AgendaComplete) {
			return errForbidden
		}
		var old lockedActivity
		if creating {
			if !a.Create || !a.canView(true, true) {
				return errForbidden
			}
			if uuid != "" {
				if _, err := db.Exec(ctx, `INSERT INTO mobile_activity_submissions(user_id,is_test,client_uuid,payload_hash,captured_at) VALUES (?,?,?,?,?) ON DUPLICATE KEY UPDATE client_uuid=client_uuid`, actor.ID, a.Beta, uuid, payloadHash, captured); err != nil {
					return err
				}
				type submission struct {
					ActivityID  *int64 `json:"activity_id"`
					PayloadHash string `json:"payload_hash"`
				}
				existing, err := db.SelectOne[submission](ctx, `SELECT activity_id,payload_hash FROM mobile_activity_submissions WHERE user_id=? AND is_test=? AND client_uuid=? FOR UPDATE`, actor.ID, a.Beta, uuid)
				if err != nil {
					return err
				}
				if existing.PayloadHash != payloadHash {
					return invalid("client_uuid", "El UUID ya pertenece a otro envío. No se modificó ningún registro.")
				}
				if existing.ActivityID != nil {
					id = *existing.ActivityID
					return nil
				}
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
			own := old.UserID == actor.ID
			team, err := sameTurn(ctx, actor.ID, old.UserID)
			if err != nil {
				return err
			}
			if !a.canView(own, team) {
				return errHidden
			}
			if !a.canEdit(own, team) {
				return errForbidden
			}
		}
		if !creating {
			if completing && old.Status != "programada" && old.Status != "pospuesta" {
				return invalid("status", "Esta actividad ya no está pendiente de realización.")
			}
			if !completing && old.Status != "realizada" {
				return invalid("status", "Gestiona esta actividad desde la agenda.")
			}
		}
		if err := checkCatalogs(ctx, &form, old, a.Beta); err != nil {
			return err
		}
		date, dateReason, err := manualDate(&form, a)
		if err != nil {
			return err
		}
		if creating && captured != nil && a.ManualDate && date == nil && !captured.Before(time.Now().Add(-7*24*time.Hour)) && !captured.After(time.Now()) {
			date = captured.Format("2006-01-02 15:04:05.000000")
			dateReason = "Hora de captura declarada por dispositivo móvil"
		}
		changeLocation, lat, lon, source, accuracy, locationReason, err := location(&form, a, completing || (creating && !a.Beta))
		if err != nil {
			return err
		}
		if creating {
			result, err := db.Exec(ctx, `INSERT INTO activities (user_id,is_test,sector_id,activity_type_id,activity_at,status,municipality,place,street,street_number,neighborhood,liaison,operational_cell,official_unit,description,attendees,children,students,attendance_notes,agreements,contact,latitude,longitude,location_source,location_accuracy_m,date_override_reason,location_override_reason,created_at,updated_at)
   VALUES (?,?,?,?,COALESCE(?,UTC_TIMESTAMP(6)),?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,UTC_TIMESTAMP(6),UTC_TIMESTAMP(6))`, actor.ID, a.Beta, form.SectorID, form.ActivityTypeID, date, form.Status, form.Municipality, form.Place, form.Street, form.StreetNumber, form.Neighborhood, nullable(form.Liaison), nullable(form.OperationalCell), nullable(form.OfficialUnit), form.Description, form.Attendees, form.Children, form.Students, nullable(form.AttendanceNotes), nullable(form.Agreements), nullable(form.Contact), lat, lon, source, accuracy, dateReason, locationReason)
			if err != nil {
				return err
			}
			id, err = result.LastInsertId()
			if err != nil {
				return err
			}
			if uuid != "" {
				if _, err := db.Exec(ctx, `UPDATE mobile_activity_submissions SET activity_id=? WHERE user_id=? AND is_test=? AND client_uuid=?`, id, actor.ID, a.Beta, uuid); err != nil {
					return err
				}
			}
			return audit(ctx, r, actor, "actividades.crear", id, fmt.Sprintf("Registro de actividad; fecha manual: %t; origen de ubicación: %s; captura móvil: %s", date != nil, form.LocationSource, form.CapturedAt))
		}
		if completing {
			_, err = db.Exec(ctx, `UPDATE activities SET scheduled_at=COALESCE(scheduled_at,activity_at),activity_at=COALESCE(?,UTC_TIMESTAMP(6)),date_override_reason=? WHERE id=?`, date, dateReason, id)
			if err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, `UPDATE activities SET sector_id=?,activity_type_id=?,status=?,municipality=?,place=?,street=?,street_number=?,neighborhood=?,liaison=?,operational_cell=?,official_unit=?,description=?,attendees=?,children=?,students=?,attendance_notes=?,agreements=?,updated_by=?,updated_at=UTC_TIMESTAMP(6) WHERE id=?`, form.SectorID, form.ActivityTypeID, form.Status, form.Municipality, form.Place, form.Street, form.StreetNumber, form.Neighborhood, nullable(form.Liaison), nullable(form.OperationalCell), nullable(form.OfficialUnit), form.Description, form.Attendees, form.Children, form.Students, nullable(form.AttendanceNotes), nullable(form.Agreements), actor.ID, id)
		if err != nil {
			return err
		}
		if a.ViewContact {
			_, err = db.Exec(ctx, `UPDATE activities SET contact=?,updated_at=UTC_TIMESTAMP(6) WHERE id=?`, nullable(form.Contact), id)
			if err != nil {
				return err
			}
		}
		if date != nil {
			_, err = db.Exec(ctx, `UPDATE activities SET activity_at=?,date_override_reason=?,updated_at=UTC_TIMESTAMP(6) WHERE id=?`, date, dateReason, id)
			if err != nil {
				return err
			}
		}
		if changeLocation {
			_, err = db.Exec(ctx, `UPDATE activities SET latitude=?,longitude=?,location_source=?,location_accuracy_m=?,location_override_reason=?,updated_at=UTC_TIMESTAMP(6) WHERE id=?`, lat, lon, source, accuracy, locationReason, id)
			if err != nil {
				return err
			}
		}
		if completing {
			return audit(ctx, r, actor, "agenda.realizar", id, "Actividad de agenda realizada; se conservaron su folio y fecha programada")
		}
		return audit(ctx, r, actor, "actividades.editar", id, fmt.Sprintf("Actualización de actividad; fecha modificada: %t; ubicación modificada: %t", date != nil, changeLocation))
	})
	if err != nil {
		return failure(err)
	}
	if mobile {
		status := http.StatusOK
		if creating {
			status = http.StatusCreated
		}
		return web.JSON(map[string]any{"id": id, "message": "Actividad guardada correctamente."}).WithStatus(status).WithHeader("Cache-Control", "private, no-store")
	}
	r.Session().Flash("status", "Actividad guardada correctamente.")
	if creating || completing {
		return web.Redirect(baseURL + "?created_activity=" + strconv.FormatInt(id, 10))
	}
	return web.Redirect(baseURL)
}

func Destroy(r *web.Request) *web.Response    { return destroy(r, false) }
func APIDestroy(r *web.Request) *web.Response { return destroy(r, true) }

func destroy(r *web.Request, mobile bool) *web.Response {
	actor, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	if !a.Delete || !a.hasView() {
		return web.Abort(http.StatusForbidden)
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[DeleteForm]()
	if err != nil {
		return web.Fail(err)
	}
	reason := strings.TrimSpace(form.DeletionReason)
	if reason == "" || utf8.RuneCountInString(reason) > 500 {
		return web.Invalid("deletion_reason", "Indica el motivo de eliminación (hasta 500 caracteres).")
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		a, err := permissions(ctx, actor.ID)
		if err != nil {
			return err
		}
		if !a.Delete {
			return errForbidden
		}
		old, err := lockActivity(ctx, id, actor.ID, a)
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
		if old.Status != "realizada" {
			return invalid("deletion_reason", "Cancela la cita desde la agenda para conservar su historial.")
		}
		_, err = db.Exec(ctx, `UPDATE activities SET deleted_at=UTC_TIMESTAMP(6),deleted_by=?,deletion_reason=?,updated_at=UTC_TIMESTAMP(6),updated_by=? WHERE id=?`, actor.ID, reason, actor.ID, id)
		if err != nil {
			return err
		}
		return audit(ctx, r, actor, "actividades.eliminar", id, "Eliminación lógica de actividad")
	})
	if err != nil {
		return failure(err)
	}
	if mobile {
		return web.JSON(map[string]any{"id": id, "message": "Actividad eliminada correctamente."}).WithHeader("Cache-Control", "private, no-store")
	}
	r.Session().Flash("status", "Actividad eliminada correctamente.")
	return web.Redirect(baseURL)
}

func ReverseGeocode(r *web.Request) *web.Response {
	_, a, denied := authorize(r)
	if denied != nil {
		return denied
	}
	if !((a.Create && a.canView(true, true)) || (a.ManualLocation && a.hasEdit() && a.hasView())) {
		return web.Abort(http.StatusForbidden)
	}
	endpoint := strings.TrimSpace(os.Getenv("ACTIVITY_GEOCODER_URL"))
	if endpoint == "" {
		return web.JSON(map[string]string{"message": "Geocodificación no configurada."}).WithStatus(http.StatusServiceUnavailable)
	}
	input, err := r.JSON[struct {
		Latitude  *float64 `json:"latitude"`
		Longitude *float64 `json:"longitude"`
	}]()
	if err != nil || input.Latitude == nil || input.Longitude == nil || math.IsNaN(*input.Latitude) || math.IsNaN(*input.Longitude) || *input.Latitude < -90 || *input.Latitude > 90 || *input.Longitude < -180 || *input.Longitude > 180 {
		return web.JSON(map[string]string{"message": "Coordenadas inválidas."}).WithStatus(http.StatusBadRequest)
	}
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return web.JSON(map[string]string{"message": "Geocodificación no disponible."}).WithStatus(http.StatusServiceUnavailable)
	}
	q := u.Query()
	q.Set("lat", strconv.FormatFloat(*input.Latitude, 'f', 6, 64))
	q.Set("lon", strconv.FormatFloat(*input.Longitude, 'f', 6, 64))
	q.Set("format", "jsonv2")
	q.Set("addressdetails", "1")
	q.Set("accept-language", "es")
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(r, http.MethodGet, u.String(), nil)
	if err != nil {
		return web.JSON(map[string]string{"message": "Geocodificación no disponible."}).WithStatus(http.StatusServiceUnavailable)
	}
	req.Header.Set("User-Agent", "ProximidadSocial/1.0")
	req.Header.Set("Accept", "application/json")
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return web.JSON(map[string]string{"message": "No se pudo consultar el domicilio."}).WithStatus(http.StatusBadGateway)
	}
	defer resp.Body.Close()
	var result struct {
		Address map[string]string `json:"address"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&result) != nil {
		return web.JSON(map[string]string{"message": "No se encontró un domicilio."}).WithStatus(http.StatusBadGateway)
	}
	addr := result.Address
	if addr["country_code"] != "mx" || !(strings.Contains(strings.ToLower(addr["state"]), "michoac") || addr["ISO3166-2-lvl4"] == "MX-MIC") {
		return web.JSON(map[string]string{"message": "La ubicación no se identificó en Michoacán."}).WithStatus(http.StatusUnprocessableEntity)
	}
	pick := func(keys ...string) string {
		for _, key := range keys {
			if v := strings.TrimSpace(addr[key]); v != "" {
				return v
			}
		}
		return ""
	}
	municipality := ""
	for _, key := range []string{"municipality", "county", "city", "town"} {
		for _, name := range municipalities {
			if strings.EqualFold(strings.TrimSpace(addr[key]), name) {
				municipality = name
				break
			}
		}
		if municipality != "" {
			break
		}
	}
	return web.JSON(map[string]string{"street": pick("road", "pedestrian", "footway"), "street_number": pick("house_number"), "neighborhood": pick("neighbourhood", "suburb", "quarter", "residential", "village"), "municipality": municipality})
}
