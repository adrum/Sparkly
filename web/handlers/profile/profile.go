package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/toast"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email,
			rule.Required,
			rule.Email,
			rule.Max(255),
			model.Unique[models.User]().Ignore(r.User[models.User]()),
		),
	), nil
}

type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, auth.CurrentPassword))
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("settings/profile", inertia.Props{"mustVerifyEmail": true})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := r.User[models.User]()
	values := db.Values{"name": form.Name, "email": form.Email}
	if form.Email != user.Email {
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	toast.Success(r, "Profile updated.")

	return web.RedirectRoute("profile.edit")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteAccount](); err != nil {
		return web.Fail(err)
	}

	user := *r.User[models.User]()

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}
