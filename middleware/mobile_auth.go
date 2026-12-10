package middleware

import (
	"errors"

	"app/models"
	"app/services"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func MobileAuth() web.Middleware {
	return auth.Via[models.User](func(r *web.Request) (*models.User, error) {
		token := r.BearerToken()

		if token == "" {
			return nil, nil
		}

		record, err := services.AuthenticateMobileToken(r, token)

		if errors.Is(err, services.ErrInvalidToken) {
			return nil, nil
		}

		if err != nil {
			return nil, err
		}

		user, err := db.SelectOne[models.User](r, `
			SELECT *
			FROM users
			WHERE id = ?
			LIMIT 1
		`, record.UserID)

		if db.IsNotFound(err) {
			return nil, nil
		}

		if err != nil {
			return nil, err
		}

		return &user, nil
	})
}
