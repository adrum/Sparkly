package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheResetPasswordLinkScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/forgot-password").AssertOK().AssertInertia("auth/forgot-password")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirect("/forgot-password").
		AssertSessionHas("status", "A reset link will be sent if the account exists.")

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}

	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.Get(link.RequestURI()).AssertOK().
		AssertInertia("auth/reset-password").
		AssertProp("token", token).
		AssertProp("email", user.Email)

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login").AssertValid()

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).AssertAuthenticated()
}

func TestPasswordsCanNotBeResetWithAnInvalidToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/reset-password", url.Values{
		"token":                 {"invalid-token"},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertInvalid("email")
}
