package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/tests"
)

func TestTheEmailVerificationScreenRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify").AssertOK().AssertInertia("auth/verify-email")
}

func TestVerifiedUsersAreRedirectedFromTheVerificationScreen(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/email/verify").AssertRedirect("/dashboard")
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).From("/email/verify").Post("/email/verification-notification", nil).
		AssertRedirect("/email/verify").
		AssertSessionHas("status", "verification-link-sent")

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)

	client.ActingAs(&user).Get(link.RequestURI()).AssertRedirect("/dashboard?verified=1")
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestEmailIsNotVerifiedWithAnInvalidHash(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get(client.SignedRoute("verification.verify", "id", user.ID, "hash", "wrong")).
		AssertRedirect("/email/verify")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email_verified_at": nil})
}
