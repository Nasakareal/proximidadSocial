package armamentos

import (
	"app/mobilehttp"
	"app/models"
	"app/services"
	"context"
	"encoding/json"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

var invalid = errors.New("invalid")
var conflict = errors.New("conflict")
var openResguardo = errors.New("resguardo vigente")
var denied = errors.New("denied")

func failure(e error) *web.Response {
	code, msg := 503, "No se pudo completar la operación."
	switch {
	case errors.Is(e, invalid):
		code, msg = 422, "Revisa los campos y límites del archivo."
	case errors.Is(e, openResguardo):
		code, msg = 409, "Registra la devolución del resguardo vigente antes de cambiar el estatus."
	case errors.Is(e, conflict):
		code, msg = 409, "Registro duplicado, modificado o límite alcanzado. Actualiza la ficha."
	case errors.Is(e, denied):
		code, msg = 403, "No tienes autorización."
	case db.IsNotFound(e):
		code, msg = 404, "Registro no disponible."
	case strings.Contains(e.Error(), "Duplicate entry"):
		code, msg = 409, "Ya existe esa matrícula."
	}
	return web.JSON(map[string]string{"message": msg}).WithStatus(code).WithHeader("Cache-Control", "private, no-store")
}
func reply(v any) *web.Response { return web.JSON(v).WithHeader("Cache-Control", "private, no-store") }
func allowed(ctx context.Context, id int64, permissions ...string) (bool, error) {
	beta, e := services.IsBetaTester(ctx, id)
	if e != nil || beta {
		return false, e
	}
	p := []string{"configuracion.ver", "armamentos.ver"}
	for _, s := range permissions {
		p = append(p, "armamentos."+s)
	}
	return services.HasAllPermissions(ctx, id, p...)
}
func authorize(r *web.Request, p ...string) (*models.User, *web.Response) {
	u := models.CurrentUser(r)
	if u == nil {
		return nil, web.Abort(401)
	}
	ok, e := allowed(r, u.ID, p...)
	if e != nil {
		return nil, failure(e)
	}
	if !ok {
		return nil, failure(denied)
	}
	return u, nil
}
func recheck(ctx context.Context, u *models.User, p ...string) error {
	ok, e := allowed(ctx, u.ID, p...)
	if e != nil {
		return e
	}
	if !ok {
		return denied
	}
	return nil
}
func audit(ctx context.Context, u *models.User, id int64, action string) error {
	_, e := db.Exec(ctx, `INSERT INTO audit_logs(user_id,actor_name,event,module,entity_type,entity_id,description,created_at) VALUES(?, ?, ?, 'armamentos','Armamento',?,'Operación de inventario administrativo',NOW())`, u.ID, u.Name, "armamentos."+action, strconv.FormatInt(id, 10))
	return e
}
func body[T any](r *web.Request, limit int64) (T, error) {
	var v T
	b, e := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if e != nil || int64(len(b)) > limit {
		return v, invalid
	}
	if json.Unmarshal(b, &v) != nil {
		return v, invalid
	}
	return v, nil
}
func idOf(r *web.Request) (int64, bool) { id, e := r.PathInt("id"); return id, e == nil && id > 0 }

type Form struct {
	Tipo               string `json:"tipo"`
	Clase              string `json:"clase"`
	Marca              string `json:"marca"`
	Modelo             string `json:"modelo"`
	Matricula          string `json:"matricula"`
	Calibre            string `json:"calibre"`
	CargadoresCantidad int    `json:"cargadores_cantidad"`
	CartuchosCantidad  int    `json:"cartuchos_cantidad"`
	Observaciones      string `json:"observaciones"`
	Revision           int64  `json:"revision"`
}
type Row struct {
	ID                 int64  `json:"id"`
	Tipo               string `json:"tipo"`
	Clase              string `json:"clase"`
	Marca              string `json:"marca"`
	Modelo             string `json:"modelo"`
	Matricula          string `json:"matricula"`
	Calibre            string `json:"calibre"`
	CargadoresCantidad int    `json:"cargadores_cantidad"`
	CartuchosCantidad  int    `json:"cartuchos_cantidad"`
	Observaciones      string `json:"observaciones"`
	Revision           int64  `json:"revision"`
	Estatus            string `json:"estatus"`
}

func (f *Form) validate() error {
	for _, p := range []struct {
		v *string
		n int
	}{{&f.Tipo, 50}, {&f.Clase, 80}, {&f.Marca, 80}, {&f.Modelo, 80}, {&f.Matricula, 80}, {&f.Calibre, 50}, {&f.Observaciones, 4000}} {
		*p.v = strings.TrimSpace(*p.v)
		if !utf8.ValidString(*p.v) || utf8.RuneCountInString(*p.v) > p.n || strings.ContainsRune(*p.v, 0) {
			return invalid
		}
	}
	f.Tipo = strings.ToUpper(f.Tipo)
	f.Clase = strings.ToUpper(f.Clase)
	f.Marca = strings.ToUpper(f.Marca)
	f.Matricula = strings.ToUpper(f.Matricula)
	if (f.Tipo != "ARMA CORTA" && f.Tipo != "ARMA LARGA" && f.Tipo != "OTRO") || f.Matricula == "" || f.CargadoresCantidad < 0 || f.CartuchosCantidad < 0 || f.CargadoresCantidad > 2147483647 || f.CartuchosCantidad > 2147483647 {
		return invalid
	}
	return nil
}
func (f Form) args() []any {
	return []any{f.Tipo, f.Clase, f.Marca, f.Modelo, f.Matricula, f.Calibre, f.CargadoresCantidad, f.CartuchosCantidad, f.Observaciones}
}

const cols = `id,tipo,clase,marca,modelo,matricula,calibre,cargadores_cantidad,cartuchos_cantidad,observaciones,revision,estatus`

func Index(r *web.Request) *web.Response {
	u, d := authorize(r)
	if d != nil {
		return d
	}
	g := map[string]bool{}
	for _, p := range []string{"crear", "editar", "estatus"} {
		ok, e := allowed(r, u.ID, p)
		if e != nil {
			return failure(e)
		}
		g[p] = ok
	}
	ok, err := services.ResguardoAccess(r, u.ID, "armamentos", false)
	if err != nil {
		return failure(err)
	}
	g["resguardos"] = ok
	return mobilehttp.View(r, "Settings/Armamentos/Index", inertia.Props{"user": u, "canViewSettings": true, "grants": g}).WithHeader("Cache-Control", "private, no-store")
}
func validStatus(s string) bool { return s == "ACTIVO" || s == "INACTIVO" || s == "BAJA" }
func List(r *web.Request) *web.Response {
	_, d := authorize(r)
	if d != nil {
		return d
	}
	q := r.URL.Query()
	p := 1
	var e error
	if q.Get("page") != "" {
		p, e = strconv.Atoi(q.Get("page"))
	}
	if e != nil || p < 1 || p > 1000000 {
		return failure(invalid)
	}
	w := "deleted_at IS NULL"
	args := []any{}
	if a := q.Get("estatus"); a != "" {
		if !validStatus(a) {
			return failure(invalid)
		}
		w += " AND estatus=?"
		args = append(args, a)
	}
	if s := strings.TrimSpace(q.Get("search")); s != "" {
		if utf8.RuneCountInString(s) > 100 {
			return failure(invalid)
		}
		w += " AND (matricula LIKE ? OR marca LIKE ? OR modelo LIKE ?)"
		for i := 0; i < 3; i++ {
			args = append(args, "%"+s+"%")
		}
	}
	count, e := db.SelectOne[int](r, `SELECT COUNT(*) FROM armamentos WHERE `+w, args...)
	if e != nil {
		return failure(e)
	}
	args = append(args, (p-1)*25)
	rows, e := db.Select[Row](r, `SELECT `+cols+` FROM armamentos WHERE `+w+` ORDER BY matricula,id LIMIT 25 OFFSET ?`, args...)
	if e != nil {
		return failure(e)
	}
	return reply(map[string]any{"rows": rows, "count": count})
}
func Detail(r *web.Request) *web.Response {
	_, d := authorize(r)
	if d != nil {
		return d
	}
	id, ok := idOf(r)
	if !ok {
		return web.Abort(404)
	}
	row, e := db.SelectOne[Row](r, `SELECT `+cols+` FROM armamentos WHERE id=? AND deleted_at IS NULL`, id)
	if e != nil {
		return failure(e)
	}
	return reply(row)
}
func Store(r *web.Request) *web.Response  { return save(r, true) }
func Update(r *web.Request) *web.Response { return save(r, false) }
func save(r *web.Request, create bool) *web.Response {
	permission := "editar"
	if create {
		permission = "crear"
	}
	u, d := authorize(r, permission)
	if d != nil {
		return d
	}
	id := int64(0)
	if !create {
		var ok bool
		id, ok = idOf(r)
		if !ok {
			return web.Abort(404)
		}
	}
	f, e := body[Form](r, 64<<10)
	if e != nil {
		return failure(e)
	}
	if e = f.validate(); e != nil {
		return failure(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, permission); e != nil {
			return e
		}
		if create {
			res, e := db.Exec(ctx, `INSERT INTO armamentos(tipo,clase,marca,modelo,matricula,calibre,cargadores_cantidad,cartuchos_cantidad,observaciones) VALUES(?,?,?,?,?,?,?,?,?)`, f.args()...)
			if e != nil {
				return e
			}
			id, e = res.LastInsertId()
			if e != nil {
				return e
			}
		} else {
			v, e := db.SelectOne[int64](ctx, `SELECT revision FROM armamentos WHERE id=? AND deleted_at IS NULL FOR UPDATE`, id)
			if e != nil {
				return e
			}
			if v != f.Revision {
				return conflict
			}
			if _, e = db.Exec(ctx, `UPDATE armamentos SET tipo=?,clase=?,marca=?,modelo=?,matricula=?,calibre=?,cargadores_cantidad=?,cartuchos_cantidad=?,observaciones=?,revision=revision+1 WHERE id=?`, append(f.args(), id)...); e != nil {
				return e
			}
		}
		return audit(ctx, u, id, permission)
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]int64{"id": id})
}
func Status(r *web.Request) *web.Response {
	u, d := authorize(r, "estatus")
	if d != nil {
		return d
	}
	id, ok := idOf(r)
	if !ok {
		return web.Abort(404)
	}
	f, e := body[struct {
		Estatus  string `json:"estatus"`
		Revision int64  `json:"revision"`
	}](r, 1024)
	if e != nil {
		return failure(e)
	}
	if !validStatus(f.Estatus) {
		return failure(invalid)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, "estatus"); e != nil {
			return e
		}
		v, e := db.SelectOne[int64](ctx, `SELECT revision FROM armamentos WHERE id=? AND deleted_at IS NULL FOR UPDATE`, id)
		if e != nil {
			return e
		}
		if v != f.Revision {
			return conflict
		}
		if f.Estatus != "ACTIVO" {
			rows, err := db.Select[struct{ ID int64 }](ctx, `SELECT id FROM armamento_asignaciones WHERE activo_id=? LIMIT 1 FOR UPDATE`, id)
			if err != nil {
				return err
			}
			if len(rows) > 0 {
				return openResguardo
			}
		}
		if _, e = db.Exec(ctx, `UPDATE armamentos SET estatus=?,revision=revision+1 WHERE id=?`, f.Estatus, id); e != nil {
			return e
		}
		return audit(ctx, u, id, "estatus")
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]int64{"id": id})
}
