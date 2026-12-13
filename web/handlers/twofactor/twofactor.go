package twofactor

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/twofactor"
)

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.HasEnabledTwoFactor() {
		return web.Back()
	}

	secret, err := twofactor.GenerateSecret()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, user, db.Values{
		"two_factor_secret":         secret,
		"two_factor_recovery_codes": twofactor.RecoveryCodes(),
		"two_factor_confirmed_at":   nil,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := model.Update(r, r.User[models.User](), db.Values{
		"two_factor_secret":         nil,
		"two_factor_recovery_codes": nil,
		"two_factor_confirmed_at":   nil,
	}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
