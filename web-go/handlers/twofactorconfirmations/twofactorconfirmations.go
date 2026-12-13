package twofactorconfirmations

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/support/toast"
	"app/support/twofactor"
)

const errorBag = "confirmTwoFactorAuthentication"

type Confirmation struct {
	Code string `json:"code"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[Confirmation]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	if user.TwoFactorSecret == nil || user.TwoFactorConfirmedAt != nil {
		return invalid("Two-factor authentication is not being set up.")
	}

	if !twofactor.Verify(user.TwoFactorSecret.Value, form.Code, date.Now(r)) {
		return invalid("The provided two factor authentication code was invalid.")
	}

	if err := model.Update(r, user, db.Values{"two_factor_confirmed_at": date.Now(r)}); err != nil {
		return web.Fail(err)
	}

	toast.Success(r, "Two-factor authentication enabled.")

	return web.Back()
}

func invalid(message string) *web.Response {
	return web.Fail(&web.InputError{
		Fields: validation.Errors{{Field: "code", Messages: []string{message}}},
		Bag:    errorBag,
	})
}
