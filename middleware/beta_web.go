package middleware

import (
	"net/http"

	"app/models"
	"app/services"

	"go.laravel.com/web"
)

func BlockBetaWeb() web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		user := models.CurrentUser(r)
		if user == nil {
			return next(r)
		}
		beta, err := services.IsBetaTester(r, user.ID)
		if err != nil {
			return web.Fail(err)
		}
		if beta {
			return web.Abort(http.StatusForbidden)
		}
		return next(r)
	})
}
