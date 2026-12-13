package twofactorsecretkeys

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.TwoFactorSecret == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(map[string]string{"secretKey": user.TwoFactorSecret.Value})
}
