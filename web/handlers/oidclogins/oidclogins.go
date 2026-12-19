// Package oidclogins signs people in through the OpenID Connect providers
// named in OIDC_PROVIDERS.
package oidclogins

import (
	"errors"
	"net/http"

	oidc "github.com/adrum/laravel-go-openid-connect"
	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
)

// Create sends the browser to the provider.
func Create(r *web.Request) *web.Response {
	provider, ok := configured(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	return oidc.Redirect(r, provider)
}

// Store completes a login when the provider sends the browser back.
func Store(r *web.Request) *web.Response {
	provider, ok := configured(r)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	profile, err := oidc.User(r, provider)
	if errors.Is(err, social.ErrDenied) {
		return web.RedirectRoute("login")
	}
	if err != nil {
		return web.Fail(err)
	}

	user, err := actions.UserForLogin(r, string(provider), profile)
	if errors.Is(err, actions.ErrNoAccountEmail) {
		return web.RedirectRoute("login").With("status", "Your account at that sign-in provider has no verified email address.")
	}
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func configured(r *web.Request) (social.Provider, bool) {
	name := r.PathValue("provider")
	for _, provider := range services.From(r).Login.Providers {
		if provider.Name == name {
			return social.Provider(name), true
		}
	}

	return "", false
}
