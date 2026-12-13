package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheSecurityPageRequiresPasswordConfirmation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/security").AssertRedirect("/user/confirm-password")
}

func TestTheSecurityPageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithSession(confirmedSession(client)).Get("/settings/security").AssertOK().
		AssertInertia("settings/security").
		AssertProp("canManageTwoFactor", true).
		AssertProp("twoFactorEnabled", false).
		AssertProp("requiresConfirmation", true)
}

func TestPasswordCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/security").Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/settings/security").AssertValid().AssertFlash("toast.message", "Password updated.")

	client.NewBrowser().Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).
		AssertAuthenticated()
}

func TestTheCorrectPasswordMustBeProvidedToUpdateThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/security").Put("/settings/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalid("current_password")
}
