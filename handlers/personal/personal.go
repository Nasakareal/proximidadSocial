package personal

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
)

var denied = errors.New("denied")
var missing = errors.New("missing")
var conflict = errors.New("conflict")
var openResguardo = errors.New("resguardo vigente")

func failure(e error) *web.Response {
	code := 503
	msg := "No se pudo completar la operación. Revisa la configuración del expediente."
	switch {
	case errors.Is(e, invalid):
		code = 422
		msg = "Revisa los campos obligatorios, formatos y fechas."
	case errors.Is(e, denied):
		code = 403
		msg = "No tienes autorización."
	case errors.Is(e, missing) || db.IsNotFound(e):
		code = 404
		msg = "Registro no disponible."
	case errors.Is(e, openResguardo):
		code = 409
		msg = "Registra la devolución de los resguardos vigentes antes de cambiar el estatus."
	case errors.Is(e, conflict):
		code = 409
		msg = "El registro cambió o ya existe un identificador igual. Actualiza el expediente."
	}
	return web.JSON(map[string]string{"message": msg}).WithStatus(code).WithHeader("Cache-Control", "private, no-store")
}
func reply(v any) *web.Response { return web.JSON(v).WithHeader("Cache-Control", "private, no-store") }
func access(ctx context.Context, id int64, perms ...string) (bool, error) {
	beta, e := services.IsBetaTester(ctx, id)
	if e != nil || beta {
		return false, e
	}
	all := []string{"configuracion.ver", "personal.ver"}
	for _, p := range perms {
		all = append(all, "personal."+p)
	}
	return services.HasAllPermissions(ctx, id, all...)
}
func authorize(r *web.Request, perms ...string) (*models.User, *web.Response) {
	u := models.CurrentUser(r)
	if u == nil {
		return nil, web.Abort(401)
	}
	ok, e := access(r, u.ID, perms...)
	if e != nil {
		return nil, failure(e)
	}
	if !ok {
		return nil, failure(denied)
	}
	return u, nil
}
func recheck(ctx context.Context, u *models.User, perms ...string) error {
	ok, e := access(ctx, u.ID, perms...)
	if e != nil {
		return e
	}
	if !ok {
		return denied
	}
	return nil
}
func audit(ctx context.Context, u *models.User, id int64, action string) error {
	_, e := db.Exec(ctx, `INSERT INTO audit_logs(user_id,event,module,entity_type,entity_id,description,created_at) VALUES(?,?,'personal','Personal',?,'Operación de expediente de personal',NOW())`, u.ID, "personal."+action, strconv.FormatInt(id, 10))
	return e
}
func body[T any](r *web.Request, limit int64) (T, error) {
	var v T
	b, e := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if e != nil || int64(len(b)) > limit {
		return v, invalid
	}
	if e = json.Unmarshal(b, &v); e != nil {
		return v, invalid
	}
	return v, nil
}
func pageOf(r *web.Request) (int, error) {
	s := r.URL.Query().Get("page")
	if s == "" {
		return 1, nil
	}
	p, e := strconv.Atoi(s)
	if e != nil || p < 1 || p > 1000000 {
		return 0, invalid
	}
	return p, nil
}
func idOf(r *web.Request) (int64, error) {
	id, e := r.PathInt("id")
	if e != nil || id < 1 {
		return 0, missing
	}
	return id, nil
}

type Row struct {
	ID        int64  `json:"id"`
	Nombre    string `json:"nombre"`
	ApPaterno string `json:"ap_paterno"`
	ApMaterno string `json:"ap_materno"`
	Grado     string `json:"grado"`
	Puesto    string `json:"puesto"`
	Area      string `json:"area"`
	Turno     string `json:"turno"`
	Categoria string `json:"categoria"`
	Estatus   string `json:"estatus"`
	Archived  bool   `json:"archived"`
	Revision  int64  `json:"revision"`
}
type Stored struct {
	ID        int64
	RecordKey string
	Payload   string
	Revision  int64
	Archived  bool
	UserID    int64
}
type Form struct {
	Public   map[string]string `json:"public"`
	Private  map[string]string `json:"private"`
	Revision int64             `json:"revision"`
}

const columns = `id,nombre,ap_paterno,ap_materno,grado,puesto,area,turno,categoria,estatus,(deleted_at IS NOT NULL) AS archived,revision`

func find(ctx context.Context, id int64, lock bool) (Stored, error) {
	q := `SELECT id,record_key,payload,revision,(deleted_at IS NOT NULL) AS archived,COALESCE(user_id,0) AS user_id FROM personals WHERE id=?`
	if lock {
		q += " FOR UPDATE"
	}
	return db.SelectOne[Stored](ctx, q, id)
}
func Index(r *web.Request) *web.Response {
	u, d := authorize(r)
	if d != nil {
		return d
	}
	g := map[string]bool{}
	for _, p := range []string{"datos_sensibles", "crear", "editar", "archivar", "vincular", "asignaciones", "contactos", "domicilios", "emergencias", "documentos", "fotos", "incidencias", "licencias", "archivos"} {
		ok, e := access(r, u.ID, p)
		if e != nil {
			return failure(e)
		}
		g[p] = ok
	}
	settings, e := services.HasPermission(r, u.ID, "configuracion.ver")
	if e != nil {
		return failure(e)
	}
	_, ke := key()
	for _, module := range []string{"patrullas", "armamentos"} {
		ok, err := services.ResguardoAccess(r, u.ID, module, false)
		if err != nil {
			return failure(err)
		}
		g["resguardos_"+module] = ok
	}
	return mobilehttp.View(r, "Settings/Personal/Index", inertia.Props{"user": u, "grants": g, "configured": ke == nil, "canViewSettings": settings, "publicFields": publicFields, "profileFields": profileFields, "sections": sections}).WithHeader("Cache-Control", "private, no-store")
}
func List(r *web.Request) *web.Response {
	u, d := authorize(r)
	if d != nil {
		return d
	}
	p, e := pageOf(r)
	if e != nil {
		return failure(e)
	}
	q := r.URL.Query()
	w := "deleted_at IS NULL"
	if q.Get("archived") == "1" {
		w = "deleted_at IS NOT NULL"
	}
	args := []any{}
	for _, col := range []string{"estatus", "categoria", "grado", "area", "turno"} {
		if v := strings.TrimSpace(q.Get(col)); v != "" {
			if len(v) > 600 {
				return failure(invalid)
			}
			w += " AND " + col + "=?"
			args = append(args, v)
		}
	}
	baseWhere := w
	baseArgs := append([]any(nil), args...)
	term := strings.TrimSpace(q.Get("search"))
	if term != "" {
		if len(term) > 400 {
			return failure(invalid)
		}
		tokens := strings.Fields(term)
		if len(tokens) > 8 {
			return failure(invalid)
		}
		for _, v := range tokens {
			w += ` AND LOCATE(?,CONCAT_WS(' ',nombre,ap_paterno,ap_materno))>0`
			args = append(args, v)
		}
	}
	count, e := db.SelectOne[int](r, `SELECT COUNT(*) FROM personals WHERE `+w, args...)
	if e != nil {
		return failure(e)
	}
	approximate := false
	if count == 0 && len([]rune(term)) >= 4 {
		candidates, e := db.Select[Row](r, `SELECT id,nombre,ap_paterno,ap_materno FROM personals WHERE `+baseWhere+` ORDER BY id LIMIT 2001`, baseArgs...)
		if e != nil {
			return failure(e)
		}
		if len(candidates) <= 2000 {
			marks := []string{}
			for _, candidate := range candidates {
				if approximateName(term, strings.Join([]string{candidate.Nombre, candidate.ApPaterno, candidate.ApMaterno}, " ")) {
					marks = append(marks, "?")
					baseArgs = append(baseArgs, candidate.ID)
				}
			}
			if len(marks) > 0 {
				w = baseWhere + ` AND id IN (` + strings.Join(marks, ",") + `)`
				args = baseArgs
				count = len(marks)
				approximate = true
			}
		}
	}
	rows, e := db.Select[Row](r, `SELECT `+columns+` FROM personals WHERE `+w+` ORDER BY ap_paterno,ap_materno,nombre,id LIMIT 25 OFFSET ?`, append(args, (p-1)*25)...)
	if e != nil {
		return failure(e)
	}
	if e = audit(r, u, 0, "listado"); e != nil {
		return failure(e)
	}
	return reply(map[string]any{"rows": rows, "count": count, "approximate": approximate})
}
func Detail(r *web.Request) *web.Response {
	u, d := authorize(r, "datos_sensibles")
	if d != nil {
		return d
	}
	id, e := idOf(r)
	if e != nil {
		return failure(e)
	}
	k, e := key()
	if e != nil {
		return failure(e)
	}
	s, e := find(r, id, false)
	if e != nil {
		return failure(e)
	}
	var m map[string]string
	if e = unseal(k, "profile:"+s.RecordKey, s.Payload, &m); e != nil {
		return failure(e)
	}
	row, e := db.SelectOne[Row](r, `SELECT `+columns+` FROM personals WHERE id=?`, id)
	if e != nil {
		return failure(e)
	}
	if row.Revision != s.Revision {
		return failure(conflict)
	}
	if e = audit(r, u, id, "consultar"); e != nil {
		return failure(e)
	}
	canLink, e := access(r, u.ID, "vincular")
	if e != nil {
		return failure(e)
	}
	var linked int64
	if canLink {
		linked = s.UserID
	}
	return reply(map[string]any{"row": row, "private": m, "user_id": linked})
}
func Store(r *web.Request) *web.Response  { return save(r, true) }
func Update(r *web.Request) *web.Response { return save(r, false) }
func save(r *web.Request, creating bool) *web.Response {
	action := "editar"
	if creating {
		action = "crear"
	}
	u, d := authorize(r, "datos_sensibles", action)
	if d != nil {
		return d
	}
	var id int64
	var e error
	if !creating {
		id, e = idOf(r)
		if e != nil {
			return failure(e)
		}
	}
	f, e := body[Form](r, 64<<10)
	if e != nil {
		return failure(e)
	}
	pub, ok := cleanFields(publicFields, f.Public)
	if !ok {
		return failure(invalid)
	}
	priv, ok := cleanFields(profileFields, f.Private)
	if !ok || !validateProfile(priv) {
		return failure(invalid)
	}
	k, e := key()
	if e != nil {
		return failure(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, "datos_sensibles", action); e != nil {
			return e
		}
		rk, e := recordKey()
		if e != nil {
			return e
		}
		var linkedUserID int64
		if !creating {
			s, e := find(ctx, id, true)
			if e != nil {
				return e
			}
			if s.Archived || s.Revision != f.Revision {
				return conflict
			}
			if pub["estatus"] != "ACTIVO" {
				if err := checkResguardos(ctx, id); err != nil {
					return err
				}
			}
			rk = s.RecordKey
			linkedUserID = s.UserID
			var old map[string]string
			if e = unseal(k, "profile:"+rk, s.Payload, &old); e != nil {
				return e
			}
		}
		eh, ch := digest(k, "employee", priv["numero_empleado"]), digest(k, "curp", priv["curp"])
		for _, item := range []struct {
			col   string
			value any
		}{{"employee_hash", eh}, {"curp_hash", ch}} {
			if item.value != nil {
				n, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM personals WHERE `+item.col+`=? AND id<>?`, item.value, id)
				if e != nil {
					return e
				}
				if n > 0 {
					return conflict
				}
			}
		}
		p, e := seal(k, "profile:"+rk, priv)
		if e != nil {
			return e
		}
		args := []any{pub["nombre"], pub["ap_paterno"], pub["ap_materno"], pub["grado"], pub["puesto"], pub["area"], pub["turno"], pub["categoria"], pub["estatus"], eh, ch, p}
		if creating {
			res, e := db.Exec(ctx, `INSERT INTO personals(nombre,ap_paterno,ap_materno,grado,puesto,area,turno,categoria,estatus,employee_hash,curp_hash,payload,record_key) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, append(args, rk)...)
			if e != nil {
				return e
			}
			id, e = res.LastInsertId()
			if e != nil {
				return e
			}
		} else {
			_, e = db.Exec(ctx, `UPDATE personals SET nombre=?,ap_paterno=?,ap_materno=?,grado=?,puesto=?,area=?,turno=?,categoria=?,estatus=?,employee_hash=?,curp_hash=?,payload=?,revision=revision+1 WHERE id=?`, append(args, id)...)
			if e != nil {
				return e
			}
		}
		if linkedUserID > 0 {
			if _, e = db.Exec(ctx, `UPDATE users SET turno=?,updated_at=NOW() WHERE id=?`, pub["turno"], linkedUserID); e != nil {
				return e
			}
		}
		return audit(ctx, u, id, action)
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]int64{"id": id})
}

type ArchiveForm struct {
	Revision int64 `json:"revision"`
	Archived bool  `json:"archived"`
}

func Archive(r *web.Request) *web.Response {
	u, d := authorize(r, "archivar", "datos_sensibles")
	if d != nil {
		return d
	}
	id, e := idOf(r)
	if e != nil {
		return failure(e)
	}
	f, e := body[ArchiveForm](r, 4096)
	if e != nil {
		return failure(e)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, "archivar", "datos_sensibles"); e != nil {
			return e
		}
		s, e := find(ctx, id, true)
		if e != nil {
			return e
		}
		if s.Revision != f.Revision {
			return conflict
		}
		if f.Archived {
			if err := checkResguardos(ctx, id); err != nil {
				return err
			}
		}
		_, e = db.Exec(ctx, `UPDATE personals SET deleted_at=IF(?,NOW(),NULL),revision=revision+1 WHERE id=?`, f.Archived, id)
		if e != nil {
			return e
		}
		a := "restaurar"
		if f.Archived {
			a = "archivar"
		}
		return audit(ctx, u, id, a)
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]bool{"ok": true})
}

type Account struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

const accountsWhere = `EXISTS (SELECT 1 FROM role_user ru JOIN roles ro ON ro.id=ru.role_id WHERE ru.user_id=u.id AND ro.is_active=1 AND ro.name NOT IN ('super_admin','beta_tester')) AND NOT EXISTS (SELECT 1 FROM role_user ru JOIN roles ro ON ro.id=ru.role_id WHERE ru.user_id=u.id AND ro.name IN ('super_admin','beta_tester'))`

func Accounts(r *web.Request) *web.Response {
	u, d := authorize(r, "vincular", "datos_sensibles")
	if d != nil {
		return d
	}
	rows, e := db.Select[Account](r, `SELECT u.id,u.name FROM users u WHERE `+accountsWhere+` ORDER BY u.name,u.id`)
	if e != nil {
		return failure(e)
	}
	if e = audit(r, u, 0, "cuentas"); e != nil {
		return failure(e)
	}
	return reply(rows)
}

type LinkForm struct {
	UserID   int64 `json:"user_id"`
	Revision int64 `json:"revision"`
}

func Link(r *web.Request) *web.Response {
	u, d := authorize(r, "vincular", "editar", "datos_sensibles")
	if d != nil {
		return d
	}
	id, e := idOf(r)
	if e != nil {
		return failure(e)
	}
	f, e := body[LinkForm](r, 4096)
	if e != nil || f.UserID < 0 {
		return failure(invalid)
	}
	e = db.Transaction(r, func(ctx context.Context) error {
		if e := recheck(ctx, u, "vincular", "editar", "datos_sensibles"); e != nil {
			return e
		}
		s, e := find(ctx, id, true)
		if e != nil {
			return e
		}
		if s.Archived || s.Revision != f.Revision {
			return conflict
		}
		var uid any
		if f.UserID > 0 {
			n, e := db.SelectOne[int](ctx, `SELECT COUNT(*) FROM users u WHERE u.id=? AND `+accountsWhere, f.UserID)
			if e != nil {
				return e
			}
			if n != 1 {
				return invalid
			}
			n, e = db.SelectOne[int](ctx, `SELECT COUNT(*) FROM personals WHERE user_id=? AND id<>?`, f.UserID, id)
			if e != nil {
				return e
			}
			if n > 0 {
				return conflict
			}
			uid = f.UserID
		}
		_, e = db.Exec(ctx, `UPDATE personals SET user_id=?,revision=revision+1 WHERE id=?`, uid, id)
		if e != nil {
			return e
		}
		if f.UserID > 0 {
			turno, e := db.SelectOne[string](ctx, `SELECT turno FROM personals WHERE id=?`, id)
			if e != nil {
				return e
			}
			if _, e = db.Exec(ctx, `UPDATE users SET turno=?,updated_at=NOW() WHERE id=?`, turno, f.UserID); e != nil {
				return e
			}
		}
		return audit(ctx, u, id, "vincular")
	})
	if e != nil {
		return failure(e)
	}
	return reply(map[string]bool{"ok": true})
}

func checkResguardos(ctx context.Context, id int64) error {
	for _, table := range []string{"patrulla_asignaciones", "armamento_asignaciones"} {
		rows, e := db.Select[struct{ ID int64 }](ctx, "SELECT id FROM "+table+" WHERE personal_id=? AND fecha_devolucion IS NULL LIMIT 1 FOR UPDATE", id)
		if e != nil {
			return e
		}
		if len(rows) > 0 {
			return openResguardo
		}
	}
	return nil
}
