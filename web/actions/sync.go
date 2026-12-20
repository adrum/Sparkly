package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/url"
	"path"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/appcast"
	"app/models"
	"app/services"
)

type SyncOptions struct {
	// Slug syncs one app instead of discovering every app on the disk.
	Slug    string
	Publish bool
	Notify  bool
}

type SyncResult struct {
	Apps      int
	NewBuilds int
	Errors    map[string]string
}

// SyncCatalog scans the build disk, mirrors every appcast into the database,
// republishes the index and tells watchers about builds it hasn't seen before.
// One app failing is recorded on that app and doesn't stop the others.
func SyncCatalog(ctx context.Context, options SyncOptions) (SyncResult, error) {
	result := SyncResult{Errors: map[string]string{}}

	apps, err := appsToSync(ctx, options.Slug)
	if err != nil {
		return result, err
	}

	var newBuilds []models.Build
	for i := range apps {
		app := &apps[i]

		found, err := SyncApp(ctx, app)
		if err != nil {
			slog.ErrorContext(ctx, "Sparkly could not sync an app.", "slug", app.Slug, "error", err)
			result.Errors[app.Slug] = err.Error()
			recordAppError(ctx, app, err)
			continue
		}
		newBuilds = append(newBuilds, found...)
	}

	result.Apps = len(apps)
	result.NewBuilds = len(newBuilds)

	if options.Publish && services.From(ctx).Builds.PublishIndex {
		if _, err := PublishIndex(ctx); err != nil {
			return result, fmt.Errorf("publishing the index: %w", err)
		}
	}

	if options.Notify && len(newBuilds) > 0 {
		if err := NotifyWatchers(ctx, newBuilds); err != nil {
			return result, fmt.Errorf("notifying watchers: %w", err)
		}
	}

	return result, nil
}

func appsToSync(ctx context.Context, slug string) ([]models.App, error) {
	if slug != "" {
		return model.Query[models.App]().WhereEq("slug", slug).Get(ctx)
	}

	return discoverApps(ctx)
}

// discoverApps finds every prefix holding at least one appcast. An app whose
// prefix is gone is deleted rather than hidden: the disk is the source of
// truth, and install history keeps its own copy of the slug and version...
func discoverApps(ctx context.Context) ([]models.App, error) {
	settings := services.From(ctx).Builds
	disk := storage.Use(settings.Disk)

	slugs := []string{}
	waited := time.Now()
	for directory, err := range disk.Directories(ctx, settings.Prefix) {
		logIfSlow(ctx, "list", settings.Prefix, time.Since(waited))
		if err != nil {
			return nil, fmt.Errorf("listing the build disk: %w", err)
		}

		hasFeed, err := hasAppcast(ctx, disk, directory)
		if err != nil {
			return nil, err
		}
		if !hasFeed {
			continue
		}

		slug := path.Base(directory)
		slugs = append(slugs, slug)

		if _, _, err := model.FirstOrCreate[models.App](ctx, db.Values{"slug": slug}, db.Values{"name": slug}); err != nil {
			return nil, fmt.Errorf("recording %s: %w", slug, err)
		}
		waited = time.Now()
	}

	gone := model.Query[models.App]()
	if len(slugs) > 0 {
		gone = gone.WhereNotIn("slug", slugs)
	}
	if _, err := gone.Delete(ctx); err != nil {
		return nil, fmt.Errorf("removing apps that left the disk: %w", err)
	}

	if len(slugs) == 0 {
		return nil, nil
	}

	return model.Query[models.App]().WhereIn("slug", slugs).OrderBy("slug").Get(ctx)
}

func hasAppcast(ctx context.Context, disk *storage.Disk, directory string) (bool, error) {
	for _, kind := range models.FeedKinds {
		exists, err := timed(ctx, "exists", directory+"/"+kind.Filename(), func() (bool, error) {
			return disk.Exists(ctx, directory+"/"+kind.Filename())
		})
		if err != nil {
			return false, err
		}
		if exists {
			return true, nil
		}
	}

	return false, nil
}

// SyncApp mirrors one app's sidecar, icon and feeds, and returns the builds it
// hasn't seen before. A feed that fails to parse is recorded on the feed.
func SyncApp(ctx context.Context, app *models.App) ([]models.Build, error) {
	settings := services.From(ctx).Builds
	disk := storage.Use(settings.Disk)
	prefix := app.StoragePrefix(settings.Prefix)

	if err := syncMetadata(ctx, disk, app, prefix); err != nil {
		return nil, err
	}

	var newBuilds []models.Build
	for _, kind := range models.FeedKinds {
		key := prefix + "/" + kind.Filename()

		contents, err := timed(ctx, "get", key, func() ([]byte, error) { return disk.Get(ctx, key) })
		if isNotExist(err) {
			if _, err := model.Query[models.AppFeed]().WhereEq("app_id", app.ID).WhereEq("kind", kind).Delete(ctx); err != nil {
				return nil, err
			}
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", key, err)
		}

		found, err := syncFeed(ctx, app, kind, contents)
		if err != nil {
			return nil, err
		}
		newBuilds = append(newBuilds, found...)
	}

	now := date.Now(ctx)
	app.LastSyncedAt = &now
	app.SyncError = nil
	if err := model.Save(ctx, app); err != nil {
		return nil, err
	}

	return newBuilds, nil
}

// syncMetadata reads the optional app.json sidecar and finds the icon. The
// sidecar only fills fields it declares and an admin hasn't edited by hand...
func syncMetadata(ctx context.Context, disk *storage.Disk, app *models.App, prefix string) error {
	sidecar, err := timed(ctx, "get", prefix+"/app.json", func() ([]byte, error) { return disk.Get(ctx, prefix+"/app.json") })
	if err != nil && !isNotExist(err) {
		return fmt.Errorf("reading app.json: %w", err)
	}

	if err == nil {
		var metadata map[string]any
		if json.Unmarshal(sidecar, &metadata) == nil {
			applySidecar(app, metadata)
		}
	}

	if app.IconPath == nil || !exists(ctx, disk, *app.IconPath) {
		app.IconPath = findIcon(ctx, disk, prefix)
	}

	if app.Name == "" {
		app.Name = app.Slug
	}

	return nil
}

func applySidecar(app *models.App, metadata map[string]any) {
	text := func(keys ...string) *string {
		for _, key := range keys {
			if value, ok := metadata[key].(string); ok && value != "" {
				return &value
			}
		}

		return nil
	}

	if value := text("name"); value != nil && !app.IsOverridden("name") {
		app.Name = *value
	}
	if value := text("bundle_id", "bundleId"); value != nil && !app.IsOverridden("bundle_id") {
		app.BundleID = value
	}
	if value := text("description"); value != nil && !app.IsOverridden("description") {
		app.Description = value
	}
}

func findIcon(ctx context.Context, disk *storage.Disk, prefix string) *string {
	for _, candidate := range []string{"icon.png", "icon@2x.png", "icon.webp"} {
		key := prefix + "/" + candidate
		if exists(ctx, disk, key) {
			return &key
		}
	}

	return nil
}

func exists(ctx context.Context, disk *storage.Disk, key string) bool {
	found, err := timed(ctx, "exists", key, func() (bool, error) { return disk.Exists(ctx, key) })

	return err == nil && found
}

func syncFeed(ctx context.Context, app *models.App, kind models.FeedKind, contents []byte) ([]models.Build, error) {
	feed, _, err := model.FirstOrCreate[models.AppFeed](ctx,
		db.Values{"app_id": app.ID, "kind": kind},
		db.Values{"platform": kind.Platform(), "variant": kind.Variant()},
	)
	if err != nil {
		return nil, err
	}

	checksum := sha256Hex(contents)
	now := date.Now(ctx)

	// An unchanged feed skips the parse, but still records that we looked...
	if feed.Checksum != nil && *feed.Checksum == checksum && feed.SyncError == nil {
		feed.LastSyncedAt = &now
		return nil, model.Save(ctx, &feed)
	}

	parsed, err := appcast.Parse(contents, kind)
	if err != nil {
		message := err.Error()
		feed.SyncError = &message
		feed.LastSyncedAt = &now
		slog.WarnContext(ctx, "Sparkly could not parse an appcast.", "slug", app.Slug, "feed", kind.Filename(), "error", err)

		return nil, model.Save(ctx, &feed)
	}

	accepted, itemErrors := acceptItems(parsed.Items, kind)

	feed.Platform = kind.Platform()
	feed.Variant = kind.Variant()
	feed.Title = parsed.Title
	feed.Checksum = &checksum
	feed.BuildCount = int64(len(accepted))
	feed.ItemErrors = nil
	if len(itemErrors) > 0 {
		feed.ItemErrors = &db.JSON[[]models.ItemError]{V: itemErrors}
	}
	feed.SyncError = nil
	feed.LastSyncedAt = &now
	if err := model.Save(ctx, &feed); err != nil {
		return nil, err
	}

	return syncBuilds(ctx, app, feed, accepted)
}

// acceptItems leaves out items whose enclosure declares the wrong artifact for
// the feed. The feed decides the variant, so a mismatch is a publishing mistake,
// reported per item rather than imported as the wrong kind of build.
func acceptItems(items []appcast.Item, kind models.FeedKind) ([]appcast.Item, []models.ItemError) {
	var accepted []appcast.Item
	var rejected []models.ItemError

	for _, item := range items {
		if item.DeclaredArtifact && item.Artifact != kind.ExpectedArtifact() {
			rejected = append(rejected, models.ItemError{
				Version: item.Version,
				Reason: fmt.Sprintf("%s does not belong in %s, which accepts %s.",
					enclosureName(item.EnclosureURL), kind.Filename(), strings.Join(kind.AllowedExtensions(), " or ")),
			})
			continue
		}
		accepted = append(accepted, item)
	}

	return accepted, rejected
}

func syncBuilds(ctx context.Context, app *models.App, feed models.AppFeed, items []appcast.Item) ([]models.Build, error) {
	prefix := app.StoragePrefix(services.From(ctx).Builds.Prefix)
	var newBuilds []models.Build

	err := db.Transaction(ctx, func(ctx context.Context) error {
		seen := []string{}

		for _, item := range items {
			fingerprint := item.Fingerprint()
			seen = append(seen, fingerprint)

			build, err := model.Query[models.Build]().
				WhereEq("app_feed_id", feed.ID).
				WhereEq("fingerprint", fingerprint).
				First(ctx)
			isNew := db.IsNotFound(err)
			if err != nil && !isNew {
				return err
			}

			fillBuild(ctx, &build, item, prefix)
			build.AppFeedID = feed.ID
			build.AppID = app.ID
			build.Fingerprint = fingerprint

			if !isNew {
				if err := model.Save(ctx, &build); err != nil {
					return err
				}
				continue
			}

			now := date.Now(ctx)
			build.FirstSeenAt = &now
			if err := model.Create(ctx, &build); err != nil {
				return err
			}
			newBuilds = append(newBuilds, build)
		}

		// Builds that fell out of the feed go, so the catalog shows what the
		// appcast offers today...
		_, err := model.Query[models.Build]().
			WhereEq("app_feed_id", feed.ID).
			WhereNotIn("fingerprint", seen).
			Delete(ctx)

		return err
	})

	return newBuilds, err
}

func fillBuild(ctx context.Context, build *models.Build, item appcast.Item, prefix string) {
	build.Title = item.Title
	build.Version = item.Version
	build.VersionSort = item.VersionSort()
	build.ShortVersion = item.ShortVersion
	build.Channel = item.Channel
	build.BundleID = item.BundleID
	build.MinimumOSVersion = item.MinimumOSVersion
	build.ReleaseNotes = item.ReleaseNotes
	build.ReleaseNotesURL = item.ReleaseNotesURL
	build.PublishedAt = item.PublishedAt
	build.EnclosureURL = item.EnclosureURL
	build.EnclosureKey = EnclosureKey(ctx, item.EnclosureURL, prefix)
	build.EnclosureLength = item.EnclosureLength
	build.ArtifactType = item.Artifact
	build.EdSignature = item.EdSignature
	build.Raw = &db.JSON[map[string]any]{V: item.Raw}
}

func recordAppError(ctx context.Context, app *models.App, cause error) {
	message := cause.Error()
	now := date.Now(ctx)

	if err := model.Update(ctx, app, db.Values{"sync_error": message, "last_synced_at": now}); err != nil {
		slog.ErrorContext(ctx, "Sparkly could not record a sync error.", "slug", app.Slug, "error", err)
	}
}

func enclosureName(enclosure string) string {
	if u, err := url.Parse(enclosure); err == nil && u.Path != "" {
		return path.Base(u.Path)
	}

	return path.Base(enclosure)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:])
}

// SyncCatalogJob runs a sync on the queue: a bucket with many apps takes
// longer than a request should.
type SyncCatalogJob struct {
	Slug string
}

func (j SyncCatalogJob) Handle(ctx context.Context) error {
	result, err := SyncCatalog(ctx, SyncOptions{Slug: j.Slug, Publish: true, Notify: true})
	if err != nil {
		return err
	}

	for slug, problem := range result.Errors {
		slog.WarnContext(ctx, "Sparkly could not sync an app.", "slug", slug, "error", problem)
	}

	return nil
}

// slowStorageCall is how long one call to the build disk may take before the
// sync logs it as a warning. A healthy call takes a few milliseconds.
const slowStorageCall = 2 * time.Second

// timed runs one call to the build disk and logs how long it took: at debug
// level always, and as a warning when it's slow, to find calls that stall.
func timed[T any](ctx context.Context, operation, key string, call func() (T, error)) (T, error) {
	started := time.Now()
	value, err := call()
	logIfSlow(ctx, operation, key, time.Since(started))

	return value, err
}

func logIfSlow(ctx context.Context, operation, key string, took time.Duration) {
	level := slog.LevelDebug
	if took >= slowStorageCall {
		level = slog.LevelWarn
	}

	slog.Log(ctx, level, "Build disk call", "operation", operation, "key", key, "duration_ms", float64(took.Microseconds())/1000)
}
