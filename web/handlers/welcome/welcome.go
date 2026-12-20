package welcome

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// Show is the landing page for people who haven't signed in; everyone else
// goes straight to the apps.
func Show(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.Redirect("/apps")
	}

	return inertia.Render("welcome", nil)
}
