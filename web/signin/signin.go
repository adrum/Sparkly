// Package signin guards the routes that only exist while people may sign in
// or sign up with a password.
package signin

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

// Passwords answers 404 while PASSWORD_LOGIN_ENABLED is off.
type Passwords struct{}

func (Passwords) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Login.Passwords {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}

// Registration answers 404 while sign-up is off.
type Registration struct{}

func (Registration) Handle(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Login.Registration {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
