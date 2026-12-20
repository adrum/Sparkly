package feature_test

import (
	"net/url"
	"testing"

	"github.com/adrum/laravel-go-openid-connect/oidctest"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func oidcClient(t *testing.T, user oidctest.User) (*oidctest.Provider, *laraveltest.Client) {
	t.Helper()

	provider := oidctest.New(t, oidctest.WithUser(user))
	env := provider.Env("acme")
	env["ACME_LABEL"] = "Sign in with Acme ID"
	env["ACME_LOGO"] = "https://id.example.com/logo.svg"

	return provider, tests.New(t, laraveltest.Env(env))
}

func TestTheLoginPageOffersConfiguredProviders(t *testing.T) {
	_, client := oidcClient(t, oidctest.User{Subject: "user-1"})

	client.Get("/login").AssertOK().
		AssertProp("loginProviders.0.name", "acme").
		AssertProp("loginProviders.0.label", "Sign in with Acme ID").
		AssertProp("loginProviders.0.logo", "https://id.example.com/logo.svg")
}

func TestAProviderWithoutALabelGetsADefault(t *testing.T) {
	provider := oidctest.New(t, oidctest.WithUser(oidctest.User{Subject: "user-1"}))
	client := tests.New(t, laraveltest.Env(provider.Env("acme")))

	client.Get("/login").AssertOK().
		AssertProp("loginProviders.0.label", "Continue with Acme").
		AssertProp("loginProviders.0.logo", "")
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

func TestRegistrationCanBeTurnedOff(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"REGISTRATION_ENABLED": "false"}))

	client.Get("/register").AssertNotFound()
	client.Post("/register", url.Values{
		"name":                  {"Someone"},
		"email":                 {"someone@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertNotFound()
	client.Get("/login").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) { props.Equals("canRegister", false).Etc() })
}

func TestRegistrationIsOpenByDefault(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK()
	client.Get("/login").AssertInertiaMatches(func(props *webtest.JSON) { props.Equals("canRegister", true).Etc() })
}

func TestALoginKeepsTheProvidersPictureUpToDate(t *testing.T) {
	provider, client := oidcClient(t, oidctest.User{
		Subject: "user-42", Email: "ana@example.com", EmailVerified: true, Picture: "https://id.example.com/ana.png",
	})
	linked := client.Create(factories.User, func(u *models.User) {
		u.OIDCProvider = new("acme")
		u.OIDCSubject = new("user-42")
		u.Avatar = new("https://id.example.com/old.png")
	})

	provider.Login(client.WithoutRedirects(), "/auth/acme/redirect").AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{"id": linked.ID, "avatar": "https://id.example.com/ana.png"})
	client.Get("/settings/profile").AssertProp("auth.user.avatar", "https://id.example.com/ana.png")
}

func TestAPictureThatIsntHTTPSIsIgnored(t *testing.T) {
	provider, client := oidcClient(t, oidctest.User{
		Subject: "user-42", Email: "ana@example.com", EmailVerified: true, Picture: "http://id.example.com/ana.png",
	})

	provider.Login(client.WithoutRedirects(), "/auth/acme/redirect").AssertRedirect("/dashboard")

	client.AssertDatabaseHas("users", db.Values{"oidc_subject": "user-42", "avatar": nil})
}

func ssoOnlyClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	provider := oidctest.New(t, oidctest.WithUser(oidctest.User{Subject: "user-1"}))
	env := provider.Env("acme")
	env["PASSWORD_LOGIN_ENABLED"] = "false"

	return tests.New(t, laraveltest.Env(env))
}

func TestWithPasswordsOffAProviderIsTheOnlyWayIn(t *testing.T) {
	client := ssoOnlyClient(t)

	client.Get("/login").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("passwordLogin", false).Equals("canRegister", false).Etc()
	})
	client.Get("/auth/acme/redirect").AssertRedirectContains("authorize")

	for _, path := range []string{"/register", "/forgot-password", "/reset-password/token", "/two-factor-challenge"} {
		client.Get(path).AssertNotFound()
	}
	client.Post("/login", url.Values{"email": {"ana@example.com"}, "password": {"password"}}).AssertNotFound()
	client.Post("/forgot-password", url.Values{"email": {"ana@example.com"}}).AssertNotFound()
	client.Post("/reset-password", url.Values{"email": {"ana@example.com"}}).AssertNotFound()
}

func TestWithPasswordsOffThePasswordSettingsAreGone(t *testing.T) {
	client := ssoOnlyClient(t)
	user := client.Create(factories.User)
	signedIn := client.ActingAs(&user)

	signedIn.Get("/settings/profile").AssertOK()
	signedIn.Get("/settings/appearance").AssertOK()
	signedIn.Get("/settings/security").AssertNotFound()
	signedIn.Get("/user/confirm-password").AssertNotFound()
	signedIn.Put("/settings/password", url.Values{}).AssertNotFound()
	signedIn.Delete("/settings/profile").AssertNotFound()
	signedIn.Post("/user/two-factor-authentication", url.Values{}).AssertNotFound()
}

func TestPasswordsStayOnWithoutAProvider(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"PASSWORD_LOGIN_ENABLED": "false"}))

	client.Get("/login").AssertInertiaMatches(func(props *webtest.JSON) {
		props.Equals("passwordLogin", true).Etc()
	})
	client.Get("/forgot-password").AssertOK()
}
