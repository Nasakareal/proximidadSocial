package api

import (
	"app/models"
	"app/services"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"net/http"
	"strings"
)

func RegisterPush(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	session, err := services.AuthenticateMobileToken(r, r.BearerToken())
	if err != nil {
		return web.Abort(http.StatusUnauthorized)
	}
	input, err := r.JSON[struct {
		Token string `json:"token"`
	}]()
	if err != nil {
		return web.Invalid("token", "Token inválido.")
	}
	token := strings.TrimSpace(input.Token)
	if len(token) < 20 || len(token) > 1024 {
		return web.Invalid("token", "Token inválido.")
	}
	for _, c := range token {
		if c < 33 || c > 126 {
			return web.Invalid("token", "Token inválido.")
		}
	}
	hash, err := services.PushAccessHash(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `DELETE d FROM mobile_push_devices d JOIN personal_access_tokens t ON t.id=d.session_id WHERE t.user_id=? AND t.device_id=? AND d.token_hash<>?`, user.ID, session.DeviceID, services.HashToken(token)); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `INSERT INTO mobile_push_devices(token_hash,fcm_token,session_id,user_id,access_hash) VALUES(?,?,?,?,?) ON DUPLICATE KEY UPDATE session_id=VALUES(session_id),user_id=VALUES(user_id),access_hash=VALUES(access_hash),registered_at=UTC_TIMESTAMP(6)`, services.HashToken(token), token, session.ID, user.ID, hash)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"registered": true}).WithHeader("Cache-Control", "private, no-store")
}

type notificationRow struct {
	Title  string `json:"title"`
	Body   string `json:"body"`
	SentAt string `json:"sent_at"`
}

func Notifications(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Abort(http.StatusUnauthorized)
	}
	rows, err := db.Select[notificationRow](r, `SELECT title,body,DATE_FORMAT(MAX(sent_at),'%Y-%m-%dT%H:%i:%sZ') AS sent_at FROM mobile_push_deliveries WHERE user_id=? AND title<>'' GROUP BY event_hash,title,body ORDER BY MAX(sent_at) DESC LIMIT 100`, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []notificationRow{}
	}
	return web.JSON(map[string]any{"rows": rows}).WithHeader("Cache-Control", "private, no-store")
}
