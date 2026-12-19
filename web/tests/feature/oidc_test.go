package feature_test

import (
	"testing"

	"github.com/adrum/laravel-go-openid-connect/oidctest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func oidcClient(t *testing.T, user oidctest.User) (*oidctest.Provider, *laraveltest.Client) {
	t.Helper()

	provider := oidctest.New(t, oidctest.WithUser(user))
	env := provider.Env("acme")
	env["ACME_LABEL"] = "Acme ID"

	return provider, tests.New(t, laraveltest.Env(env))
}

func TestTheLoginPageOffersConfiguredProviders(t *testing.T) {
	_, client := oidcClient(t, oidctest.User{Subject: "user-1"})

	client.Get("/login").AssertOK().
		AssertProp("loginProviders.0.name", "acme").
		AssertProp("loginProviders.0.label", "Acme ID")
}

func TestAnUnknownProviderIsNotFound(t *testing.T) {
	_, client := oidcClient(t, oidctest.User{Subject: "user-1"})

	client.Get("/auth/nobody/redirect").AssertNotFound()
}

func TestAFirstLoginCreatesAVerifiedAccount(t *testing.T) {
	provider, client := oidcClient(t, oidctest.User{
		Subject: "user-42", Email: "Taylor@Example.com", EmailVerified: true, Name: "Taylor Otwell",
	})

	provider.Login(client.WithoutRedirects(), "/auth/acme/redirect").AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{
		"email": "taylor@example.com", "name": "Taylor Otwell", "oidc_provider": "acme", "oidc_subject": "user-42",
	})
	client.Get("/apps").AssertOK()
}

func TestALoginLinksAnExistingAccountByVerifiedEmail(t *testing.T) {
	provider, client := oidcClient(t, oidctest.User{Subject: "user-7", Email: "ana@example.com", EmailVerified: true})
	existing := client.Create(factories.User, func(u *models.User) { u.Email = "ana@example.com" })

	provider.Login(client.WithoutRedirects(), "/auth/acme/redirect").AssertRedirect("/dashboard")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": existing.ID, "oidc_provider": "acme", "oidc_subject": "user-7"})
}

func TestAnUnverifiedEmailNeverLinksAnAccount(t *testing.T) {
	provider, client := oidcClient(t, oidctest.User{Subject: "user-9", Email: "ana@example.com", EmailVerified: false})
	client.Create(factories.User, func(u *models.User) { u.Email = "ana@example.com" })

	provider.Login(client.WithoutRedirects(), "/auth/acme/redirect").AssertRedirect("/login")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseMissing("users", db.Values{"oidc_subject": "user-9"})
}

func TestALaterLoginFindsTheAccountBySubject(t *testing.T) {
	provider, client := oidcClient(t, oidctest.User{Subject: "user-42", Email: "new@example.com", EmailVerified: true})
	linked := client.Create(factories.User, func(u *models.User) {
		u.Email = "old@example.com"
		u.OIDCProvider = new("acme")
		u.OIDCSubject = new("user-42")
	})

	provider.Login(client.WithoutRedirects(), "/auth/acme/redirect").AssertRedirect("/dashboard")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": linked.ID, "email": "old@example.com"})
}
