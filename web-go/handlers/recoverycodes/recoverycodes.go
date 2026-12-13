package recoverycodes

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/twofactor"
)

func Index(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.TwoFactorSecret == nil || user.TwoFactorRecoveryCodes == nil {
		return web.JSON([]string{})
	}

	return web.JSON(user.TwoFactorRecoveryCodes.Value)
}

func Store(r *web.Request) *web.Response {
	if err := model.Update(r, r.User[models.User](), db.Values{
		"two_factor_recovery_codes": twofactor.RecoveryCodes(),
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
