// Package admin guards the routes only administrators may reach.
package admin

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// Required answers 404 to anyone but an administrator, so testers don't
// learn the admin area exists.
type Required struct{}

func (Required) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin() {
		return web.Abort(http.StatusNotFound)
	}

	return next(r)
}
