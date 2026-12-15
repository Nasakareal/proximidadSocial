package patrullas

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
	"time"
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
		code, msg = 409, "Ya existe ese número económico, placa o serie."
	}
	return web.JSON(map[string]string{"message": msg}).WithStatus(code).WithHeader("Cache-Control", "private, no-store")
}
func reply(v any) *web.Response { return web.JSON(v).WithHeader("Cache-Control", "private, no-store") }
func allowed(ctx context.Context, id int64, permissions ...string) (bool, error) {
	beta, e := services.IsBetaTester(ctx, id)
	if e != nil || beta {
		return false, e
	}
	p := []string{"configuracion.ver", "patrullas.ver"}
	for _, s := range permissions {
		p = append(p, "patrullas."+s)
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
	_, e := db.Exec(ctx, `INSERT INTO audit_logs(user_id,actor_name,event,module,entity_type,entity_id,description,created_at) VALUES(?, ?, ?, 'patrullas','Patrulla',?,'Operación de inventario vehicular',NOW())`, u.ID, u.Name, "patrullas."+action, strconv.FormatInt(id, 10))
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
	NumeroEconomico string `json:"numero_economico"`
	Tipo            string `json:"tipo"`
	Marca           string `json:"marca"`
	Linea           string `json:"linea"`
	Modelo          int    `json:"modelo"`
	Placas          string `json:"placas"`
	Serie           string `json:"serie"`
	Color           string `json:"color"`
	NoMotor         string `json:"no_motor"`
	Observaciones   string `json:"observaciones"`
	ResguardoNombre string `json:"resguardo_nombre"`
	Turno           string `json:"turno"`
	Revision        int64  `json:"revision"`
}
type Row struct {
	ID              int64  `json:"id"`
	NumeroEconomico string `json:"numero_economico"`
	Tipo            string `json:"tipo"`
	Marca           string `json:"marca"`
	Linea           string `json:"linea"`
	Modelo          int    `json:"modelo"`
	Placas          string `json:"placas"`
	Serie           string `json:"serie"`
	Color           string `json:"color"`
	NoMotor         string `json:"no_motor"`
	Observaciones   string `json:"observaciones"`
	ResguardoNombre string `json:"resguardo_nombre"`
	Turno           string `json:"turno"`
	Revision        int64  `json:"revision"`
	Activa          bool   `json:"activa"`
	HasFoto         bool   `json:"has_foto"`
	HasResguardo    bool   `json:"has_resguardo"`
}

func (f *Form) validate() error {
	for _, p := range []struct {
		v     *string
		n     int
		upper bool
	}{{&f.NumeroEconomico, 32, true}, {&f.Tipo, 50, true}, {&f.Marca, 80, true}, {&f.Linea, 80, true}, {&f.Placas, 24, true}, {&f.Serie, 40, true}, {&f.Color, 60, true}, {&f.NoMotor, 80, true}, {&f.Observaciones, 4000, false}, {&f.ResguardoNombre, 200, false}, {&f.Turno, 80, false}} {
		*p.v = strings.TrimSpace(*p.v)
		if p.upper {
			*p.v = strings.ToUpper(*p.v)
		}
		if !utf8.ValidString(*p.v) || utf8.RuneCountInString(*p.v) > p.n || strings.ContainsRune(*p.v, 0) {
			return invalid
		}
	}
	switch f.Tipo {
	case "SEDÁN":
		f.Tipo = "SEDAN"
	case "PICKUP", "PICK UP":
		f.Tipo = "PICK-UP"
	}
	switch f.Tipo {
	case "SEDAN", "PICK-UP", "SUV", "MOTOCICLETA":
	default:
		return invalid
	}
	if f.NumeroEconomico == "" || (f.Modelo != 0 && (f.Modelo < 1900 || f.Modelo > time.Now().Year()+2)) {
		return invalid
	}
	return nil
}
func (f Form) args() []any {
	return []any{f.NumeroEconomico, f.Tipo, f.Marca, f.Linea, f.Modelo, f.Placas, f.Serie, f.Color, f.NoMotor, f.Observaciones, f.ResguardoNombre, f.Turno}
}

const cols = `id,numero_economico,tipo,marca,linea,COALESCE(modelo,0) AS modelo,COALESCE(placas,'') AS placas,COALESCE(serie,'') AS serie,color,no_motor,observaciones,resguardo_nombre,turno,revision,activa,(foto IS NOT NULL) AS has_foto,(resguardo_pdf IS NOT NULL) AS has_resguardo`

func Index(r *web.Request) *web.Response {
	u, d := authorize(r)
	if d != nil {
		return d
	}
	g := map[string]bool{}
	for _, p := range []string{"crear", "editar", "estatus", "archivos", "gestionar_archivos", "eliminar_archivos"} {
		ok, e := allowed(r, u.ID, p)
		if e != nil {
			return failure(e)
		}
		g[p] = ok
	}
	ok, err := services.ResguardoAccess(r, u.ID, "patrullas", false)
	if err != nil {
		return failure(err)
	}
	g["resguardos"] = ok
	return mobilehttp.View(r, "Settings/Patrullas/Index", inertia.Props{"user": u, "canViewSettings": true, "grants": g}).WithHeader("Cache-Control", "private, no-store")
}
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
	w := "1=1"
	args := []any{}
	if a := q.Get("active"); a == "1" || a == "0" {
		w += " AND activa=?"
		args = append(args, a)
	} else if a != "" {
		return failure(invalid)
	}
	s := strings.TrimSpace(q.Get("search"))
	if utf8.RuneCountInString(s) > 100 {
		return failure(invalid)
	}
	if s != "" {
		w += " AND (numero_economico LIKE ? OR marca LIKE ? OR linea LIKE ? OR placas LIKE ?)"
		for i := 0; i < 4; i++ {
			args = append(args, "%"+s+"%")
		}
	}
	count, e := db.SelectOne[int](r, `SELECT COUNT(*) FROM patrullas WHERE `+w, args...)
	if e != nil {
		return failure(e)
	}
	args = append(args, (p-1)*25)
	rows, e := db.Select[Row](r, `SELECT `+cols+` FROM patrullas WHERE `+w+` ORDER BY numero_economico,id LIMIT 25 OFFSET ?`, args...)
	if e != nil {
		return failure(e)
	}
	return reply(map[string]any{"rows": rows, "count": count})
}
func Detail(r *web.Request) *web.Response {
	u, d := authorize(r)
	if d != nil {
		return d
	}
	id, ok := idOf(r)
	if !ok {
		return web.Abort(404)
	}
	row, e := db.SelectOne[Row](r, `SELECT `+cols+` FROM patrullas WHERE id=?`, id)
	if e != nil {
		return failure(e)
	}
	photos := []int64{}
	can, e := allowed(r, u.ID, "archivos")
	if e != nil {
		return failure(e)
	}
	if can {
		photos, e = db.Select[int64](r, `SELECT id FROM patrulla_fotos WHERE patrulla_id=? ORDER BY id`, id)
		if e != nil {
			return failure(e)
		}
	}
	return reply(map[string]any{"row": row, "photos": photos})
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
			res, e := db.Exec(ctx, `INSERT INTO patrullas(numero_economico,tipo,marca,linea,modelo,placas,serie,color,no_motor,observaciones,resguardo_nombre,turno) VALUES(?,?,?,?,NULLIF(?,0),NULLIF(?,''),NULLIF(?,''),?,?,?,?,?)`, f.args()...)
			if e != nil {
				return e
			}
			id, e = res.LastInsertId()
			if e != nil {
				return e
			}
		} else {
			v, e := db.SelectOne[int64](ctx, `SELECT revision FROM patrullas WHERE id=? FOR UPDATE`, id)
			if e != nil {
				return e
			}
			if v != f.Revision {
				return conflict
			}
			a := append(f.args(), id)
			if _, e = db.Exec(ctx, `UPDATE patrullas SET numero_economico=?,tipo=?,marca=?,linea=?,modelo=NULLIF(?,0),placas=NULLIF(?,''),serie=NULLIF(?,''),color=?,no_motor=?,observaciones=?,resguardo_nombre=?,turno=?,revision=revision+1 WHERE id=?`, a...); e != nil {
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
		Activa   bool  `json:"activa"`
		Revision int64 `json:"revision"`
	}](r, 1024)
	if e != nil {
		return failure(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, "estatus"); e != nil {
			return e
		}
		v, e := db.SelectOne[int64](ctx, `SELECT revision FROM patrullas WHERE id=? FOR UPDATE`, id)
		if e != nil {
			return e
		}
		if v != f.Revision {
			return conflict
		}
		if !f.Activa {
			rows, err := db.Select[struct{ ID int64 }](ctx, `SELECT id FROM patrulla_asignaciones WHERE activo_id=? LIMIT 1 FOR UPDATE`, id)
			if err != nil {
				return err
			}
			if len(rows) > 0 {
				return openResguardo
			}
		}
		if _, e = db.Exec(ctx, `UPDATE patrullas SET activa=?,revision=revision+1 WHERE id=?`, f.Activa, id); e != nil {
			return e
		}
		return audit(ctx, u, id, "estatus")
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]int64{"id": id})
}
