package twofactorqrcodes

import (
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/models"
	"app/support/twofactor"
)

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.TwoFactorSecret == nil {
		return web.JSON(map[string]any{})
	}

	url := twofactor.URL(config.From(r).App.Name, user.Email, user.TwoFactorSecret.Value)

	svg, err := twofactor.QRCodeSVG(url)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{"svg": svg, "url": url})
}
