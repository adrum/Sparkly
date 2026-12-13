package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheConfirmPasswordScreenRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/user/confirm-password").AssertOK().AssertInertia("auth/confirm-password")
}

func TestPasswordCanBeConfirmed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/security").AssertRedirect("/user/confirm-password")

	client.ActingAs(&user).Post("/user/confirm-password", url.Values{"password": {"password"}}).
		AssertRedirectContains("/settings/security").
		AssertValid()

	client.ActingAs(&user).Get("/settings/security").AssertOK()
}

func TestPasswordIsNotConfirmedWithAnInvalidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/user/confirm-password", url.Values{"password": {"wrong-password"}}).
		AssertInvalid("password")

	client.ActingAs(&user).GetJSON("/user/confirmed-password-status").AssertJSON(map[string]bool{"confirmed": false})
}
