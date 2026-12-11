package auth

import (
	"net/http"
	"strings"

	"app/models"
	"app/services"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type LoginForm struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	key := "login:" + email + "|" + r.IP()
	limit := rate.PerMinute(5)

	if _, err := rate.Check(r, key, limit); err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, email, form.Password, false); err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if user != nil {
		beta, err := services.IsBetaTester(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if beta {
			_ = auth.Logout(r)
			return web.JSON(map[string]string{"message": "Las cuentas de evaluación solo pueden iniciar sesión desde la aplicación móvil."}).WithStatus(http.StatusForbidden)
		}
	}

	_, _ = db.Exec(r, `DELETE FROM sessions WHERE user_id IN (SELECT bt.user_id FROM beta_testers bt) AND user_id=?`, user.ID)

	_ = rate.Clear(r, key)

	return auth.RedirectIntendedRoute("dashboard")
}

func Logout(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
