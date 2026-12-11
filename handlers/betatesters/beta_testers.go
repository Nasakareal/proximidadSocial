package betatesters

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"app/models"
	"app/services"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

var errInvalidAction = errors.New("accion invalida")
var errInvalidExpiry = errors.New("expiracion invalida")

type Row struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Email             string `json:"email"`
	IsActive          bool   `json:"is_active"`
	ExpiresAt         string `json:"expires_at"`
	ActivityLimit     int64  `json:"activity_limit"`
	StorageLimitBytes int64  `json:"storage_limit_bytes"`
	ActivityCount     int64  `json:"activity_count"`
	PhotoBytes        int64  `json:"photo_bytes"`
	CreatedAt         string `json:"created_at"`
}

type Form struct {
	Name              string `json:"name"`
	Email             string `json:"email"`
	Password          string `json:"password"`
	ExpiresAt         string `json:"expires_at"`
	ActivityLimit     int64  `json:"activity_limit"`
	StorageLimitBytes int64  `json:"storage_limit_bytes"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required),
		rule.Field(&f.ExpiresAt, rule.Required),
	)
}

func authorize(r *web.Request) (*models.User, *web.Response) {
	actor := models.CurrentUser(r)
	if actor == nil {
		return nil, web.Abort(http.StatusUnauthorized)
	}
	allowed, err := services.IsSuperAdmin(r, actor.ID)
	if err != nil {
		return nil, web.Fail(err)
	}
	if !allowed {
		return nil, web.Abort(http.StatusForbidden)
	}
	return actor, nil
}

func Index(r *web.Request) *web.Response {
	actor, denied := authorize(r)
	if denied != nil {
		return denied
	}
	rows, err := db.Select[Row](r, `
		SELECT u.id,u.name,u.email,bt.is_active,
		DATE_FORMAT(bt.expires_at,'%Y-%m-%dT%H:%i') AS expires_at,
		bt.activity_limit,bt.storage_limit_bytes,
		(SELECT COUNT(*) FROM activities a WHERE a.user_id=u.id AND a.is_test=1 AND a.deleted_at IS NULL) AS activity_count,
		(SELECT COALESCE(SUM(p.size_bytes),0) FROM activity_photos p JOIN activities a ON a.id=p.activity_id WHERE a.user_id=u.id AND a.is_test=1) AS photo_bytes,
		DATE_FORMAT(u.created_at,'%Y-%m-%dT%H:%i:%sZ') AS created_at
		FROM beta_testers bt JOIN users u ON u.id=bt.user_id ORDER BY u.id DESC`)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []Row{}
	}
	return inertia.Render("Settings/BetaTesters/Index", inertia.Props{
		"user": actor, "testers": rows, "canViewSettings": true, "canManageSettings": true, "canViewActivities": true,
	})
}

func Store(r *web.Request) *web.Response {
	actor, denied := authorize(r)
	if denied != nil {
		return denied
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	form.Name = strings.TrimSpace(form.Name)
	form.Email = strings.ToLower(strings.TrimSpace(form.Email))
	expires, err := time.ParseInLocation("2006-01-02T15:04", form.ExpiresAt, time.Local)
	if err != nil || !expires.After(time.Now()) {
		return web.Invalid("expires_at", "La expiración debe ser una fecha futura.")
	}
	if len(form.Password) < 12 || len(form.Password) > 72 {
		return web.Invalid("password", "La contraseña debe tener entre 12 y 72 caracteres.")
	}
	if form.ActivityLimit < 1 || form.ActivityLimit > 500 {
		return web.Invalid("activity_limit", "El límite permitido es de 1 a 500 actividades.")
	}
	if form.StorageLimitBytes < 1048576 || form.StorageLimitBytes > 524288000 {
		return web.Invalid("storage_limit_bytes", "El almacenamiento permitido es de 1 a 500 MB.")
	}
	password, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		result, err := db.Exec(ctx, `INSERT INTO users(name,email,password,created_at,updated_at) VALUES(?,?,?,NOW(),NOW())`, form.Name, form.Email, password)
		if err != nil {
			return err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `INSERT INTO role_user(user_id,role_id,created_at,updated_at) SELECT ?,id,NOW(),NOW() FROM roles WHERE name=?`, id, services.BetaTesterRole)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `INSERT INTO beta_testers(user_id,is_active,expires_at,activity_limit,storage_limit_bytes,created_at,updated_at) VALUES(?,1,?,?,?,?,NOW())`, id, expires.UTC(), form.ActivityLimit, form.StorageLimitBytes, time.Now().UTC())
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `INSERT INTO audit_logs(user_id,actor_name,event,module,entity_type,entity_id,description,ip_address,created_at) VALUES(?,?,'beta_testers.crear','beta_testers','User',?,'Cuenta de evaluación creada',?,NOW())`, actor.ID, actor.Name, strconv.FormatInt(id, 10), r.IP())
		return err
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("email", "El correo ya está registrado.")
		}
		return web.Fail(err)
	}
	r.Session().Flash("status", "Cuenta de evaluación creada.")
	return web.Redirect("/settings/beta-testers")
}

type ActionForm struct {
	Action    string `json:"action"`
	ExpiresAt string `json:"expires_at"`
}

func (f *ActionForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Action, rule.Required))
}

func Update(r *web.Request) *web.Response {
	actor, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[ActionForm]()
	if err != nil {
		return web.Fail(err)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, `SELECT user_id FROM beta_testers WHERE user_id=? FOR UPDATE`, id); err != nil {
			return err
		}
		switch form.Action {
		case "activate":
			_, err = db.Exec(ctx, `UPDATE beta_testers SET is_active=1,updated_at=NOW() WHERE user_id=?`, id)
		case "deactivate":
			_, err = db.Exec(ctx, `UPDATE beta_testers SET is_active=0,updated_at=NOW() WHERE user_id=?`, id)
		case "revoke_sessions":
			err = services.RevokeAllMobileTokens(ctx, id)
		case "expire":
			var expires time.Time
			expires, err = time.ParseInLocation("2006-01-02T15:04", form.ExpiresAt, time.Local)
			if err != nil {
				return errInvalidExpiry
			}
			_, err = db.Exec(ctx, `UPDATE beta_testers SET expires_at=?,updated_at=NOW() WHERE user_id=?`, expires.UTC(), id)
		default:
			return errInvalidAction
		}
		if err != nil {
			return err
		}
		if form.Action == "deactivate" || form.Action == "expire" {
			if err = services.RevokeAllMobileTokens(ctx, id); err != nil {
				return err
			}
		}
		_, err = db.Exec(ctx, `DELETE FROM sessions WHERE user_id=?`, strconv.FormatInt(id, 10))
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, `INSERT INTO audit_logs(user_id,actor_name,event,module,entity_type,entity_id,description,ip_address,created_at) VALUES(?,?,'beta_testers.actualizar','beta_testers','User',?,?,?,NOW())`, actor.ID, actor.Name, strconv.FormatInt(id, 10), form.Action, r.IP())
		return err
	})
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if errors.Is(err, errInvalidAction) {
		return web.Invalid("action", "Acción inválida.")
	}
	if errors.Is(err, errInvalidExpiry) {
		return web.Invalid("expires_at", "La fecha de expiración no es válida.")
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings/beta-testers")
}

func cleanup(ctx context.Context, id int64) error {
	paths, err := db.Select[string](ctx, `SELECT p.storage_path FROM activity_photos p JOIN activities a ON a.id=p.activity_id WHERE a.user_id=? AND a.is_test=1`, id)
	if err != nil {
		return err
	}
	root, err := betaPhotoRoot()
	if err != nil {
		return err
	}
	for _, name := range paths {
		if len(name) < 69 || name != strings.TrimSpace(name) || strings.ContainsAny(name, `/\\:`) {
			continue
		}
		_ = os.Remove(root + string(os.PathSeparator) + name)
		_ = os.Remove(root + string(os.PathSeparator) + name + ".thumb.jpg")
	}
	_, err = db.Exec(ctx, `DELETE p FROM activity_photos p JOIN activities a ON a.id=p.activity_id WHERE a.user_id=? AND a.is_test=1`, id)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `DELETE FROM activities WHERE user_id=? AND is_test=1`, id)
	return err
}

func betaPhotoRoot() (string, error) {
	dir := strings.TrimSpace(os.Getenv("BETA_ACTIVITY_EVIDENCE_DIR"))
	if dir != "" {
		if !filepath.IsAbs(dir) {
			return "", os.ErrInvalid
		}
		return filepath.Clean(dir), nil
	}
	return filepath.Abs(filepath.Join("storage", "beta-activity-evidence"))
}

func Destroy(r *web.Request) *web.Response {
	_, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, `SELECT user_id FROM beta_testers WHERE user_id=? FOR UPDATE`, id); err != nil {
			return err
		}
		if err := cleanup(ctx, id); err != nil {
			return err
		}
		_, err := db.Exec(ctx, `DELETE FROM users WHERE id=?`, id)
		return err
	})
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings/beta-testers")
}

func Clean(r *web.Request) *web.Response {
	_, denied := authorize(r)
	if denied != nil {
		return denied
	}
	id, err := r.PathInt("id")
	if err != nil || id <= 0 {
		return web.Abort(http.StatusNotFound)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := db.SelectOne[int64](ctx, `SELECT user_id FROM beta_testers WHERE user_id=? FOR UPDATE`, id); err != nil {
			return err
		}
		return cleanup(ctx, id)
	})
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/settings/beta-testers")
}
