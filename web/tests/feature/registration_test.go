package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"

	"app/tests"
)

func TestTheRegistrationScreenRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("auth/register")
}

func TestNewUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Test User"},
		"email":                 {"Test@Example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "test@example.com"})

	if sent := emails.Queued[auth.VerificationEmail](); len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
}

func TestRegistrationRequiresAConfirmedPassword(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Test User"},
		"email":                 {"test@example.com"},
		"password":              {"password"},
		"password_confirmation": {"different"},
	}).AssertInvalid("password").AssertGuest()
}
