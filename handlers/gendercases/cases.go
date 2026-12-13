package gendercases

import (
	"app/mobilehttp"
	"app/models"
	"app/services"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const prefix = "violencia_genero."

var actions = []string{"ver", "ver_todos", "datos_sensibles", "crear", "editar", "seguimiento", "canalizar", "valorar", "cerrar", "asignar", "estadisticas", "auditoria"}
var hidden = errors.New("hidden")
var conflict = errors.New("conflict")
var bad = errors.New("invalid")
var forbidden = errors.New("forbidden")

type grants map[string]bool

func access(ctx context.Context, id int64) (grants, error) {
	g := grants{}
	beta, e := services.IsBetaTester(ctx, id)
	if e != nil || beta {
		return g, e
	}
	for _, a := range actions {
		v, e := services.HasPermission(ctx, id, prefix+a)
		if e != nil {
			return nil, e
		}
		g[a] = v
	}
	return g, nil
}
func authorize(r *web.Request, required ...string) (*models.User, grants, *web.Response) {
	u := models.CurrentUser(r)
	if u == nil {
		return nil, nil, web.Abort(401)
	}
	g, e := access(r, u.ID)
	if e != nil {
		return nil, nil, failed(e)
	}
	if !g["ver"] {
		return nil, nil, web.Abort(403)
	}
	for _, a := range required {
		if !g[a] {
			return nil, nil, web.Abort(403)
		}
	}
	return u, g, nil
}
func failed(e error) *web.Response {
	status := http.StatusServiceUnavailable
	msg := "No fue posible completar la operación confidencial."
	switch {
	case errors.Is(e, hidden) || db.IsNotFound(e):
		status = 404
		msg = "Expediente no disponible."
	case errors.Is(e, forbidden):
		status = 403
		msg = "Acceso no autorizado."
	case errors.Is(e, conflict):
		status = 409
		msg = "El expediente cambió. Vuelve a abrirlo."
	case errors.Is(e, bad):
		status = 422
		msg = "Revisa los datos ingresados."
	}
	return web.JSON(map[string]string{"message": msg}).WithStatus(status).WithHeader("Cache-Control", "private, no-store")
}
func jsonResponse(v any) *web.Response {
	return web.JSON(v).WithHeader("Cache-Control", "private, no-store")
}
func scope(g grants, u int64) (string, []any) {
	if g["ver_todos"] {
		return "1=1", nil
	}
	return "assigned_user_id=?", []any{u}
}
func audit(ctx context.Context, u *models.User, id int64, action string) error {
	_, e := db.Exec(ctx, `INSERT INTO audit_logs (user_id,event,module,entity_type,entity_id,description,created_at) VALUES (?,?,'violencia_genero','GenderCase',?,'Operación sobre expediente confidencial',NOW())`, u.ID, prefix+action, strconv.FormatInt(id, 10))
	return e
}

type Row struct {
	ID       int64  `json:"id"`
	Folio    string `json:"folio"`
	Status   string `json:"status"`
	Urgency  string `json:"urgency"`
	Source   string `json:"source"`
	Assigned int64  `json:"assigned"`
	Revision int64  `json:"revision"`
	Created  string `json:"created"`
	Updated  string `json:"updated"`
}
type stored struct {
	ID       int64
	Folio    string
	Status   string
	Urgency  string
	Source   string
	Assigned int64
	Revision int64
	Created  string
	Updated  string
	Payload  string
}

func (s stored) row() Row {
	return Row{s.ID, s.Folio, s.Status, s.Urgency, s.Source, s.Assigned, s.Revision, s.Created, s.Updated}
}

const columns = `id,folio,status,urgency,source,COALESCE(assigned_user_id,0) AS assigned,revision,DATE_FORMAT(created_at,'%Y-%m-%d %H:%i') AS created,DATE_FORMAT(updated_at,'%Y-%m-%d %H:%i') AS updated`

func find(ctx context.Context, g grants, u, id int64, lock bool) (stored, error) {
	var s stored
	w, args := scope(g, u)
	args = append([]any{id}, args...)
	q := `SELECT ` + columns + `,payload FROM gender_cases WHERE id=? AND (` + w + `)`
	if lock {
		q += " FOR UPDATE"
	}
	s, e := db.SelectOne[stored](ctx, q, args...)
	return s, e
}

type CaseData struct {
	Name         string `json:"name"`
	Contact      string `json:"contact"`
	SafeContact  string `json:"safe_contact"`
	Municipality string `json:"municipality"`
	Description  string `json:"description"`
	Needs        string `json:"needs"`
}
type CaseForm struct {
	Name         string `json:"name"`
	Contact      string `json:"contact"`
	SafeContact  string `json:"safe_contact"`
	Municipality string `json:"municipality"`
	Description  string `json:"description"`
	Needs        string `json:"needs"`
	Source       string `json:"source"`
	Revision     int64  `json:"revision"`
}

func (f CaseForm) data() CaseData {
	return CaseData{strings.TrimSpace(f.Name), strings.TrimSpace(f.Contact), f.SafeContact, strings.TrimSpace(f.Municipality), strings.TrimSpace(f.Description), strings.TrimSpace(f.Needs)}
}
func validText(s string, n int) bool { return utf8.ValidString(s) && utf8.RuneCountInString(s) <= n }
func one(s string, opts ...string) bool {
	for _, o := range opts {
		if s == o {
			return true
		}
	}
	return false
}
func (f CaseForm) valid() bool {
	return validText(f.Name, 200) && validText(f.Contact, 200) && validText(f.Municipality, 150) && validText(f.Description, 8000) && strings.TrimSpace(f.Description) != "" && validText(f.Needs, 4000) && one(f.Source, "presencial", "telefono", "whatsapp", "institucion", "otro") && one(f.SafeContact, "no_confirmado", "no", "si")
}
func Index(r *web.Request) *web.Response {
	u, g, d := authorize(r)
	if d != nil {
		return d
	}
	settings, e := services.HasPermission(r, u.ID, "configuracion.ver")
	if e != nil {
		return failed(e)
	}
	_, ke := key()
	return mobilehttp.View(r, "GenderCases/Index", inertia.Props{"user": u, "grants": g, "configured": ke == nil, "canViewSettings": settings}).WithHeader("Cache-Control", "private, no-store")
}
func List(r *web.Request) *web.Response {
	u, g, d := authorize(r)
	if d != nil {
		return d
	}
	w, args := scope(g, u.ID)
	query := r.URL.Query()
	if s := query.Get("status"); s != "" {
		if !one(s, "nuevo", "en_seguimiento", "canalizado", "concluido") {
			return failed(bad)
		}
		w += " AND status=?"
		args = append(args, s)
	}
	if s := query.Get("urgency"); s != "" {
		if !one(s, "sin_valorar", "ordinaria", "prioritaria", "inmediata") {
			return failed(bad)
		}
		w += " AND urgency=?"
		args = append(args, s)
	}
	if s := strings.TrimSpace(query.Get("folio")); s != "" {
		if !validText(s, 48) {
			return failed(bad)
		}
		w += " AND folio=?"
		args = append(args, s)
	}
	page := 1
	if s := query.Get("page"); s != "" {
		n, e := strconv.Atoi(s)
		if e != nil || n < 1 || n > 1000000 {
			return failed(bad)
		}
		page = n
	}
	count, e := db.SelectOne[int](r, `SELECT COUNT(*) FROM gender_cases WHERE `+w, args...)
	if e != nil {
		return failed(e)
	}
	rows, e := db.Select[Row](r, `SELECT `+columns+` FROM gender_cases WHERE `+w+` ORDER BY id DESC LIMIT 50 OFFSET ?`, append(args, (page-1)*50)...)
	if e != nil {
		return failed(e)
	}
	if e = audit(r, u, 0, "listado"); e != nil {
		return failed(e)
	}
	return jsonResponse(map[string]any{"rows": rows, "count": count})
}
func Store(r *web.Request) *web.Response {
	u, _, d := authorize(r, "crear", "datos_sensibles")
	if d != nil {
		return d
	}
	f, e := r.JSON[CaseForm]()
	if e != nil || !f.valid() {
		return failed(bad)
	}
	k, e := key()
	if e != nil {
		return failed(e)
	}
	var id int64
	var nonce [12]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return failed(e)
	}
	folio := fmt.Sprintf("VG-%d-%s", time.Now().UTC().Year(), strings.ToUpper(hex.EncodeToString(nonce[:])))
	p, e := seal(k, folio, f.data())
	if e != nil {
		return failed(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		g, e := access(ctx, u.ID)
		if e != nil {
			return e
		}
		if !g["ver"] || !g["crear"] || !g["datos_sensibles"] {
			return forbidden
		}
		res, e := db.Exec(ctx, `INSERT INTO gender_cases (folio,source,assigned_user_id,created_by,payload) VALUES (?,?,?,?,?)`, folio, f.Source, u.ID, u.ID, p)
		if e != nil {
			return e
		}
		id, e = res.LastInsertId()
		if e != nil {
			return e
		}
		return audit(ctx, u, id, "crear")
	})
	if e != nil {
		return failed(e)
	}
	return jsonResponse(map[string]any{"id": id, "folio": folio})
}

type EventData struct {
	Note        string `json:"note"`
	Institution string `json:"institution"`
	Date        string `json:"date"`
	Urgency     string `json:"urgency"`
	Assigned    int64  `json:"assigned"`
}
type EventRow struct {
	ID      int64     `json:"id"`
	Kind    string    `json:"kind"`
	Created string    `json:"created"`
	Actor   int64     `json:"actor"`
	Payload string    `json:"-"`
	Data    EventData `json:"data"`
}

func Detail(r *web.Request) *web.Response {
	u, g, d := authorize(r, "datos_sensibles")
	if d != nil {
		return d
	}
	id, e := r.PathInt("id")
	if e != nil || id <= 0 {
		return failed(hidden)
	}
	k, e := key()
	if e != nil {
		return failed(e)
	}
	s, e := find(r, g, u.ID, id, false)
	if e != nil {
		return failed(e)
	}
	var data CaseData
	if e = unseal(k, s.Folio, s.Payload, &data); e != nil {
		return failed(e)
	}
	events, e := db.Select[EventRow](r, `SELECT id,kind,payload,COALESCE(created_by,0) AS actor,DATE_FORMAT(created_at,'%Y-%m-%d %H:%i') AS created FROM gender_case_events WHERE case_id=? ORDER BY id DESC LIMIT 200`, id)
	if e != nil {
		return failed(e)
	}
	for i := range events {
		if e = unseal(k, s.Folio+":"+events[i].Kind, events[i].Payload, &events[i].Data); e != nil {
			return failed(e)
		}
	}
	if e = audit(r, u, id, "consultar"); e != nil {
		return failed(e)
	}
	return jsonResponse(map[string]any{"case": s.row(), "data": data, "events": events})
}
func Update(r *web.Request) *web.Response {
	u, _, d := authorize(r, "editar", "datos_sensibles")
	if d != nil {
		return d
	}
	id, e := r.PathInt("id")
	if e != nil || id <= 0 {
		return failed(hidden)
	}
	f, e := r.JSON[CaseForm]()
	if e != nil || !f.valid() {
		return failed(bad)
	}
	k, e := key()
	if e != nil {
		return failed(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		g, e := access(ctx, u.ID)
		if e != nil {
			return e
		}
		if !g["ver"] || !g["editar"] || !g["datos_sensibles"] {
			return forbidden
		}
		s, e := find(ctx, g, u.ID, id, true)
		if e != nil {
			return e
		}
		if s.Revision != f.Revision || s.Status == "concluido" {
			return conflict
		}
		p, e := seal(k, s.Folio, f.data())
		if e != nil {
			return e
		}
		_, e = db.Exec(ctx, `UPDATE gender_cases SET source=?,payload=?,revision=revision+1 WHERE id=?`, f.Source, p, id)
		if e != nil {
			return e
		}
		return audit(ctx, u, id, "editar")
	})
	if e != nil {
		return failed(e)
	}
	return jsonResponse(map[string]bool{"ok": true})
}

type EventForm struct {
	Kind        string `json:"kind"`
	Note        string `json:"note"`
	Institution string `json:"institution"`
	Date        string `json:"date"`
	Urgency     string `json:"urgency"`
	Assigned    int64  `json:"assigned"`
	Revision    int64  `json:"revision"`
}

var eventPerm = map[string]string{"seguimiento": "seguimiento", "cita": "seguimiento", "canalizacion": "canalizar", "valoracion": "valorar", "medida": "valorar", "cierre": "cerrar", "reapertura": "cerrar", "asignacion": "asignar"}

func AddEvent(r *web.Request) *web.Response {
	u, _, d := authorize(r, "datos_sensibles")
	if d != nil {
		return d
	}
	id, e := r.PathInt("id")
	if e != nil || id <= 0 {
		return failed(hidden)
	}
	f, e := r.JSON[EventForm]()
	if e != nil {
		return failed(bad)
	}
	perm := eventPerm[f.Kind]
	if perm == "" || strings.TrimSpace(f.Note) == "" || !validText(f.Note, 8000) || !validText(f.Institution, 200) || !validText(f.Date, 10) || !validText(f.Urgency, 20) {
		return failed(bad)
	}
	if f.Kind == "canalizacion" && strings.TrimSpace(f.Institution) == "" {
		return failed(bad)
	}
	if f.Kind == "valoracion" && !one(f.Urgency, "sin_valorar", "ordinaria", "prioritaria", "inmediata") {
		return failed(bad)
	}
	if f.Kind == "cita" && f.Date == "" {
		return failed(bad)
	}
	if f.Date != "" {
		if _, e = time.Parse("2006-01-02", f.Date); e != nil {
			return failed(bad)
		}
	}
	k, e := key()
	if e != nil {
		return failed(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		g, e := access(ctx, u.ID)
		if e != nil {
			return e
		}
		if !g["ver"] || !g["datos_sensibles"] || !g[perm] || f.Kind == "asignacion" && !g["ver_todos"] {
			return forbidden
		}
		s, e := find(ctx, g, u.ID, id, true)
		if e != nil {
			return e
		}
		if s.Revision != f.Revision || (s.Status == "concluido" && f.Kind != "reapertura" && f.Kind != "asignacion") || (s.Status != "concluido" && f.Kind == "reapertura") {
			return conflict
		}
		status, urgency, assigned := s.Status, s.Urgency, s.Assigned
		switch f.Kind {
		case "seguimiento":
			if status == "nuevo" {
				status = "en_seguimiento"
			}
		case "canalizacion":
			status = "canalizado"
		case "valoracion":
			urgency = f.Urgency
		case "cierre":
			status = "concluido"
		case "reapertura":
			status = "en_seguimiento"
		case "asignacion":
			if f.Assigned <= 0 {
				return bad
			}
			target, e := access(ctx, f.Assigned)
			if e != nil {
				return e
			}
			if !target["ver"] || !target["datos_sensibles"] {
				return bad
			}
			assigned = f.Assigned
		}
		data := EventData{Note: strings.TrimSpace(f.Note), Institution: f.Institution, Date: f.Date, Urgency: f.Urgency, Assigned: f.Assigned}
		p, e := seal(k, s.Folio+":"+f.Kind, data)
		if e != nil {
			return e
		}
		_, e = db.Exec(ctx, `INSERT INTO gender_case_events (case_id,kind,payload,created_by) VALUES (?,?,?,?)`, id, f.Kind, p, u.ID)
		if e != nil {
			return e
		}
		_, e = db.Exec(ctx, `UPDATE gender_cases SET status=?,urgency=?,assigned_user_id=NULLIF(?,0),revision=revision+1 WHERE id=?`, status, urgency, assigned, id)
		if e != nil {
			return e
		}
		return audit(ctx, u, id, f.Kind)
	})
	if e != nil {
		return failed(e)
	}
	return jsonResponse(map[string]bool{"ok": true})
}

type Count struct {
	Label string `json:"label"`
	Total int64  `json:"total"`
}

func Stats(r *web.Request) *web.Response {
	u, g, d := authorize(r, "estadisticas")
	if d != nil {
		return d
	}
	w, args := scope(g, u.ID)
	rows, e := db.Select[Count](r, `SELECT status AS label,COUNT(*) AS total FROM gender_cases WHERE `+w+` GROUP BY status`, args...)
	if e != nil {
		return failed(e)
	}
	if e = audit(r, u, 0, "estadisticas"); e != nil {
		return failed(e)
	}
	return jsonResponse(rows)
}

type AuditRow struct {
	Actor   int64  `json:"actor"`
	Event   string `json:"event"`
	Entity  string `json:"entity"`
	Created string `json:"created"`
}

func Audit(r *web.Request) *web.Response {
	u, g, d := authorize(r, "auditoria", "ver_todos")
	if d != nil {
		return d
	}
	_ = g
	rows, e := db.Select[AuditRow](r, `SELECT COALESCE(user_id,0) AS actor,event,COALESCE(entity_id,'') AS entity,DATE_FORMAT(created_at,'%Y-%m-%d %H:%i') AS created FROM audit_logs WHERE module='violencia_genero' ORDER BY id DESC LIMIT 200`)
	if e != nil {
		return failed(e)
	}
	if e = audit(r, u, 0, "auditoria"); e != nil {
		return failed(e)
	}
	return jsonResponse(rows)
}

type Staff struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func StaffList(r *web.Request) *web.Response {
	u, _, d := authorize(r, "asignar", "ver_todos", "datos_sensibles")
	if d != nil {
		return d
	}
	rows, e := db.Select[Staff](r, `SELECT DISTINCT u.id,u.name FROM users u JOIN role_user ru ON ru.user_id=u.id JOIN roles ro ON ro.id=ru.role_id WHERE ro.is_active=1 AND (ro.name<>'super_admin' OR u.id=?) ORDER BY u.name`, u.ID)
	if e != nil {
		return failed(e)
	}
	out := []Staff{}
	for _, s := range rows {
		g, e := access(r, s.ID)
		if e != nil {
			return failed(e)
		}
		if g["ver"] && g["datos_sensibles"] {
			out = append(out, s)
		}
	}
	return jsonResponse(out)
}
