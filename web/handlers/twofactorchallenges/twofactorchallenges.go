package twofactorchallenges

import (
	"errors"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/web"

	"app/models"
	"app/support/twofactor"
)

type Challenge struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func Create(r *web.Request) *web.Response {
	if _, err := challengedUser(r); err != nil {
		return web.RedirectRoute("login")
	}

	return inertia.Render("auth/two-factor-challenge")
}

func Store(r *web.Request) *web.Response {
	user, err := challengedUser(r)
	if err != nil {
		return web.RedirectRoute("login")
	}

	form, err := r.Bind[Challenge]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "two-factor:" + strconv.FormatInt(user.ID, 10)

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("code", "Too many attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	if form.RecoveryCode != "" {
		if !useRecoveryCode(r, user, form.RecoveryCode) {
			_ = rate.Hit(r, key, limit)

			return web.Invalid("recovery_code", "The provided two factor recovery code was invalid.")
		}
	} else if !twofactor.Verify(user.TwoFactorSecret.Value, form.Code, date.Now(r)) {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("code", "The provided two factor authentication code was invalid.")
	}

	_ = rate.Clear(r, key)

	remember, _ := r.Session().Value[bool]("login.remember")
	r.Session().Forget("login.id", "login.remember")

	if err := auth.Login(r, user, remember); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func challengedUser(r *web.Request) (*models.User, error) {
	id, ok := r.Session().Value[int64]("login.id")
	if !ok {
		return nil, auth.ErrUnauthenticated
	}

	user, err := model.Find[models.User](r, id)
	if err != nil {
		return nil, err
	}
	if !user.HasEnabledTwoFactor() {
		return nil, auth.ErrUnauthenticated
	}

	return &user, nil
}

func useRecoveryCode(r *web.Request, user *models.User, code string) bool {
	if user.TwoFactorRecoveryCodes == nil {
		return false
	}

	codes, ok := twofactor.ReplaceRecoveryCode(user.TwoFactorRecoveryCodes.Value, code)
	if !ok {
		return false
	}

	return model.Update(r, user, db.Values{"two_factor_recovery_codes": codes}) == nil
}
