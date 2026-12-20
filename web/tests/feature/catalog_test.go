package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheAdminAreaIsHiddenFromTesters(t *testing.T) {
	for _, path := range []string{"/admin/apps", "/admin/installs", "/admin/devices", "/admin/index-feed"} {
		t.Run(path, func(t *testing.T) {
			client := tests.New(t)
			tester := client.Create(factories.User)
			admin := client.Create(factories.User.State(factories.Admin))

			client.ActingAs(&tester).Get(path).AssertNotFound()
			client.ActingAs(&admin).Get(path).AssertOK()
		})
	}
}

func TestTheCatalogRequiresSigningIn(t *testing.T) {
	client := tests.New(t)

	client.Get("/apps").AssertRedirect("/login")
}

func TestTestersSeeOnlyVisibleApps(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)
	visible := client.Create(factories.App, func(a *models.App) { a.Name = "Visible" })
	client.Create(factories.Feed.For(visible, "app"))
	client.Create(factories.App.State(factories.Hidden), func(a *models.App) { a.Name = "Hidden" })

	client.ActingAs(&tester).Get("/apps").AssertOK().
		AssertInertia("catalog/index").
		AssertProp("apps.0.name", "Visible").
		AssertPropMissing("apps.1")
}

func TestAHiddenAppHasNoPageForTesters(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)
	hidden := client.Create(factories.App.State(factories.Hidden))

	client.ActingAs(&tester).Get("/apps/" + hidden.Slug).AssertNotFound()
}

func TestAnAppPageListsItsBuildsNewestFirst(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)
	build := buildIn(t, client, models.IOSDevice)
	client.Create(factories.Build.For(models.AppFeed{ID: build.AppFeedID}, "feed"), func(b *models.Build) {
		b.AppID = build.AppID
		b.Version = "99999"
		b.VersionSort = new(int64(99999))
	})

	client.ActingAs(&tester).Get("/apps/com.example.app").AssertOK().
		AssertInertia("catalog/show").
		AssertProp("app.feeds.0.builds.0.version", "99999").
		AssertProp("app.feeds.0.builds.1.isInstallable", true).
		AssertProp("app.feeds.0.builds.0.enclosureUrl", nil)
}

func TestAnAdminSeesAHiddenAppWithItsSources(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	hidden := client.Create(factories.App.State(factories.Hidden))

	client.ActingAs(&admin).Get("/admin/apps/"+hidden.Slug).AssertOK().
		AssertInertia("admin/apps/show").
		AssertProp("app.isHidden", true)
}

func TestRenamingAnAppFreezesItAgainstTheSidecar(t *testing.T) {
	client := tests.New(t)
	admin := client.Create(factories.User.State(factories.Admin))
	app := client.Create(factories.App, func(a *models.App) { a.Name = "Old"; a.Description = new("Same") })

	client.ActingAs(&admin).From("/apps").Put("/admin/apps/"+app.Slug, url.Values{
		"name":        {"New"},
		"bundle_id":   {*app.BundleID},
		"description": {"Same"},
		"is_hidden":   {"0"},
	}).AssertRedirectBackWithoutErrors()

	updated, err := model.Find[models.App](client.Context(), app.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "New" || !updated.IsOverridden("name") || updated.IsOverridden("description") || updated.IsOverridden("bundle_id") {
		t.Errorf("name %q, overrides %v", updated.Name, updated.Overrides)
	}
}

func TestATesterRegistersAndRemovesADevice(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)

	client.ActingAs(&tester).From("/apps").Post("/devices", url.Values{
		"name":       {"My iPhone"},
		"platform":   {"ios"},
		"udid":       {"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		"model":      {"iPhone 15"},
		"os_version": {"18.2"},
	}).AssertRedirectBackWithoutErrors()

	device, err := model.Query[models.Device]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if device.UserID != tester.ID || len(device.Token) < 40 {
		t.Errorf("owner %d, token %q", device.UserID, device.Token)
	}

	client.ActingAs(&tester).From("/apps").Delete("/devices/" + itoa(device.ID)).AssertRedirectBack()
	client.AssertDatabaseCount("devices", 0)
}

func TestDevicesAcceptTheUDIDFormatsHardwareReports(t *testing.T) {
	for name, udid := range map[string]string{
		"modern ECID form": "00008130-00011D2E2290013A",
		"legacy 40 hex":    "eeb48443923504f2a7451c29aba92e307fb0bec2",
		"uppercase legacy": "EEB48443923504F2A7451C29ABA92E307FB0BEC2",
	} {
		t.Run(name, func(t *testing.T) {
			client := tests.New(t)
			tester := client.Create(factories.User)

			client.ActingAs(&tester).From("/apps").Post("/devices", url.Values{"name": {"Test device"}, "platform": {"ios"}, "udid": {udid}}).
				AssertRedirectBackWithoutErrors()

			client.AssertDatabaseHas("devices", db.Values{"udid": udid})
		})
	}
}

func TestAMalformedUDIDIsRejected(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)

	client.ActingAs(&tester).From("/apps").Post("/devices", url.Values{"name": {"My iPhone"}, "platform": {"ios"}, "udid": {"not a udid!"}}).
		AssertInvalid("udid")
}

func TestATesterCantTouchSomeoneElsesDevice(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)
	theirs := client.Create(factories.Device)

	client.ActingAs(&tester).From("/apps").Delete("/devices/" + itoa(theirs.ID)).AssertForbidden()
	client.AssertDatabaseCount("devices", 1)
}

func TestAPushSubscriptionIsStoredOncePerEndpoint(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)
	payload := map[string]any{
		"endpoint": "https://fcm.googleapis.com/fcm/send/abc123",
		"keys":     map[string]string{"p256dh": "BPublicKey", "auth": "authsecret"},
	}

	client.ActingAs(&tester).PostJSON("/push", payload).AssertOK()
	client.ActingAs(&tester).PostJSON("/push", payload).AssertOK()
	client.AssertDatabaseCount("push_subscriptions", 1)

	client.ActingAs(&tester).DeleteJSON("/push", map[string]string{"endpoint": "https://fcm.googleapis.com/fcm/send/abc123"}).AssertOK()
	client.AssertDatabaseCount("push_subscriptions", 0)
}

func TestAnEndpointThatMovesAccountsIsReassigned(t *testing.T) {
	client := tests.New(t)
	endpoint := "https://fcm.googleapis.com/fcm/send/shared"
	subscribe(t, client, client.Create(factories.User), endpoint)
	second := client.Create(factories.User)

	client.ActingAs(&second).PostJSON("/push", map[string]any{
		"endpoint": endpoint,
		"keys":     map[string]string{"p256dh": "BPublicKey", "auth": "authsecret"},
	}).AssertOK()

	client.AssertDatabaseCount("push_subscriptions", 1)
	client.AssertDatabaseHas("push_subscriptions", db.Values{"user_id": second.ID})
}

func TestAPushSubscriptionOnlyLinksTheTestersOwnDevice(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)
	theirs := client.Create(factories.Device)

	client.ActingAs(&tester).PostJSON("/push", map[string]any{
		"endpoint":  "https://fcm.googleapis.com/fcm/send/abc123",
		"keys":      map[string]string{"p256dh": "BPublicKey", "auth": "authsecret"},
		"device_id": theirs.ID,
	}).AssertUnprocessable()
}

func TestATesterWatchesAndUnwatchesAnApp(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)
	app := client.Create(factories.App)

	client.ActingAs(&tester).From("/apps").Post("/apps/"+app.Slug+"/watch", nil).AssertRedirectBack()
	client.ActingAs(&tester).From("/apps").Post("/apps/"+app.Slug+"/watch", nil).AssertRedirectBack()
	client.AssertDatabaseCount("app_watches", 1)

	client.ActingAs(&tester).From("/apps").Delete("/apps/" + app.Slug + "/watch").AssertRedirectBack()
	client.AssertDatabaseCount("app_watches", 0)
}

func TestTheCatalogMarksWatchedApps(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)
	app := client.Create(factories.App)
	client.Create(factories.Feed.For(app, "app"))
	watch(t, client, tester, app)

	client.ActingAs(&tester).Get("/apps").AssertOK().AssertProp("apps.0.isWatched", true)
}

func TestTheCatalogOffersTheIndexAsASparkleySource(t *testing.T) {
	client := tests.New(t)
	tester := client.Create(factories.User)

	client.ActingAs(&tester).Get("/apps").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("indexURL", func(url string) bool { return strings.HasSuffix(url, "sparkley-index.json") }).Etc()
		})
}

func TestTheIndexSitsUnderThePrefixByDefault(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"SPARKLY_PREFIX": "/sparkly/"}))
	tester := client.Create(factories.User)

	client.ActingAs(&tester).Get("/apps").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("indexURL", func(url string) bool { return strings.HasSuffix(url, "/sparkly/sparkley-index.json") }).Etc()
		})
}
