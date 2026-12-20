package feature_test

import (
	"os"
	"path/filepath"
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

func TestBuiltAssetsAreCachedForAYear(t *testing.T) {
	client := tests.New(t)
	asset := firstBuiltAsset(t)

	client.Get("/build/assets/"+asset).AssertOK().
		AssertHeader("Cache-Control", "public, max-age=31536000, immutable")
	client.Get("/favicon.svg").AssertOK().AssertHeaderMissing("Cache-Control")
}

func firstBuiltAsset(t *testing.T) string {
	t.Helper()

	entries, err := os.ReadDir(filepath.Join("..", "..", "public", "build", "assets"))
	if err != nil || len(entries) == 0 {
		t.Skip("no built assets; run npm run build")
	}

	return entries[0].Name()
}
