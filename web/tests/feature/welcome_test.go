package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("welcome")
}

func TestSignedInVisitorsGoStraightToTheApps(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithoutRedirects().Get("/").AssertRedirect("/apps")
}

func TestUnknownPagesRenderTheErrorPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/missing").AssertNotFound().AssertInertia("error").AssertProp("error.status", 404)
}
