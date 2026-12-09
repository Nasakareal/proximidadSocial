package auth

import (
	"strings"

	"go.laravel.com/auth"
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
