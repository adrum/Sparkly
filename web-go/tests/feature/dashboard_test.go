package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreRedirectedToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestTheDashboardIsTheAppCatalog(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertInertia("catalog/index").
		AssertProp("auth.user.email", user.Email).
		AssertProp("sidebarOpen", true)
}

func TestUnverifiedUsersAreRedirectedToTheVerificationNotice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/dashboard").AssertRedirect("/email/verify")
}
