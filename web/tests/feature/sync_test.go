package feature_test

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func publish(t *testing.T, client *laraveltest.Client, key, contents string) {
	t.Helper()

	if err := storage.Use("public").Put(client.Context(), key, []byte(contents)); err != nil {
		t.Fatal(err)
	}
}

func publishFeed(t *testing.T, client *laraveltest.Client, slug string, kind models.FeedKind, items ...string) {
	t.Helper()

	publish(t, client, slug+"/"+kind.Filename(), `<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
  <channel>
    <title>`+slug+`</title>
    `+strings.Join(items, "\n")+`
  </channel>
</rss>`)
}

func item(version, file string) string {
	return fmt.Sprintf(`<item>
  <title>Version %[1]s</title>
  <guid>%[1]s</guid>
  <pubDate>Wed, 15 Jan 2025 10:30:00 +0000</pubDate>
  <sparkle:version>%[1]s</sparkle:version>
  <sparkle:shortVersionString>1.0.%[1]s</sparkle:shortVersionString>
  <enclosure url="builds/%[2]s" length="1000" />
</item>`, version, file)
}

func itemWithBundle(guid, version, bundleID, file string) string {
	return fmt.Sprintf(`<item>
  <guid>%s</guid>
  <sparkle:version>%s</sparkle:version>
  <sparkle:bundleIdentifier>%s</sparkle:bundleIdentifier>
  <enclosure url="builds/%s" length="10" />
</item>`, guid, version, bundleID, file)
}

func syncCatalog(t *testing.T, client *laraveltest.Client) actions.SyncResult {
	t.Helper()

	result, err := actions.SyncCatalog(client.Context(), actions.SyncOptions{Publish: true, Notify: true})
	if err != nil {
		t.Fatal(err)
	}

	return result
}

func publishedIndex(t *testing.T, client *laraveltest.Client) actions.Index {
	t.Helper()

	contents, err := storage.Use("public").Get(client.Context(), "sparkly-index.json")
	if err != nil {
		t.Fatal(err)
	}

	var index actions.Index
	if err := json.Unmarshal(contents, &index); err != nil {
		t.Fatal(err)
	}

	return index
}

func soleApp(t *testing.T, client *laraveltest.Client) models.App {
	t.Helper()

	app, err := model.Query[models.App]().With("feeds").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return app
}

func versionsInFeedOrder(t *testing.T, client *laraveltest.Client) []string {
	t.Helper()

	versions, err := models.InFeedOrder(model.Query[models.Build]()).Pluck[string](client.Context(), "version")
	if err != nil {
		t.Fatal(err)
	}

	return versions
}

func entryFor(index actions.Index, platform models.Platform, slug string) *actions.IndexEntry {
	for i, entry := range index.Apps {
		if entry.Platform == platform && entry.Slug == slug {
			return &index.Apps[i]
		}
	}

	return nil
}

func TestSyncDiscoversAppsAndTheirFeeds(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSSimulator, item("1", "MyApp.app.zip"))
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.ipa"))
	publishFeed(t, client, "com.example.myapp", models.AndroidDevice, item("1", "MyApp.apk"))

	syncCatalog(t, client)

	app := soleApp(t, client)
	if len(app.Feeds) != 3 {
		t.Fatalf("got %d feeds", len(app.Feeds))
	}
	if platforms := app.Platforms(); !slices.Contains(platforms, models.IOS) || !slices.Contains(platforms, models.Android) {
		t.Errorf("platforms: %v", platforms)
	}

	client.AssertDatabaseHas("app_feeds", db.Values{"kind": models.IOSSimulator, "variant": models.SimulatorVariant})
	client.AssertDatabaseHas("app_feeds", db.Values{"kind": models.IOSDevice, "variant": models.DeviceVariant})
	client.AssertDatabaseHas("builds", db.Values{"artifact_type": models.AppZip, "enclosure_key": "com.example.myapp/builds/MyApp.app.zip"})
	client.AssertDatabaseHas("builds", db.Values{"artifact_type": models.IPA, "enclosure_key": "com.example.myapp/builds/MyApp.ipa"})
}

func TestSyncIgnoresDirectoriesWithoutAnAppcast(t *testing.T) {
	client := tests.New(t)
	publish(t, client, "not-an-app/readme.txt", "hello")
	publishFeed(t, client, "com.example.myapp", models.IOSSimulator, item("1", "MyApp.app.zip"))

	syncCatalog(t, client)

	client.AssertDatabaseCount("apps", 1)
	client.AssertDatabaseHas("apps", db.Values{"slug": "com.example.myapp"})
}

func TestSyncAddsNewBuildsAndPrunesOnesThatLeaveTheFeed(t *testing.T) {
	client := tests.New(t)

	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp-1.ipa"))
	syncCatalog(t, client)
	client.AssertDatabaseCount("builds", 1)

	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("2", "MyApp-2.ipa"), item("1", "MyApp-1.ipa"))
	syncCatalog(t, client)
	if got := versionsInFeedOrder(t, client); !slices.Equal(got, []string{"2", "1"}) {
		t.Errorf("after adding: %v", got)
	}

	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("2", "MyApp-2.ipa"))
	syncCatalog(t, client)
	if got := versionsInFeedOrder(t, client); !slices.Equal(got, []string{"2"}) {
		t.Errorf("after pruning: %v", got)
	}
}

func TestSyncDoesNotReportAnUnchangedFeedAsNew(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.ipa"))

	if first := syncCatalog(t, client).NewBuilds; first != 1 {
		t.Errorf("first sync: %d new", first)
	}
	if second := syncCatalog(t, client).NewBuilds; second != 0 {
		t.Errorf("second sync: %d new", second)
	}
}

func TestSyncDropsFeedsAndAppsThatLeaveTheBucket(t *testing.T) {
	client := tests.New(t)
	disk := storage.Use("public")
	publishFeed(t, client, "com.example.myapp", models.IOSSimulator, item("1", "MyApp.app.zip"))
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.ipa"))
	syncCatalog(t, client)

	if err := disk.Delete(client.Context(), "com.example.myapp/"+models.IOSDevice.Filename()); err != nil {
		t.Fatal(err)
	}
	syncCatalog(t, client)
	client.AssertDatabaseCount("app_feeds", 1)

	if err := disk.DeleteDirectory(client.Context(), "com.example.myapp"); err != nil {
		t.Fatal(err)
	}
	syncCatalog(t, client)
	client.AssertDatabaseCount("apps", 0)
}

func TestSyncReadsTheAppJSONSidecarAndIcon(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.ipa"))
	publish(t, client, "com.example.myapp/app.json", `{"name": "My Fancy App", "bundleId": "com.example.myapp", "description": "Internal builds"}`)
	publish(t, client, "com.example.myapp/icon.png", "png")

	syncCatalog(t, client)

	client.AssertDatabaseHas("apps", db.Values{
		"name":        "My Fancy App",
		"bundle_id":   "com.example.myapp",
		"description": "Internal builds",
		"icon_path":   "com.example.myapp/icon.png",
	})
}

func TestSyncLeavesAdminEditedFieldsAlone(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.ipa"))
	publish(t, client, "com.example.myapp/app.json", `{"name": "From CI"}`)
	syncCatalog(t, client)
	client.AssertDatabaseHas("apps", db.Values{"name": "From CI"})

	app := soleApp(t, client)
	err := model.Update(client.Context(), &app, db.Values{"name": "Renamed by admin", "overrides": &db.JSON[[]string]{V: []string{"name"}}})
	if err != nil {
		t.Fatal(err)
	}
	syncCatalog(t, client)

	client.AssertDatabaseHas("apps", db.Values{"name": "Renamed by admin"})
}

func TestSyncRecordsAParseErrorWithoutFailingTheRest(t *testing.T) {
	client := tests.New(t)
	publish(t, client, "com.example.broken/"+models.IOSDevice.Filename(), "<rss><channel><item>")
	publishFeed(t, client, "com.example.fine", models.IOSDevice, item("1", "Fine.ipa"))

	syncCatalog(t, client)

	broken, err := model.Query[models.AppFeed]().
		WhereIn("app_id", model.Query[models.App]().WhereEq("slug", "com.example.broken").Select("id")).
		Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if broken.SyncError == nil {
		t.Error("expected a sync error on the broken feed")
	}
	client.AssertDatabaseCount("builds", 1)
}

func TestSyncPublishesAnIndexInTheMacClientsSchema(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSSimulator, item("1", "MyApp.zip"))
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.ipa"))
	publishFeed(t, client, "com.example.myapp", models.AndroidDevice, item("1", "MyApp.apk"))
	publish(t, client, "com.example.myapp/app.json", `{"bundle_id": "com.example.myapp"}`)

	syncCatalog(t, client)
	index := publishedIndex(t, client)

	if index.Version != 1 || len(index.Apps) != 2 {
		t.Fatalf("version %d, %d entries; want one entry per platform", index.Version, len(index.Apps))
	}
	if !strings.HasSuffix(index.DeviceEnrollmentURL, "/devices/enroll") {
		t.Errorf("enrollment URL: %q", index.DeviceEnrollmentURL)
	}

	ios := entryFor(index, models.IOS, "com.example.myapp")
	android := entryFor(index, models.Android, "com.example.myapp")
	if ios.ID != "com.example.myapp" || !strings.HasSuffix(*ios.AppcastURL, "/appcast.xml") || !strings.HasSuffix(*ios.DeviceAppcastURL, "/appcast-device.xml") {
		t.Errorf("iOS entry: %+v", ios)
	}
	if android.AppcastURL != nil || !strings.HasSuffix(*android.DeviceAppcastURL, "/appcast-android.xml") {
		t.Errorf("Android entry should have only a device feed: %+v", android)
	}
}

func TestIndexCarriesEachPlatformsRealBundleIdentifier(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "bubble-popper", models.IOSDevice, itemWithBundle("ios-42", "42", "com.example.bubblepopper", "Bubble.ipa"))
	publishFeed(t, client, "bubble-popper", models.AndroidDevice, itemWithBundle("android-42", "42", "com.example.bubblepopper.android", "Bubble.apk"))

	syncCatalog(t, client)
	index := publishedIndex(t, client)

	if id := entryFor(index, models.IOS, "bubble-popper").ID; id != "com.example.bubblepopper" {
		t.Errorf("iOS id: %q", id)
	}
	if id := entryFor(index, models.Android, "bubble-popper").ID; id != "com.example.bubblepopper.android" {
		t.Errorf("Android id: %q", id)
	}
}

func TestIndexPrefersTheNewestBuildsBundleIdentifier(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "bubble-popper", models.IOSDevice,
		itemWithBundle("old", "1", "com.example.old", "Old.ipa"),
		itemWithBundle("new", "99", "com.example.renamed", "New.ipa"))

	syncCatalog(t, client)

	if id := publishedIndex(t, client).Apps[0].ID; id != "com.example.renamed" {
		t.Errorf("got %q", id)
	}
}

func TestIndexFallsBackToTheSidecarBundleIDThenTheSlug(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "no-bundle-id", models.IOSDevice, item("1", "App.ipa"))
	publish(t, client, "no-bundle-id/app.json", `{"bundleId": "com.example.fromsidecar"}`)
	publishFeed(t, client, "nothing-at-all", models.IOSDevice, item("1", "App.ipa"))

	syncCatalog(t, client)
	index := publishedIndex(t, client)

	if id := entryFor(index, models.IOS, "no-bundle-id").ID; id != "com.example.fromsidecar" {
		t.Errorf("sidecar: %q", id)
	}
	if id := entryFor(index, models.IOS, "nothing-at-all").ID; id != "nothing-at-all" {
		t.Errorf("slug: %q", id)
	}
}

func TestIndexEntriesAreUniqueByPlatformAndID(t *testing.T) {
	client := tests.New(t)
	for _, slug := range []string{"alpha", "beta"} {
		publishFeed(t, client, slug, models.IOSSimulator, item("1", "A.zip"))
		publishFeed(t, client, slug, models.IOSDevice, item("1", "A.ipa"))
		publishFeed(t, client, slug, models.AndroidDevice, item("1", "A.apk"))
		publishFeed(t, client, slug, models.AndroidEmulator, item("1", "A.apk"))
	}

	syncCatalog(t, client)
	index := publishedIndex(t, client)

	keys := map[string]bool{}
	for _, entry := range index.Apps {
		keys[string(entry.Platform)+"/"+entry.ID] = true
	}
	if len(index.Apps) != 4 || len(keys) != 4 {
		t.Errorf("%d entries, %d unique keys", len(index.Apps), len(keys))
	}
}

func TestIndexLeavesOutPlatformsAndFeedsNoClientCanInstall(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "ios-only", models.IOSDevice, item("1", "MyApp.ipa"))
	publishFeed(t, client, "bundle-only", models.AndroidBundle, item("1", "MyApp.aab"))

	syncCatalog(t, client)
	index := publishedIndex(t, client)

	if len(index.Apps) != 1 || index.Apps[0].Slug != "ios-only" || index.Apps[0].Platform != models.IOS {
		t.Errorf("got %+v", index.Apps)
	}
}

func TestIndexLeavesOutHiddenApps(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.ipa"))
	syncCatalog(t, client)

	app := soleApp(t, client)
	if err := model.Update(client.Context(), &app, db.Values{"is_hidden": true}); err != nil {
		t.Fatal(err)
	}
	syncCatalog(t, client)

	if apps := publishedIndex(t, client).Apps; len(apps) != 0 {
		t.Errorf("got %+v", apps)
	}
}

func TestSyncRejectsAnEnclosureThatContradictsItsFeed(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.apk"), item("2", "MyApp.ipa"))

	syncCatalog(t, client)

	feed := soleApp(t, client).Feeds[0]
	if got := versionsInFeedOrder(t, client); !slices.Equal(got, []string{"2"}) {
		t.Errorf("builds: %v", got)
	}
	if feed.ItemErrors == nil {
		t.Fatal("expected item errors on the feed")
	}
	if feed.BuildCount != 1 || len(feed.ItemErrors.V) != 1 || feed.ItemErrors.V[0].Version != "1" ||
		!strings.Contains(feed.ItemErrors.V[0].Reason, "appcast-device.xml") {
		t.Errorf("feed: count %d, errors %+v", feed.BuildCount, feed.ItemErrors.V)
	}
}

func TestSyncAcceptsAPlainZipInTheSimulatorFeed(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSSimulator, item("1", "MyApp.zip"))

	syncCatalog(t, client)

	client.AssertDatabaseHas("builds", db.Values{"artifact_type": models.AppZip})
	if errors := soleApp(t, client).Feeds[0].ItemErrors; errors != nil {
		t.Errorf("item errors: %+v", errors.V)
	}
}

func TestBuildsSortByNumericVersionWithNonNumericLast(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSDevice,
		item("9", "MyApp-9.ipa"), item("nightly", "MyApp-n.ipa"), item("10", "MyApp-10.ipa"), item("2", "MyApp-2.ipa"))

	syncCatalog(t, client)

	if got := versionsInFeedOrder(t, client); !slices.Equal(got, []string{"10", "9", "2", "nightly"}) {
		t.Errorf("got %v", got)
	}
}

func TestSyncNotifiesWatchersOfANewBuild(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	enablePush(t, client)
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp-1.ipa"))
	syncCatalog(t, client)

	watcher := client.Create(factories.User)
	bystander := client.Create(factories.User)
	app := soleApp(t, client)
	subscribe(t, client, watcher, "https://push.example.com/watcher")
	subscribe(t, client, bystander, "https://push.example.com/bystander")
	watch(t, client, watcher, app)

	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("2", "MyApp-2.ipa"), item("1", "MyApp-1.ipa"))
	syncCatalog(t, client)

	queued.AssertPushedTimes[actions.SendPush](1)
	queued.AssertPushed(func(job queuetest.Job[actions.SendPush]) bool {
		return strings.Contains(job.Job.Message.Body, "1.0.2 (2)") &&
			strings.HasSuffix(job.Job.Message.URL, "/apps/com.example.myapp")
	})
}

func TestSyncDoesNotNotifyAnyoneNotWatching(t *testing.T) {
	client := tests.New(t)
	queued := queuetest.New(client)
	enablePush(t, client)
	subscribe(t, client, client.Create(factories.User), "https://push.example.com/someone")

	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp-1.ipa"))
	syncCatalog(t, client)

	queued.AssertNotPushed[actions.SendPush]()
}

func TestTheIndexIsAlsoWrittenUnderItsOldName(t *testing.T) {
	client := tests.New(t)
	publishFeed(t, client, "com.example.myapp", models.IOSDevice, item("1", "MyApp.ipa"))

	syncCatalog(t, client)

	current, err := storage.Use("public").Get(client.Context(), "sparkly-index.json")
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := storage.Use("public").Get(client.Context(), "sparkley-index.json")
	if err != nil {
		t.Fatalf("clients from before the rename find no index: %v", err)
	}
	if string(current) != string(legacy) {
		t.Error("the two index files differ")
	}
}
