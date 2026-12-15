package dashboard

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"app/models"
	"app/services"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

const feedPageSize = 10

type FeedPost struct {
	PhotoCount   int64  `json:"photo_count"`
	ID           int64  `json:"id"`
	Sector       string `json:"sector"`
	ActivityType string `json:"activity_type"`
	Municipality string `json:"municipality"`
	Status       string `json:"status"`
	PublishedAt  string `json:"published_at"`
	Attendees    *int64 `json:"attendees"`
	Legacy       bool   `json:"legacy"`
}

type FeedPage struct {
	Posts      []FeedPost `json:"posts"`
	NextCursor string     `json:"next_cursor"`
}

type feedCursor struct {
	At string `json:"at"`
	ID int64  `json:"id"`
}

func decodeCursor(value string) (*feedCursor, error) {
	if value == "" {
		return nil, nil
	}
	if len(value) > 256 {
		return nil, fmt.Errorf("invalid cursor")
	}
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	var c feedCursor
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, err
	}
	if _, err := time.Parse("2006-01-02 15:04:05.000000", c.At); err != nil || c.ID <= 0 {
		return nil, fmt.Errorf("invalid cursor")
	}
	return &c, nil
}

func loadFeed(r *web.Request, userID int64, viewTeam, viewAll, beta bool, cursor *feedCursor) (FeedPage, error) {
	result := FeedPage{Posts: []FeedPost{}}
	query := `SELECT a.id, s.name AS sector, t.name AS activity_type, a.municipality, a.status,
 DATE_FORMAT(a.activity_at, '%Y-%m-%dT%H:%i:%s.%fZ') AS published_at,
 a.attendees, (a.legacy_poa_folio IS NOT NULL) AS legacy,
 (SELECT COUNT(*) FROM activity_photos p WHERE p.activity_id=a.id) AS photo_count
 FROM activities a
 JOIN activity_sectors s ON s.id = a.sector_id
 JOIN activity_types t ON t.id = a.activity_type_id
 WHERE a.deleted_at IS NULL AND a.status='realizada' AND a.is_test=?`
	args := []any{beta}
	if viewTeam && !viewAll {
		query += ` AND (a.user_id=? OR EXISTS (
		 SELECT 1 FROM personals actor_personal
		 INNER JOIN personals owner_personal ON owner_personal.turno=actor_personal.turno
		 WHERE actor_personal.user_id=? AND owner_personal.user_id=a.user_id
		 AND actor_personal.turno<>'' AND actor_personal.deleted_at IS NULL AND owner_personal.deleted_at IS NULL
		))`
		args = append(args, userID, userID)
	} else if !viewAll {
		query += ` AND a.user_id = ?`
		args = append(args, userID)
	}
	if cursor != nil {
		query += ` AND (a.activity_at < ? OR (a.activity_at = ? AND a.id < ?))`
		args = append(args, cursor.At, cursor.At, cursor.ID)
	}
	query += ` ORDER BY a.activity_at DESC, a.id DESC LIMIT 11`
	posts, err := db.Select[FeedPost](r, query, args...)
	if err != nil {
		return result, err
	}
	if len(posts) > feedPageSize {
		posts = posts[:feedPageSize]
		last := posts[len(posts)-1]
		at, err := time.Parse(time.RFC3339Nano, last.PublishedAt)
		if err != nil {
			return result, err
		}
		raw, err := json.Marshal(feedCursor{At: at.UTC().Format("2006-01-02 15:04:05.000000"), ID: last.ID})
		if err != nil {
			return result, err
		}
		result.NextCursor = base64.RawURLEncoding.EncodeToString(raw)
	}
	if posts != nil {
		result.Posts = posts
	}
	return result, nil
}

func activityAccess(r *web.Request, userID int64) (bool, bool, bool, bool, error) {
	own, err := services.HasPermission(r, userID, "actividades.ver")
	if err != nil {
		return false, false, false, false, err
	}
	team, err := services.HasPermission(r, userID, "actividades.ver_equipo")
	if err != nil {
		return false, false, false, false, err
	}
	all, err := services.HasPermission(r, userID, "actividades.ver_todas")
	if err != nil {
		return false, false, false, false, err
	}
	beta, err := services.IsBetaTester(r, userID)
	if beta {
		team = false
		all = false
	}
	return own, team, all, beta, err
}

func Show(r *web.Request) *web.Response    { return show(r, false) }
func APIShow(r *web.Request) *web.Response { return show(r, true) }

func show(r *web.Request, mobile bool) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	canViewSettings, err := services.HasPermission(r, user.ID, "configuracion.ver")
	if err != nil {
		return web.Fail(err)
	}
	canManageSettings, err := services.HasPermission(r, user.ID, "configuracion.editar")
	if err != nil {
		return web.Fail(err)
	}
	own, team, all, beta, err := activityAccess(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	feed := FeedPage{Posts: []FeedPost{}}
	if own || team || all {
		feed, err = loadFeed(r, user.ID, team, all, beta, nil)
		if err != nil {
			return web.Fail(err)
		}
	}
	props := inertia.Props{
		"user":              user,
		"canViewSettings":   canViewSettings,
		"canManageSettings": canManageSettings,
		"canViewActivities": own || team || all,
		"feed":              feed,
		"demo_mode":         beta,
		"demo_label":        map[bool]string{true: "MODO DE PRUEBAS", false: ""}[beta],
	}
	if mobile {
		return web.JSON(props).WithHeader("Cache-Control", "private, no-store")
	}
	return inertia.Render("Dashboard", props)
}

func Feed(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	own, team, all, beta, err := activityAccess(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !own && !team && !all {
		return web.Abort(http.StatusForbidden)
	}
	input, err := r.JSON[struct {
		Cursor string `json:"cursor"`
	}]()
	if err != nil {
		return web.JSON(map[string]string{"message": "Solicitud inválida."}).WithStatus(http.StatusBadRequest)
	}
	cursor, err := decodeCursor(input.Cursor)
	if err != nil {
		return web.JSON(map[string]string{"message": "Cursor inválido."}).WithStatus(http.StatusBadRequest)
	}
	feed, err := loadFeed(r, user.ID, team, all, beta, cursor)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(feed).WithHeader("Cache-Control", "private, no-store")
}
