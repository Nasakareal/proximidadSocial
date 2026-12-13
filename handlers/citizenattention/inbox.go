package citizenattention

import (
	"app/mobilehttp"
	"app/models"
	"app/services"
	"context"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const permissionPrefix = "atencion_ciudadana."

var actions = []string{"ver", "ver_todas", "datos_sensibles", "responder", "asignar", "cerrar"}
var denied = errors.New("access denied")
var invalid = errors.New("invalid request")
var stale = errors.New("conflict")

type grants map[string]bool

func authorize(r *web.Request, required ...string) (*models.User, grants, *web.Response) {
	u := models.CurrentUser(r)
	if u == nil {
		return nil, nil, web.Abort(401)
	}
	beta, e := services.IsBetaTester(r, u.ID)
	if e != nil {
		return nil, nil, fail(e)
	}
	if beta {
		return nil, nil, web.Abort(403)
	}
	g := grants{}
	for _, a := range actions {
		ok, e := services.HasPermission(r, u.ID, permissionPrefix+a)
		if e != nil {
			return nil, nil, fail(e)
		}
		g[a] = ok
	}
	if !g["ver"] || !g["datos_sensibles"] {
		return nil, nil, web.Abort(403)
	}
	for _, a := range required {
		if !g[a] {
			return nil, nil, web.Abort(403)
		}
	}
	return u, g, nil
}
func fail(e error) *web.Response {
	status := 503
	switch {
	case errors.Is(e, denied):
		status = 403
	case errors.Is(e, invalid):
		status = 422
	case errors.Is(e, stale):
		status = 409
	case db.IsNotFound(e):
		status = 404
	}
	return web.JSON(map[string]string{"message": "No fue posible completar la operación."}).WithStatus(status).WithHeader("Cache-Control", "private, no-store")
}
func response(v any) *web.Response {
	return web.JSON(v).WithHeader("Cache-Control", "private, no-store")
}
func scope(g grants, id int64) (string, []any) {
	if g["ver_todas"] {
		return "1=1", nil
	}
	return "assigned_user_id=?", []any{id}
}
func audit(ctx context.Context, u, id int64, action string) error {
	_, e := db.Exec(ctx, `INSERT INTO audit_logs(user_id,event,module,entity_type,entity_id,description,created_at) VALUES (?,?,'atencion_ciudadana','CitizenConversation',?,'Operación sobre conversación privada',NOW())`, u, permissionPrefix+action, strconv.FormatInt(id, 10))
	return e
}
func Index(r *web.Request) *web.Response {
	u, g, d := authorize(r)
	if d != nil {
		return d
	}
	settings, e := services.HasPermission(r, u.ID, "configuracion.ver")
	if e != nil {
		return fail(e)
	}
	return mobilehttp.View(r, "CitizenAttention/Index", inertia.Props{"user": u, "grants": g, "configured": configured(), "enabled": enabled(), "autoMenu": autoMenu(), "canViewSettings": settings}).WithHeader("Cache-Control", "private, no-store")
}

type row struct {
	ID           int64  `json:"id"`
	Submitted    bool   `json:"submitted"`
	Phone        string `json:"phone"`
	ContactHash  string `json:"-"`
	PhonePayload string `json:"-"`
	AutoOptOut   bool   `json:"opt_out"`
	BotStage     string `json:"bot_stage"`
	Status       string `json:"status"`
	Category     string `json:"category"`
	Assigned     int64  `json:"assigned"`
	LastInbound  int64  `json:"last_inbound"`
	Updated      string `json:"updated"`
}

const rowColumns = `id,COALESCE((SELECT CASE WHEN state='accepted' THEN kind ELSE state END FROM citizen_messages WHERE conversation_id=citizen_conversations.id AND direction='out' ORDER BY id DESC LIMIT 1),'') AS bot_stage,submitted,contact_hash,phone_payload,auto_opt_out,status,category,COALESCE(assigned_user_id,0) AS assigned,last_inbound,DATE_FORMAT(updated_at,'%Y-%m-%d %H:%i') AS updated`

func List(r *web.Request) *web.Response {
	u, g, d := authorize(r)
	if d != nil {
		return d
	}
	w, args := scope(g, u.ID)
	q := r.URL.Query()
	switch q.Get("intake") {
	case "draft":
		w += " AND submitted=FALSE"
	case "", "submitted":
		w += " AND submitted=TRUE"
	case "all":
	default:
		return fail(invalid)
	}
	if s := q.Get("status"); s != "" {
		if s != "nueva" && s != "en_atencion" && s != "cerrada" {
			return fail(invalid)
		}
		w += " AND status=?"
		args = append(args, s)
	}
	if cat := q.Get("category"); cat != "" {
		switch cat {
		case "general", "especializada", "talleres", "seguimiento", "personal":
		default:
			return fail(invalid)
		}
		w += " AND category=?"
		args = append(args, cat)
	}
	page := 1
	if s := q.Get("page"); s != "" {
		n, e := strconv.Atoi(s)
		if e != nil || n < 1 || n > 100000 {
			return fail(invalid)
		}
		page = n
	}
	count, e := db.SelectOne[int](r, `SELECT COUNT(*) FROM citizen_conversations WHERE `+w, args...)
	if e != nil {
		return fail(e)
	}
	rows, e := db.Select[row](r, `SELECT `+rowColumns+` FROM citizen_conversations WHERE `+w+` ORDER BY updated_at DESC,id DESC LIMIT 30 OFFSET ?`, append(args, (page-1)*30)...)
	if e != nil {
		return fail(e)
	}
	k, e := key()
	if e != nil {
		return fail(e)
	}
	for i := range rows {
		if e = unseal(k, rows[i].ContactHash+":phone", rows[i].PhonePayload, &rows[i].Phone); e != nil {
			return fail(e)
		}
	}
	if e = audit(r, u.ID, 0, "listado"); e != nil {
		return fail(e)
	}
	return response(map[string]any{"rows": rows, "count": count})
}
func find(ctx context.Context, g grants, u, id int64, lock bool) (contact, error) {
	w, args := scope(g, u)
	q := `SELECT id,status,last_inbound,last_menu,auto_opt_out,submitted,COALESCE(assigned_user_id,0) AS assigned,contact_hash,phone_payload FROM citizen_conversations WHERE id=? AND (` + w + `)`
	if lock {
		q += " FOR UPDATE"
	}
	return db.SelectOne[contact](ctx, q, append([]any{id}, args...)...)
}

type message struct {
	ID        int64  `json:"id"`
	Direction string `json:"direction"`
	Kind      string `json:"kind"`
	State     string `json:"state"`
	Occurred  int64  `json:"occurred"`
	Actor     int64  `json:"actor"`
	Payload   string `json:"-"`
	Text      string `json:"text"`
}

func Detail(r *web.Request) *web.Response {
	u, g, d := authorize(r)
	if d != nil {
		return d
	}
	id, e := r.PathInt("id")
	if e != nil || id < 1 {
		return web.Abort(404)
	}
	k, e := key()
	if e != nil {
		return fail(e)
	}
	c, e := find(r, g, u.ID, id, false)
	if e != nil {
		return fail(e)
	}
	var phone string
	if e = unseal(k, c.ContactHash+":phone", c.PhonePayload, &phone); e != nil {
		return fail(e)
	}
	before := int64(0)
	if s := r.URL.Query().Get("before"); s != "" {
		before, e = strconv.ParseInt(s, 10, 64)
		if e != nil || before < 1 {
			return fail(invalid)
		}
	}
	q := `SELECT id,direction,kind,state,occurred,COALESCE(actor_id,0) AS actor,payload FROM citizen_messages WHERE conversation_id=?`
	args := []any{id}
	if before > 0 {
		q += " AND id<?"
		args = append(args, before)
	}
	msgs, e := db.Select[message](r, q+` ORDER BY id DESC LIMIT 100`, args...)
	if e != nil {
		return fail(e)
	}
	for i := range msgs {
		if e = unseal(k, c.ContactHash+":message", msgs[i].Payload, &msgs[i].Text); e != nil {
			return fail(e)
		}
	}
	if e = audit(r, u.ID, id, "consulta"); e != nil {
		return fail(e)
	}
	return response(map[string]any{"id": c.ID, "phone": phone, "submitted": c.Submitted, "status": c.Status, "assigned": c.Assigned, "window_open": canSend(c.LastInbound, time.Now().Unix()) && !c.AutoOptOut, "opt_out": c.AutoOptOut, "messages": msgs})
}
func Update(r *web.Request) *web.Response {
	u, g, d := authorize(r)
	if d != nil {
		return d
	}
	id, e := r.PathInt("id")
	if e != nil || id < 1 {
		return web.Abort(404)
	}
	f, e := r.JSON[struct {
		Action string `json:"action"`
	}]()
	if e != nil {
		return fail(invalid)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		c, e := find(ctx, g, u.ID, id, true)
		if e != nil {
			return e
		}
		switch f.Action {
		case "claim":
			if !g["asignar"] || !g["ver_todas"] {
				return denied
			}
			if c.Assigned != 0 || c.Status == "cerrada" {
				return stale
			}
			_, e = db.Exec(ctx, `UPDATE citizen_conversations SET assigned_user_id=?,status='en_atencion' WHERE id=?`, u.ID, id)
		case "release":
			if !g["asignar"] || !(g["ver_todas"] || c.Assigned == u.ID) {
				return denied
			}
			if c.Status == "cerrada" {
				return stale
			}
			_, e = db.Exec(ctx, `UPDATE citizen_conversations SET assigned_user_id=NULL,status='nueva' WHERE id=?`, id)
		case "submit":
			if !g["asignar"] || c.Assigned != u.ID || c.Status != "en_atencion" {
				return denied
			}
			if c.Submitted {
				return stale
			}
			_, e = db.Exec(ctx, `UPDATE citizen_conversations SET submitted=TRUE WHERE id=?`, id)
		case "close":
			if c.Status == "cerrada" {
				return stale
			}
			if !g["cerrar"] {
				return denied
			}
			_, e = db.Exec(ctx, `UPDATE citizen_conversations SET status='cerrada' WHERE id=?`, id)
		case "reopen":
			return stale
		default:
			return invalid
		}
		if e != nil {
			return e
		}
		return audit(ctx, u.ID, id, f.Action)
	})
	if e != nil {
		return fail(e)
	}
	return response(map[string]bool{"ok": true})
}
func Reply(r *web.Request) *web.Response {
	u, g, d := authorize(r, "responder")
	if d != nil {
		return d
	}
	if !enabled() || !configured() {
		return fail(errors.New("not configured"))
	}
	id, e := r.PathInt("id")
	if e != nil || id < 1 {
		return web.Abort(404)
	}
	f, e := r.JSON[struct {
		Text string `json:"text"`
		Safe bool   `json:"safe"`
	}]()
	f.Text = strings.TrimSpace(f.Text)
	if e != nil || !f.Safe || f.Text == "" || !utf8.ValidString(f.Text) || utf8.RuneCountInString(f.Text) > 4000 {
		return fail(invalid)
	}
	k, e := key()
	if e != nil {
		return fail(e)
	}
	var phone string
	var msgID int64
	e = db.Transaction(r, func(ctx context.Context) error {
		c, e := find(ctx, g, u.ID, id, true)
		if e != nil {
			return e
		}
		if c.AutoOptOut || c.Status == "cerrada" || !canSend(c.LastInbound, time.Now().Unix()) {
			return stale
		}
		if c.Assigned == 0 && c.Status == "nueva" && g["asignar"] && g["ver_todas"] {
			if _, e = db.Exec(ctx, `UPDATE citizen_conversations SET assigned_user_id=?,status='en_atencion' WHERE id=?`, u.ID, id); e != nil {
				return e
			}
			if e = audit(ctx, u.ID, id, "claim"); e != nil {
				return e
			}
		} else if c.Status != "en_atencion" || c.Assigned != u.ID {
			return stale
		}
		if e = unseal(k, c.ContactHash+":phone", c.PhonePayload, &phone); e != nil {
			return e
		}
		p, e := seal(k, c.ContactHash+":message", f.Text)
		if e != nil {
			return e
		}
		pending, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM citizen_messages WHERE conversation_id=? AND direction='out' AND state='pending' AND occurred>?`, id, time.Now().Unix()-60)
		if e != nil {
			return e
		}
		if pending > 0 {
			return stale
		}
		res, e := db.Exec(ctx, `INSERT INTO citizen_messages(conversation_id,direction,kind,payload,state,actor_id,occurred) VALUES (?,'out','text',?,'pending',?,?)`, id, p, u.ID, time.Now().Unix())
		if e != nil {
			return e
		}
		msgID, e = res.LastInsertId()
		if e != nil {
			return e
		}
		return audit(ctx, u.ID, id, "respuesta")
	})
	if e != nil {
		return fail(e)
	}
	res := sendText(r, phone, f.Text)
	if e = markSent(r, msgID, res); e != nil {
		return response(map[string]string{"state": "uncertain"})
	}
	return response(map[string]string{"state": res.State})
}
