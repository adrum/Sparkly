package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestTheProfilePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("settings/profile")
}

func TestProfileInformationCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Patch("/settings/profile", url.Values{"name": {"Test User"}, "email": {"test@example.com"}}).
		AssertRedirect("/settings/profile").
		AssertValid().
		AssertFlash("toast.message", "Profile updated.")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Test User", "email": "test@example.com", "email_verified_at": nil})
}

func TestEmailVerificationIsUnchangedWhenTheEmailIsUnchanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Patch("/settings/profile", url.Values{"name": {"Test User"}, "email": {user.Email}}).
		AssertRedirect("/settings/profile")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID, "email_verified_at": nil})
}

func TestUsersCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}})

	client.Post("/settings/profile", url.Values{"_method": {"DELETE"}, "password": {"password"}}).AssertRedirect("/").AssertGuest()
	client.AssertModelMissing(&user)
}

func TestTheCorrectPasswordIsRequiredToDeleteAnAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").
		Post("/settings/profile", url.Values{"_method": {"DELETE"}, "password": {"wrong-password"}}).
		AssertInvalid("password")
	client.AssertModelExists(&user)
}
