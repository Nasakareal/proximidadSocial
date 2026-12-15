package activities

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const mapLimit = 250

type MapPoint struct {
	ID           int64   `json:"id"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Municipality string  `json:"municipality"`
	Sector       string  `json:"sector"`
	ActivityType string  `json:"activity_type"`
	Status       string  `json:"status"`
	ActivityAt   string  `json:"activity_at"`
	Attendees    *int64  `json:"attendees"`
	Legacy       bool    `json:"legacy"`
}

type MapCounts struct {
	Total   int64 `json:"total"`
	Located int64 `json:"located"`
	Visible int64 `json:"visible"`
}

type MapResult struct {
	Points []MapPoint `json:"points"`
	Counts MapCounts  `json:"counts"`
	Limit  int        `json:"limit"`
}

func MapIndex(r *web.Request) *web.Response    { return mapIndex(r, false, false) }
func APIMapIndex(r *web.Request) *web.Response { return mapIndex(r, true, false) }
func APICatalogs(r *web.Request) *web.Response { return mapIndex(r, true, true) }

func mapIndex(r *web.Request, mobile, catalogsOnly bool) *web.Response {
	actor, a, failure := authorize(r)
	if failure != nil {
		return failure
	}
	if (!catalogsOnly && !a.Map) || !a.hasView() {
		return web.Abort(http.StatusForbidden)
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
		"user": actor, "canViewActivities": true, "canViewAllActivities": a.ViewAll || a.ViewTeam,
		"canViewSettings": a.ViewSettings, "canManageSettings": a.EditSettings,
		"sectors": sectors, "types": types, "municipalities": municipalities,
		"tileURL":         strings.TrimSpace(os.Getenv("ACTIVITY_MAP_TILE_URL")),
		"tileAttribution": strings.TrimSpace(os.Getenv("ACTIVITY_MAP_TILE_ATTRIBUTION")),
	}
	if mobile {
		return web.JSON(props).WithHeader("Cache-Control", "private, no-store")
	}
	return inertia.Render("Activities/Map", props).WithHeader("Cache-Control", "private, no-store")
}

func MapPoints(r *web.Request) *web.Response {
	actor, a, failure := authorize(r)
	if failure != nil {
		return failure
	}
	if !a.Map || !a.hasView() {
		return web.Abort(http.StatusForbidden)
	}
	bad := func(message string) *web.Response {
		return web.JSON(map[string]string{"message": message}).WithStatus(http.StatusBadRequest).WithHeader("Cache-Control", "private, no-store")
	}
	q := r.URL.Query()
	bounds := make([]float64, 4)
	for i, name := range []string{"south", "north", "west", "east"} {
		v, err := strconv.ParseFloat(q.Get(name), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return bad("Límites del mapa inválidos.")
		}
		bounds[i] = v
	}
	south, north, west, east := bounds[0], bounds[1], bounds[2], bounds[3]
	if south < -90 || north > 90 || west < -180 || east > 180 || south >= north || west >= east {
		return bad("Límites del mapa inválidos.")
	}
	where := ` FROM activities a WHERE a.deleted_at IS NULL AND a.status='realizada' AND a.is_test=?`
	args := []any{a.Beta}
	if q.Get("own") == "1" || (!a.ViewAll && !a.ViewTeam) {
		where += ` AND a.user_id = ?`
		args = append(args, actor.ID)
	} else if a.ViewTeam && !a.ViewAll {
		where += ` AND (a.user_id=? OR EXISTS (
		 SELECT 1 FROM personals actor_personal
		 INNER JOIN personals owner_personal ON owner_personal.turno=actor_personal.turno
		 WHERE actor_personal.user_id=? AND owner_personal.user_id=a.user_id
		 AND actor_personal.turno<>'' AND actor_personal.deleted_at IS NULL AND owner_personal.deleted_at IS NULL
		))`
		args = append(args, actor.ID, actor.ID)
	}
	for _, f := range []struct{ key, column string }{{"sector", "sector_id"}, {"type", "activity_type_id"}} {
		if value := q.Get(f.key); value != "" {
			id, err := strconv.ParseInt(value, 10, 64)
			if err != nil || id <= 0 {
				return bad("Catálogo inválido.")
			}
			where += " AND a." + f.column + " = ?"
			args = append(args, id)
		}
	}
	if city := q.Get("municipality"); city != "" {
		if !validMunicipality(city) {
			return bad("Municipio inválido.")
		}
		where += ` AND a.municipality = ?`
		args = append(args, city)
	}
	if status := q.Get("status"); status != "" {
		switch status {
		case "realizada", "programada", "cancelada", "pospuesta":
		default:
			return bad("Estado inválido.")
		}
		where += ` AND a.status = ?`
		args = append(args, status)
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		return web.Fail(err)
	}
	var from, until time.Time
	if value := q.Get("from"); value != "" {
		from, err = time.ParseInLocation("2006-01-02", value, zone)
		if err != nil {
			return bad("Fecha inicial inválida.")
		}
		where += ` AND a.activity_at >= ?`
		args = append(args, from.UTC().Format("2006-01-02 15:04:05"))
	}
	if value := q.Get("to"); value != "" {
		until, err = time.ParseInLocation("2006-01-02", value, zone)
		if err != nil || (!from.IsZero() && until.Before(from)) {
			return bad("Fecha final inválida.")
		}
		where += ` AND a.activity_at < ?`
		args = append(args, until.AddDate(0, 0, 1).UTC().Format("2006-01-02 15:04:05"))
	}
	location := `a.latitude BETWEEN -90 AND 90 AND a.longitude BETWEEN -180 AND 180`
	viewport := `a.latitude BETWEEN ? AND ? AND a.longitude BETWEEN ? AND ?`
	countArgs := append([]any{south, north, west, east}, args...)
	counts, err := db.Select[MapCounts](r, `SELECT COUNT(*) AS total, COALESCE(SUM(CASE WHEN `+location+` THEN 1 ELSE 0 END),0) AS located, COALESCE(SUM(CASE WHEN `+viewport+` THEN 1 ELSE 0 END),0) AS visible`+where, countArgs...)
	if err != nil {
		return web.Fail(err)
	}
	result := MapResult{Points: []MapPoint{}, Limit: mapLimit}
	if len(counts) > 0 {
		result.Counts = counts[0]
	}
	pointArgs := append(append([]any{}, args...), south, north, west, east)
	points, err := db.Select[MapPoint](r, `SELECT a.id, a.latitude, a.longitude, a.municipality, (SELECT s.name FROM activity_sectors s WHERE s.id=a.sector_id) AS sector, (SELECT t.name FROM activity_types t WHERE t.id=a.activity_type_id) AS activity_type, a.status, DATE_FORMAT(a.activity_at,'%Y-%m-%dT%H:%i:%sZ') AS activity_at, a.attendees, (a.legacy_poa_folio IS NOT NULL) AS legacy`+where+` AND `+location+` AND `+viewport+fmt.Sprintf(` ORDER BY a.activity_at DESC, a.id DESC LIMIT %d`, mapLimit), pointArgs...)
	if err != nil {
		return web.Fail(err)
	}
	if points != nil {
		result.Points = points
	}
	return web.JSON(result).WithHeader("Cache-Control", "private, no-store")
}
