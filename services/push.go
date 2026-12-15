package services

import (
	"context"
	"encoding/json"
	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"fmt"
	"go.laravel.com/db"
	"log/slog"
	"os"
	"time"
)

type pushGrant struct {
	Name string `json:"name"`
}

func PushAccessHash(ctx context.Context, user int64) (string, error) {
	grants, err := db.Select[pushGrant](ctx, `SELECT CONVERT(CONCAT('role:',r.id,':',r.name,':',r.is_active) USING utf8mb4) COLLATE utf8mb4_bin AS name FROM role_user ru JOIN roles r ON r.id=ru.role_id WHERE ru.user_id=? UNION ALL SELECT CONVERT(CONCAT('permission:',p.name) USING utf8mb4) COLLATE utf8mb4_bin AS name FROM role_user ru JOIN permission_role pr ON pr.role_id=ru.role_id JOIN permissions p ON p.id=pr.permission_id WHERE ru.user_id=? AND p.is_active=1 UNION ALL SELECT CONVERT(CONCAT('turn:',turno) USING utf8mb4) COLLATE utf8mb4_bin AS name FROM personals WHERE user_id=? AND deleted_at IS NULL ORDER BY name`, user, user, user)
	if err != nil {
		return "", err
	}
	// Team membership changes must invalidate the supervisor's displayed scope too.
	team, err := HasPermission(ctx, user, "actividades.ver_equipo")
	if err != nil {
		return "", err
	}
	if team {
		rows, e := db.Select[pushGrant](ctx, `SELECT DISTINCT CONCAT('team:',p.user_id,':',p.turno) AS name FROM personals a JOIN personals p ON p.turno=a.turno WHERE a.user_id=? AND a.turno<>'' AND a.deleted_at IS NULL AND p.deleted_at IS NULL AND p.user_id IS NOT NULL ORDER BY name`, user)
		if e != nil {
			return "", e
		}
		grants = append(grants, rows...)
	}
	raw, err := json.Marshal(grants)
	if err != nil {
		return "", err
	}
	return HashToken(string(raw)), nil
}

type pushDevice struct {
	TokenHash  string `json:"token_hash"`
	Token      string `json:"fcm_token"`
	SessionID  int64  `json:"session_id"`
	UserID     int64  `json:"user_id"`
	AccessHash string `json:"access_hash"`
	Valid      bool   `json:"valid"`
}
type pushAgenda struct {
	ID        int64  `json:"id"`
	Status    string `json:"status"`
	Scheduled string `json:"scheduled"`
	Updated   string `json:"updated"`
}

func RunPushNotifications(ctx context.Context) error {
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		return fmt.Errorf("GOOGLE_APPLICATION_CREDENTIALS no configurada")
	}
	app, err := firebase.NewApp(ctx, &firebase.Config{ProjectID: "proximidad-social-michoacan"})
	if err != nil {
		return err
	}
	client, err := app.Messaging(ctx)
	if err != nil {
		return err
	}
	devices, err := db.Select[pushDevice](ctx, `SELECT d.token_hash,d.fcm_token,d.session_id,d.user_id,d.access_hash,EXISTS(SELECT 1 FROM personal_access_tokens t JOIN role_user ru ON ru.user_id=t.user_id JOIN roles r ON r.id=ru.role_id WHERE t.id=d.session_id AND t.user_id=d.user_id AND t.revoked_at IS NULL AND t.expires_at>NOW() AND r.is_active=1 AND (r.name<>'beta_tester' OR EXISTS(SELECT 1 FROM beta_testers b WHERE b.user_id=t.user_id AND b.is_active=1 AND b.expires_at>NOW()))) AS valid FROM mobile_push_devices d`)
	if err != nil {
		return err
	}
	failed := 0
	for _, d := range devices {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e := processDevice(ctx, client, d); e != nil {
			slog.Warn("push: operación pendiente", "session_id", d.SessionID)
			failed++
			continue
		}
	}
	_, err = db.Exec(ctx, `DELETE FROM mobile_push_deliveries WHERE sent_at<UTC_TIMESTAMP()-INTERVAL 90 DAY`)
	if err != nil {
		return err
	}
	if failed > 0 {
		return fmt.Errorf("push: %d operaciones pendientes de %d dispositivos", failed, len(devices))
	}
	slog.Info("push: revisión completada", "devices", len(devices))
	return nil
}
func processDevice(ctx context.Context, client *messaging.Client, d pushDevice) error {
	hash, err := PushAccessHash(ctx, d.UserID)
	if err != nil {
		return err
	}
	if !d.Valid || hash != d.AccessHash {
		msg := &messaging.Message{Token: d.Token, Data: map[string]string{"type": "permissions_updated"}, Android: &messaging.AndroidConfig{Priority: "normal"}}
		if _, err := client.Send(ctx, msg); err != nil {
			if messaging.IsUnregistered(err) {
				_, e := db.Exec(ctx, `DELETE FROM mobile_push_devices WHERE token_hash=? AND session_id=?`, d.TokenHash, d.SessionID)
				return e
			}
			return err
		}
		if !d.Valid {
			_, err = db.Exec(ctx, `DELETE FROM mobile_push_devices WHERE token_hash=? AND session_id=?`, d.TokenHash, d.SessionID)
			return err
		}
		if _, err = db.Exec(ctx, `UPDATE mobile_push_devices SET access_hash=? WHERE token_hash=? AND session_id=?`, hash, d.TokenHash, d.SessionID); err != nil {
			return err
		}
	}
	canAgenda, err := HasPermission(ctx, d.UserID, "agenda.ver")
	if err != nil || !canAgenda {
		return err
	}
	own, err := HasPermission(ctx, d.UserID, "actividades.ver")
	if err != nil {
		return err
	}
	team, err := HasPermission(ctx, d.UserID, "actividades.ver_equipo")
	if err != nil {
		return err
	}
	all, err := HasPermission(ctx, d.UserID, "actividades.ver_todas")
	if err != nil {
		return err
	}
	beta, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM role_user ru JOIN roles r ON r.id=ru.role_id WHERE ru.user_id=? AND r.name='beta_tester'`, d.UserID)
	if err != nil {
		return err
	}
	if beta > 0 {
		team = false
		all = false
	}
	rows, err := db.Select[pushAgenda](ctx, `SELECT a.id,a.status,DATE_FORMAT(a.scheduled_at,'%Y-%m-%dT%H:%i:%sZ') AS scheduled,DATE_FORMAT(a.updated_at,'%Y-%m-%dT%H:%i:%s.%fZ') AS updated FROM activities a WHERE a.deleted_at IS NULL AND a.is_test=? AND a.scheduled_at IS NOT NULL AND a.status IN ('programada','pospuesta','cancelada') AND ((a.user_id=? AND (? OR ? OR ?)) OR (? AND EXISTS(SELECT 1 FROM personals p JOIN personals o ON o.turno=p.turno WHERE p.user_id=? AND o.user_id=a.user_id AND p.turno<>'' AND p.deleted_at IS NULL AND o.deleted_at IS NULL))) AND (a.updated_at>=UTC_TIMESTAMP()-INTERVAL 10 MINUTE OR a.scheduled_at BETWEEN UTC_TIMESTAMP()-INTERVAL 2 HOUR AND UTC_TIMESTAMP()+INTERVAL 24 HOUR)`, beta > 0, d.UserID, own, all, team, team, d.UserID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, a := range rows {
		at, e := time.Parse(time.RFC3339, a.Scheduled)
		if e != nil {
			continue
		}
		updated, e := time.Parse(time.RFC3339Nano, a.Updated)
		if e != nil {
			continue
		}
		if now.Sub(updated) <= 10*time.Minute && !updated.After(now.Add(time.Minute)) {
			title := "Agenda actualizada"
			if a.Status == "cancelada" {
				title = "Actividad cancelada"
			} else if a.Status == "pospuesta" {
				title = "Actividad pospuesta"
			}
			if err = sendAgenda(ctx, client, d, fmt.Sprintf("%d:change:%s", a.ID, a.Updated), title, "Consulta los cambios en tu agenda institucional."); err != nil {
				return err
			}
		}
		if a.Status == "cancelada" {
			continue
		}
		remaining := at.Sub(now)
		stage, title, body := "", "", ""
		switch {
		case remaining > time.Hour && remaining <= 24*time.Hour:
			stage = "24h"
			title = "Actividad próxima"
			body = "Tienes una actividad dentro de las próximas 24 horas."
		case remaining > 15*time.Minute && remaining <= time.Hour:
			stage = "1h"
			title = "Recordatorio de agenda"
			body = "Tienes una actividad dentro de la próxima hora."
		case remaining >= 0 && remaining <= 15*time.Minute:
			stage = "15m"
			title = "Actividad por comenzar"
			body = "Consulta tu agenda: tienes una actividad próxima."
		case remaining <= -time.Hour && remaining >= -2*time.Hour:
			stage = "late"
			title = "Realización pendiente"
			body = "Revisa si falta registrar una actividad de tu agenda."
		}
		if stage != "" {
			if err = sendAgenda(ctx, client, d, fmt.Sprintf("%d:%s:%s", a.ID, a.Scheduled, stage), title, body); err != nil {
				return err
			}
		}
	}
	return nil
}
func sendAgenda(ctx context.Context, client *messaging.Client, d pushDevice, event, title, body string) error {
	hash := HashToken(fmt.Sprintf("%d:%s", d.UserID, event))
	count, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM mobile_push_deliveries WHERE token_hash=? AND event_hash=?`, d.TokenHash, hash)
	if err != nil || count > 0 {
		return err
	}
	// Never send agenda information to a revoked or replaced session.
	live, err := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM mobile_push_devices d JOIN personal_access_tokens t ON t.id=d.session_id WHERE d.token_hash=? AND d.session_id=? AND t.revoked_at IS NULL AND t.expires_at>NOW()`, d.TokenHash, d.SessionID)
	if err != nil || live == 0 {
		return err
	}
	ttl := time.Hour
	_, err = client.Send(ctx, &messaging.Message{Token: d.Token, Notification: &messaging.Notification{Title: title, Body: body}, Data: map[string]string{"type": "agenda_updated"}, Android: &messaging.AndroidConfig{Priority: "high", TTL: &ttl, Notification: &messaging.AndroidNotification{ChannelID: "institutional_agenda", Tag: hash, DefaultSound: true}}})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `INSERT IGNORE INTO mobile_push_deliveries(token_hash,event_hash,user_id,title,body) VALUES(?,?,?,?,?)`, d.TokenHash, hash, d.UserID, title, body)
	return err
}
