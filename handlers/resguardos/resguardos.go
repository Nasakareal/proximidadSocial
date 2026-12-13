package resguardos

import (
	"app/models"
	"app/services"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/web"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var invalid = errors.New("invalid")
var conflict = errors.New("conflict")
var denied = errors.New("denied")

type spec struct{ table, col, module, label string }

func specOf(kind int64) (spec, bool) {
	switch kind {
	case 1:
		return spec{"patrulla_asignaciones", "patrulla_id", "patrullas", "numero_economico"}, true
	case 2:
		return spec{"armamento_asignaciones", "armamento_id", "armamentos", "matricula"}, true
	}
	return spec{}, false
}

type target struct {
	s         spec
	scope, id int64
}

func parse(r *web.Request) (target, bool) {
	k, e := r.PathInt("kind")
	if e != nil {
		return target{}, false
	}
	s, ok := specOf(k)
	if !ok {
		return target{}, false
	}
	scope, e := r.PathInt("scope")
	if e != nil || (scope != 1 && scope != 2) {
		return target{}, false
	}
	id, e := r.PathInt("id")
	return target{s, scope, id}, e == nil && id > 0
}
func (t target) where() string {
	if t.scope == 1 {
		return "a." + t.s.col
	}
	return "a.personal_id"
}
func failure(e error) *web.Response {
	code, msg := 503, "No se pudo completar el registro de resguardo."
	switch {
	case errors.Is(e, invalid):
		code, msg = 422, "Revisa los datos, fechas y documento."
	case errors.Is(e, denied):
		code, msg = 403, "No tienes autorización."
	case errors.Is(e, conflict) || strings.Contains(e.Error(), "Duplicate entry"):
		code, msg = 409, "El bien ya tiene un resguardo vigente o el registro cambió. Actualiza la ficha."
	case db.IsNotFound(e):
		code, msg = 404, "Registro no disponible o inactivo."
	}
	return web.JSON(map[string]string{"message": msg}).WithStatus(code).WithHeader("Cache-Control", "private, no-store")
}
func reply(v any) *web.Response { return web.JSON(v).WithHeader("Cache-Control", "private, no-store") }
func auth(r *web.Request, manage bool) (target, *models.User, *web.Response) {
	t, ok := parse(r)
	if !ok {
		return t, nil, web.Abort(404)
	}
	u := models.CurrentUser(r)
	if u == nil {
		return t, nil, web.Abort(401)
	}
	yes, e := services.ResguardoAccess(r, u.ID, t.s.module, manage)
	if e != nil {
		return t, nil, failure(e)
	}
	if !yes {
		return t, nil, failure(denied)
	}
	return t, u, nil
}
func recheck(ctx context.Context, u *models.User, t target) error {
	yes, e := services.ResguardoAccess(ctx, u.ID, t.s.module, true)
	if e != nil {
		return e
	}
	if !yes {
		return denied
	}
	return nil
}
func audit(ctx context.Context, u *models.User, t target, id int64, action string) error {
	_, e := db.Exec(ctx, `INSERT INTO audit_logs(user_id,actor_name,event,module,entity_type,entity_id,description,created_at) VALUES(?,?,?,'resguardos',?,?,'Registro documental de resguardo institucional',NOW())`, u.ID, u.Name, "resguardos."+action, t.s.table, strconv.FormatInt(id, 10))
	return e
}
func body[T any](r *web.Request, limit int64) (T, error) {
	var f T
	b, e := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if e != nil || int64(len(b)) > limit || json.Unmarshal(b, &f) != nil {
		return f, invalid
	}
	return f, nil
}
func clean(s string, n int) bool {
	return utf8.ValidString(s) && utf8.RuneCountInString(s) <= n && !strings.ContainsRune(s, 0)
}
func dateOK(s string) bool {
	d, e := time.Parse("2006-01-02", s)
	return e == nil && d.Year() >= 1900 && d.Year() <= 9999
}
func (s spec) active() string {
	if s.module == "patrullas" {
		return "activa=1"
	}
	return "estatus='ACTIVO' AND deleted_at IS NULL"
}
func (t target) exists(ctx context.Context) error {
	table := t.s.module
	if t.scope == 2 {
		table = "personals"
	}
	_, e := db.SelectOne[int64](ctx, "SELECT id FROM "+table+" WHERE id=?", t.id)
	return e
}

type Row struct {
	ID            int64  `json:"id"`
	PersonalID    int64  `json:"personal_id"`
	BienID        int64  `json:"bien_id"`
	Nombre        string `json:"nombre"`
	Bien          string `json:"bien"`
	Fecha         string `json:"fecha"`
	Devolucion    string `json:"devolucion"`
	Folio         string `json:"folio"`
	Observaciones string `json:"observaciones"`
	Cierre        string `json:"cierre"`
	HasPDF        bool   `json:"has_pdf"`
}
type Option struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

func List(r *web.Request) *web.Response {
	t, u, d := auth(r, false)
	if d != nil {
		return d
	}
	if e := t.exists(r); e != nil {
		return failure(e)
	}
	p := 1
	var e error
	if v := r.URL.Query().Get("page"); v != "" {
		p, e = strconv.Atoi(v)
	}
	if e != nil || p < 1 || p > 1000000 {
		return failure(invalid)
	}
	n, e := db.SelectOne[int](r, "SELECT COUNT(*) FROM "+t.s.table+" a WHERE "+t.where()+"=?", t.id)
	if e != nil {
		return failure(e)
	}
	q := `SELECT a.id,a.personal_id,a.` + t.s.col + ` AS bien_id,a.nombre_resguardante AS nombre,b.` + t.s.label + ` AS bien,DATE_FORMAT(a.fecha_asignacion,'%Y-%m-%d') AS fecha,COALESCE(DATE_FORMAT(a.fecha_devolucion,'%Y-%m-%d'),'') AS devolucion,a.folio,a.observaciones,COALESCE(a.observaciones_devolucion,'') AS cierre,(a.documento_pdf IS NOT NULL) AS has_pdf FROM ` + t.s.table + ` a JOIN ` + t.s.module + ` b ON b.id=a.` + t.s.col + ` WHERE ` + t.where() + `=? ORDER BY (a.fecha_devolucion IS NULL) DESC,a.id DESC LIMIT 25 OFFSET ?`
	rows, e := db.Select[Row](r, q, t.id, (p-1)*25)
	if e != nil {
		return failure(e)
	}
	manage, e := services.ResguardoAccess(r, u.ID, t.s.module, true)
	if e != nil {
		return failure(e)
	}
	files, e := services.HasPermission(r, u.ID, "resguardos.archivos")
	if e != nil {
		return failure(e)
	}
	return reply(map[string]any{"rows": rows, "count": n, "manage": manage, "files": files})
}
func Options(r *web.Request) *web.Response {
	t, _, d := auth(r, true)
	if d != nil {
		return d
	}
	if e := t.exists(r); e != nil {
		return failure(e)
	}
	s := strings.TrimSpace(r.URL.Query().Get("search"))
	if !clean(s, 100) {
		return failure(invalid)
	}
	s = "%" + s + "%"
	var rows []Option
	var e error
	if t.scope == 1 {
		rows, e = db.Select[Option](r, `SELECT id,CONCAT_WS(' ',nombre,ap_paterno,ap_materno) AS label FROM personals WHERE deleted_at IS NULL AND estatus='ACTIVO' AND CONCAT_WS(' ',nombre,ap_paterno,ap_materno) LIKE ? ORDER BY ap_paterno,ap_materno,nombre,id LIMIT 50`, s)
	} else {
		rows, e = db.Select[Option](r, "SELECT b.id,b."+t.s.label+" AS label FROM "+t.s.module+" b WHERE "+t.s.active()+" AND b."+t.s.label+" LIKE ? AND NOT EXISTS(SELECT 1 FROM "+t.s.table+" a WHERE a.activo_id=b.id) ORDER BY b."+t.s.label+",b.id LIMIT 50", s)
	}
	if e != nil {
		return failure(e)
	}
	return reply(rows)
}

type Form struct {
	TargetID      int64  `json:"target_id"`
	Fecha         string `json:"fecha"`
	Folio         string `json:"folio"`
	Observaciones string `json:"observaciones"`
	Name          string `json:"name"`
	PDF           string `json:"pdf"`
}

func (f Form) validate() error {
	if f.TargetID <= 0 || !dateOK(f.Fecha) || !clean(f.Folio, 120) || !clean(f.Observaciones, 4000) {
		return invalid
	}
	if f.PDF == "" {
		if f.Name != "" {
			return invalid
		}
		return nil
	}
	if f.Name == "" || !clean(f.Name, 240) || strings.ContainsAny(f.Name, "/\\\r\n") || len(f.PDF) > base64.StdEncoding.EncodedLen(2<<20) {
		return invalid
	}
	b, e := base64.StdEncoding.DecodeString(f.PDF)
	if e != nil || len(b) > 2<<20 || http.DetectContentType(b) != "application/pdf" || !strings.HasPrefix(string(b), "%PDF-") {
		return invalid
	}
	return nil
}
func Store(r *web.Request) *web.Response {
	t, u, d := auth(r, true)
	if d != nil {
		return d
	}
	f, e := body[Form](r, 3<<20)
	if e != nil {
		return failure(e)
	}
	if e = f.validate(); e != nil {
		return failure(e)
	}
	if f.PDF != "" {
		ok, e := services.HasPermission(r, u.ID, "resguardos.archivos")
		if e != nil {
			return failure(e)
		}
		if !ok {
			return failure(denied)
		}
	}
	pid, bid := f.TargetID, t.id
	if t.scope == 2 {
		pid, bid = t.id, f.TargetID
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, t); e != nil {
			return e
		}
		if f.PDF != "" {
			ok, e := services.HasPermission(ctx, u.ID, "resguardos.archivos")
			if e != nil {
				return e
			}
			if !ok {
				return denied
			}
		}
		nombre, e := db.SelectOne[string](ctx, `SELECT CONCAT_WS(' ',nombre,ap_paterno,ap_materno) FROM personals WHERE id=? AND estatus='ACTIVO' AND deleted_at IS NULL FOR UPDATE`, pid)
		if e != nil {
			return e
		}
		if _, e = db.SelectOne[int64](ctx, "SELECT id FROM "+t.s.module+" WHERE id=? AND "+t.s.active()+" FOR UPDATE", bid); e != nil {
			return e
		}
		rows, e := db.Select[struct{ ID int64 }](ctx, "SELECT id FROM "+t.s.table+" WHERE activo_id=? LIMIT 1 FOR UPDATE", bid)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			return conflict
		}
		rows, e = db.Select[struct{ ID int64 }](ctx, "SELECT id FROM "+t.s.table+" WHERE "+t.s.col+"=? AND fecha_devolucion>? LIMIT 1 FOR UPDATE", bid, f.Fecha)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			return conflict
		}
		now, e := db.SelectOne[string](ctx, "SELECT DATE_FORMAT(CURRENT_DATE(),'%Y-%m-%d')")
		if e != nil {
			return e
		}
		if f.Fecha > now {
			return invalid
		}
		res, e := db.Exec(ctx, "INSERT INTO "+t.s.table+"("+t.s.col+",personal_id,fecha_asignacion,folio,observaciones,nombre_resguardante,documento_nombre,documento_pdf) VALUES(?,?,?,?,?,?,NULLIF(?,''),NULLIF(?,''))", bid, pid, f.Fecha, strings.TrimSpace(f.Folio), strings.TrimSpace(f.Observaciones), nombre, f.Name, f.PDF)
		if e != nil {
			return e
		}
		id, e := res.LastInsertId()
		if e != nil {
			return e
		}
		return audit(ctx, u, t, id, "registrar")
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]bool{"ok": true})
}
func Close(r *web.Request) *web.Response {
	t, u, d := auth(r, true)
	if d != nil {
		return d
	}
	id, e := r.PathInt("record")
	if e != nil || id <= 0 {
		return web.Abort(404)
	}
	f, e := body[struct {
		Fecha         string `json:"fecha"`
		Observaciones string `json:"observaciones"`
	}](r, 32<<10)
	if e != nil {
		return failure(e)
	}
	if !dateOK(f.Fecha) || !clean(f.Observaciones, 4000) {
		return failure(invalid)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, t); e != nil {
			return e
		}
		v, e := db.SelectOne[string](ctx, "SELECT DATE_FORMAT(a.fecha_asignacion,'%Y-%m-%d') FROM "+t.s.table+" a WHERE a.id=? AND "+t.where()+"=? AND a.fecha_devolucion IS NULL FOR UPDATE", id, t.id)
		if e != nil {
			return e
		}
		now, e := db.SelectOne[string](ctx, "SELECT DATE_FORMAT(CURRENT_DATE(),'%Y-%m-%d')")
		if e != nil {
			return e
		}
		if f.Fecha > now {
			return invalid
		}
		if f.Fecha < v {
			return invalid
		}
		if _, e = db.Exec(ctx, "UPDATE "+t.s.table+" SET fecha_devolucion=?,observaciones_devolucion=? WHERE id=?", f.Fecha, strings.TrimSpace(f.Observaciones), id); e != nil {
			return e
		}
		return audit(ctx, u, t, id, "cerrar")
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]bool{"ok": true})
}
func File(r *web.Request) *web.Response {
	t, u, d := auth(r, false)
	if d != nil {
		return d
	}
	ok, e := services.HasPermission(r, u.ID, "resguardos.archivos")
	if e != nil {
		return failure(e)
	}
	if !ok {
		return failure(denied)
	}
	id, e := r.PathInt("record")
	if e != nil || id <= 0 {
		return web.Abort(404)
	}
	f, e := db.SelectOne[struct {
		Name string `json:"name"`
		Data string `json:"data"`
	}](r, "SELECT a.documento_nombre AS name,a.documento_pdf AS data FROM "+t.s.table+" a WHERE a.id=? AND "+t.where()+"=? AND a.documento_pdf IS NOT NULL", id, t.id)
	if e != nil {
		return failure(e)
	}
	if e = audit(r, u, t, id, "consultar_documento"); e != nil {
		return failure(e)
	}
	return reply(f)
}
