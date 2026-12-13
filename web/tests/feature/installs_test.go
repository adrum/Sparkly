package feature_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// buildIn creates an app with one feed of the given kind and a build in it.
func buildIn(t *testing.T, client *laraveltest.Client, kind models.FeedKind) models.Build {
	t.Helper()

	app := client.Create(factories.App, func(a *models.App) {
		a.Slug = "com.example.app"
		a.BundleID = new("com.example.app")
	})
	feed := client.Create(factories.Feed.State(factories.FeedOf(kind)).For("app", app))
	key := app.Slug + "/app/MyApp-1.0.0-7." + extensionOf(kind)

	return client.Create(factories.Build.For("feed", feed), func(b *models.Build) {
		b.AppID = app.ID
		b.ArtifactType = kind.ExpectedArtifact()
		b.EnclosureURL = "app/MyApp-1.0.0-7." + extensionOf(kind)
		b.EnclosureKey = &key
	})
}

func extensionOf(kind models.FeedKind) string {
	return strings.TrimPrefix(kind.AllowedExtensions()[0], ".")
}

func signedRoute(t *testing.T, client *laraveltest.Client, name string, params ...any) string {
	t.Helper()

	link, err := urls.SignedRoute(client.Context(), name, params...)
	if err != nil {
		t.Fatal(err)
	}

	return link
}

func TestAnIOSTesterGetsAnItmsServicesURL(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	build := buildIn(t, client, models.IOSDevice)

	res := client.ActingAs(&user).PostJSON("/builds/"+itoa(build.ID)+"/install", map[string]any{}).
		AssertOK().
		AssertJSONPath("kind", "itms-services")

	body := res.JSON[map[string]any]()
	install := body["installUrl"].(string)
	if !strings.HasPrefix(install, "itms-services://?action=download-manifest&url=") {
		t.Errorf("install URL: %s", install)
	}
	if manifest, _ := url.QueryUnescape(strings.TrimPrefix(install, "itms-services://?action=download-manifest&url=")); !strings.Contains(manifest, "/manifest.plist?") {
		t.Errorf("manifest URL: %s", manifest)
	}

	client.AssertDatabaseHas("install_events", db.Values{
		"build_id": build.ID,
		"status":   models.InstallRequested,
		"app_slug": "com.example.app",
		"user_id":  user.ID,
	})
}

func TestAnAndroidTesterGetsADirectDownload(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	build := buildIn(t, client, models.AndroidDevice)

	client.ActingAs(&user).PostJSON("/builds/"+itoa(build.ID)+"/install", map[string]any{}).
		AssertOK().
		AssertJSONPath("kind", "download").
		AssertJSONPathWhere("installUrl", func(link string) bool { return strings.Contains(link, "/download?") })
}

func TestBuildsThatCantInstallOverTheAirAreRefused(t *testing.T) {
	cases := map[models.FeedKind]string{
		models.IOSSimulator:  "This is a simulator build. Install it from the Sparkly macOS app.",
		models.AndroidBundle: "This is an Android App Bundle. Download it and install with bundletool.",
	}

	for kind, message := range cases {
		t.Run(string(kind), func(t *testing.T) {
			client := tests.New(t)
			user := client.Create(factories.User)
			build := buildIn(t, client, kind)

			client.ActingAs(&user).PostJSON("/builds/"+itoa(build.ID)+"/install", map[string]any{}).
				AssertUnprocessable().
				AssertJSONPath("message", message)

			client.AssertDatabaseHas("install_events", db.Values{"build_id": build.ID, "status": models.InstallRejected})
		})
	}
}

func TestStartingAnInstallRequiresSigningIn(t *testing.T) {
	client := tests.New(t)
	build := buildIn(t, client, models.IOSDevice)

	client.PostJSON("/builds/"+itoa(build.ID)+"/install", map[string]any{}).AssertUnauthorized()
}

func TestAnInstallIsAttributedToTheTestersOwnDeviceOnly(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mine := client.Create(factories.Device.For("user", user))
	theirs := client.Create(factories.Device)
	build := buildIn(t, client, models.IOSDevice)

	client.ActingAs(&user).PostJSON("/builds/"+itoa(build.ID)+"/install", map[string]any{"device_id": mine.ID}).AssertOK()
	client.ActingAs(&user).PostJSON("/builds/"+itoa(build.ID)+"/install", map[string]any{"device_id": theirs.ID}).AssertOK()

	client.AssertDatabaseHas("install_events", db.Values{"device_id": mine.ID})
	client.AssertDatabaseHas("install_events", db.Values{"device_id": nil})
	client.AssertDatabaseMissing("install_events", db.Values{"device_id": theirs.ID})
}

func TestTheManifestIsAPlistIOSCanRead(t *testing.T) {
	client := tests.New(t)
	build := buildIn(t, client, models.IOSDevice)

	res := client.Get(signedRoute(t, client, "install.manifest", "build", build.ID)).
		AssertOK().
		AssertHeaderContains("Content-Type", "application/xml")

	for _, want := range []string{
		"<string>software-package</string>",
		"<key>bundle-identifier</key>",
		"<string>com.example.app</string>",
		"<key>bundle-version</key>",
		"/com.example.app/app/MyApp-1.0.0-7.ipa",
	} {
		if !strings.Contains(res.Body, want) {
			t.Errorf("manifest has no %q:\n%s", want, res.Body)
		}
	}
}

func TestTheManifestRefusesUnsignedTamperedAndExpiredURLs(t *testing.T) {
	client := tests.New(t)
	build := buildIn(t, client, models.IOSDevice)

	client.Get("/install/" + itoa(build.ID) + "/manifest.plist").AssertForbidden()
	client.Get(signedRoute(t, client, "install.manifest", "build", build.ID) + "&extra=1").AssertForbidden()

	expiring, err := urls.TemporarySignedRoute(client.Context(), "install.manifest", 15*time.Minute, "build", build.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Travel(16 * time.Minute)
	client.Get(expiring).AssertForbidden()
}

func TestThereIsNoManifestForASimulatorBuild(t *testing.T) {
	client := tests.New(t)
	build := buildIn(t, client, models.IOSSimulator)

	client.Get(signedRoute(t, client, "install.manifest", "build", build.ID)).AssertNotFound()
}

func TestADownloadRedirectsToStorageAndIsRecorded(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	build := buildIn(t, client, models.IOSDevice)
	publish(t, client, *build.EnclosureKey, "ipa-bytes")

	event := models.InstallEvent{BuildID: &build.ID, AppID: &build.AppID, UserID: &user.ID, Status: models.InstallRequested}
	if err := model.Create(client.Context(), &event); err != nil {
		t.Fatal(err)
	}

	client.Get(signedRoute(t, client, "install.download", "build", build.ID, "event", event.ID)).
		AssertRedirectContains("MyApp-1.0.0-7.ipa")

	client.AssertDatabaseHas("install_events", db.Values{"id": event.ID, "status": models.InstallDownloaded})
}
