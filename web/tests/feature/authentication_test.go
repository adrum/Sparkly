package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("auth/login").AssertProp("canResetPassword", true)
}

func TestUsersCanAuthenticateUsingTheLoginScreen(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)
}

func TestUsersWithTwoFactorEnabledAreRedirectedToTheChallenge(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.WithTwoFactor)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge").
		AssertSessionHas("login.id", user.ID).
		AssertGuest()
}

func TestUsersCanNotAuthenticateWithAnInvalidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertRedirect("/login").
		AssertInvalid("email").
		AssertGuest()
}

func TestUsersCanLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestUsersAreRateLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
			AssertInvalidMessage("email", "These credentials do not match our records.")
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertInvalidMessage("email", "Too many login attempts. Please try again later.")
}
