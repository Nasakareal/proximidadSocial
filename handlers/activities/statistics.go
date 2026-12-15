package activities

import (
	"app/mobilehttp"
	"net/http"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type StatisticsRow struct {
	ActivityAt   string `json:"activity_at,omitempty"`
	Day          string `json:"day"`
	Hour         int    `json:"hour"`
	Sector       string `json:"sector"`
	ActivityType string `json:"activity_type"`
	Municipality string `json:"municipality"`
	Status       string `json:"status"`
	Owner        string `json:"owner"`
	Own          bool   `json:"own"`
	Legacy       bool   `json:"legacy"`
	Located      bool   `json:"located"`
	Evidence     bool   `json:"evidence"`
	Attendees    *int64 `json:"attendees"`
	Children     *int64 `json:"children"`
	Students     *int64 `json:"students"`
}

func StatisticsIndex(r *web.Request) *web.Response {
	actor, a, failure := authorize(r)
	if failure != nil {
		return failure
	}
	if !a.Statistics || !a.hasView() {
		return web.Abort(http.StatusForbidden)
	}
	zone, err := time.LoadLocation("America/Mexico_City")
	if err != nil {
		return web.Fail(err)
	}
	rows, err := db.Select[StatisticsRow](r, `SELECT DATE_FORMAT(a.activity_at,'%Y-%m-%dT%H:%i:%sZ') AS activity_at,
	 s.name AS sector, t.name AS activity_type, a.municipality, a.status,
	 CASE WHEN EXISTS (SELECT 1 FROM role_user ru JOIN roles rr ON rr.id=ru.role_id WHERE ru.user_id=a.user_id AND rr.name='super_admin') THEN 'Cuenta institucional' ELSE u.name END AS owner,
	 (a.user_id=?) AS own, (a.legacy_poa_folio IS NOT NULL) AS legacy,
	 (a.latitude IS NOT NULL AND a.longitude IS NOT NULL) AS located,
	 EXISTS (SELECT 1 FROM activity_photos p WHERE p.activity_id=a.id) AS evidence,
	 a.attendees, a.children, a.students
	 FROM activities a JOIN users u ON u.id=a.user_id JOIN activity_sectors s ON s.id=a.sector_id JOIN activity_types t ON t.id=a.activity_type_id
	 WHERE a.deleted_at IS NULL AND a.status='realizada' AND a.is_test=?
	 AND (? OR a.user_id=? OR (? AND EXISTS (
	  SELECT 1 FROM personals actor_personal
	  INNER JOIN personals owner_personal ON owner_personal.turno=actor_personal.turno
	  WHERE actor_personal.user_id=? AND owner_personal.user_id=a.user_id
	  AND actor_personal.turno<>'' AND actor_personal.deleted_at IS NULL AND owner_personal.deleted_at IS NULL
	 )))`, actor.ID, a.Beta, a.ViewAll, actor.ID, a.ViewTeam, actor.ID)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []StatisticsRow{}
	}
	for i := range rows {
		at, err := time.Parse(time.RFC3339, rows[i].ActivityAt)
		if err != nil {
			return web.Fail(err)
		}
		local := at.In(zone)
		rows[i].Day = local.Format("2006-01-02")
		rows[i].Hour = local.Hour()
		rows[i].ActivityAt = ""
	}
	return mobilehttp.View(r, "Activities/Statistics", inertia.Props{
		"user": actor, "rows": rows, "today": time.Now().In(zone).Format("2006-01-02"),
		"canExportStatistics": a.StatisticsExport, "canViewActivities": true, "canViewAllActivities": a.ViewAll || a.ViewTeam,
		"canViewSettings": a.ViewSettings, "canManageSettings": a.EditSettings,
	}).WithHeader("Cache-Control", "private, no-store")
}
