package verification

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

const linkSent = "verification-link-sent"

func Notice(r *web.Request) *web.Response {
	if r.User[models.User]().EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("auth/verify-email")
}

func Store(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", linkSent)
}

func Verify(r *web.Request) *web.Response {
	_, err := auth.VerifyEmail[models.User](r)
	switch {
	case errors.Is(err, urls.ErrExpired), errors.Is(err, urls.ErrInvalidSignature),
		errors.Is(err, auth.ErrInvalidVerificationLink):
		return web.RedirectRoute("verification.notice").
			With("status", "That verification link has expired or is invalid. Please request a new one.")
	case err != nil:
		return web.Fail(err)
	}

	return auth.RedirectIntended("/dashboard?verified=1")
}
