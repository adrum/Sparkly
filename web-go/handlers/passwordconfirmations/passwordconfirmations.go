package passwordconfirmations

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

const (
	confirmedAtKey = "auth.password_confirmed_at"
	intendedKey    = "url.intended"
	timeout        = 3 * time.Hour
)

// Required sends users who haven't confirmed their password recently to the
// confirmation page before they reach sensitive routes.
type Required struct{}

func (Required) Handle(r *web.Request, next web.Next) *web.Response {
	if IsRecentlyConfirmed(r) {
		return next(r)
	}

	if r.ExpectsJSON() {
		return web.JSON(map[string]string{"message": "Password confirmation required."}).
			WithStatus(http.StatusLocked)
	}

	if r.Method == http.MethodGet {
		r.Session().Put(intendedKey, r.FullURL())
	}

	return web.RedirectRoute("password.confirm")
}

func IsRecentlyConfirmed(r *web.Request) bool {
	confirmedAt, ok := r.Session().Value[int64](confirmedAtKey)

	return ok && date.Now(r).Sub(time.Unix(confirmedAt, 0)) < timeout
}

type ConfirmPassword struct {
	Password string `json:"password"`
}

func (f *ConfirmPassword) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("auth/confirm-password")
}

func Status(r *web.Request) *web.Response {
	return web.JSON(map[string]bool{"confirmed": IsRecentlyConfirmed(r)})
}

func Store(r *web.Request) *web.Response {
	if _, err := r.Validate[ConfirmPassword](); err != nil {
		return web.Fail(err)
	}

	r.Session().Put(confirmedAtKey, date.Now(r).Unix())

	return auth.RedirectIntendedRoute("dashboard")
}
