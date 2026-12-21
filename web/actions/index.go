package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"path"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/urls"

	"app/models"
	"app/services"
)

// Index is sparkly-index.json, in the schema SPEC.md "Generated index" fixes.
type Index struct {
	Version             int          `json:"version"`
	Title               string       `json:"title"`
	DeviceEnrollmentURL string       `json:"deviceEnrollmentURL,omitempty"`
	Apps                []IndexEntry `json:"apps"`
}

// IndexEntry is one app on one platform. ID is the platform's real bundle
// identifier, so ID alone isn't unique: clients key on (platform, id).
type IndexEntry struct {
	ID               string          `json:"id"`
	Slug             string          `json:"slug"`
	Name             string          `json:"name"`
	Icon             *string         `json:"icon,omitempty"`
	Platform         models.Platform `json:"platform"`
	AppcastURL       *string         `json:"appcastURL,omitempty"`
	DeviceAppcastURL *string         `json:"deviceAppcastURL,omitempty"`
}

// platformFeeds pairs each platform's desktop feed (appcastURL) with its
// hardware feed (deviceAppcastURL). The app-bundle feed has no slot: no client
// can install it...
var platformFeeds = []struct {
	platform models.Platform
	desktop  models.FeedKind
	device   models.FeedKind
}{
	{models.IOS, models.IOSSimulator, models.IOSDevice},
	{models.Android, models.AndroidEmulator, models.AndroidDevice},
}

// PublishIndex rebuilds the index and writes it to the build disk.
func PublishIndex(ctx context.Context) (Index, error) {
	index, err := BuildIndex(ctx)
	if err != nil {
		return index, err
	}

	settings := services.From(ctx).Builds
	if !settings.PublishIndex {
		return index, nil
	}

	body, err := json.MarshalIndent(index, "", "    ")
	if err != nil {
		return index, err
	}

	keys := []string{settings.IndexKey}
	// Clients from before the rename look for the old name beside it.
	if path.Base(settings.IndexKey) == "sparkly-index.json" {
		keys = append(keys, path.Join(path.Dir(settings.IndexKey), "sparkley-index.json"))
	}

	for _, key := range keys {
		if err := storage.Use(settings.Disk).Put(ctx, key, body); err != nil {
			return index, fmt.Errorf("writing %s: %w", key, err)
		}
	}

	return index, nil
}

// BuildIndex lists every visible app, one entry per platform it publishes for.
// Every URL in it must outlive the request, so they are public URLs, never
// pre-signed ones.
func BuildIndex(ctx context.Context) (Index, error) {
	settings := services.From(ctx).Builds

	apps, err := model.Query[models.App]().
		WhereEq("is_hidden", false).
		With("feeds").
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return Index{}, err
	}

	index := Index{Version: 1, Title: settings.IndexTitle, Apps: []IndexEntry{}}
	if enroll, err := urls.Route(ctx, "devices.enroll"); err == nil {
		index.DeviceEnrollmentURL = enroll
	}

	for _, app := range apps {
		var icon *string
		if app.IconPath != nil {
			icon = PublicURL(ctx, *app.IconPath)
		}

		for _, pair := range platformFeeds {
			desktop := feedOf(app, pair.desktop)
			device := feedOf(app, pair.device)
			if desktop == nil && device == nil {
				continue
			}

			id, err := bundleIdentifier(ctx, app, pair.platform)
			if err != nil {
				return Index{}, err
			}

			entry := IndexEntry{ID: id, Slug: app.Slug, Name: app.Name, Icon: icon, Platform: pair.platform}
			if desktop != nil {
				entry.AppcastURL = PublicURL(ctx, desktop.StorageKey(app, settings.Prefix))
			}
			if device != nil {
				entry.DeviceAppcastURL = PublicURL(ctx, device.StorageKey(app, settings.Prefix))
			}
			if entry.AppcastURL == nil && entry.DeviceAppcastURL == nil {
				slog.WarnContext(ctx, "The build disk has no public URLs, so the index can't point at feeds. Set AWS_URL.", "slug", app.Slug)
				continue
			}

			index.Apps = append(index.Apps, entry)
		}
	}

	return index, nil
}

func feedOf(app models.App, kind models.FeedKind) *models.AppFeed {
	for i := range app.Feeds {
		if app.Feeds[i].Kind == kind {
			return &app.Feeds[i]
		}
	}

	return nil
}

// bundleIdentifier is what the Mac client launches a platform's builds by
// (simctl, devicectl, adb), so it must be the real identifier for that
// platform: the newest build's sparkle:bundleIdentifier, then the app.json
// sidecar. The slug is a last resort that launches nothing...
func bundleIdentifier(ctx context.Context, app models.App, platform models.Platform) (string, error) {
	feedIDs := model.Query[models.AppFeed]().
		WhereEq("app_id", app.ID).
		WhereEq("platform", platform).
		Select("id")

	ids, err := models.InFeedOrder(model.Query[models.Build]().
		WhereIn("app_feed_id", feedIDs).
		WhereNotNull("bundle_id")).
		Limit(1).
		Pluck[string](ctx, "bundle_id")
	if err != nil {
		return "", err
	}

	if len(ids) > 0 && ids[0] != "" {
		return ids[0], nil
	}
	if app.BundleID != nil && *app.BundleID != "" {
		return *app.BundleID, nil
	}

	slog.WarnContext(ctx, "No bundle identifier for an indexed app; launching it will fail.", "slug", app.Slug, "platform", platform)

	return app.Slug, nil
}
