package actions

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/storage"

	"app/models"
	"app/services"
)

// EnclosureKey resolves an enclosure to an object on the build disk, so it can
// be served with a pre-signed URL. Relative enclosures are relative to the
// app's own prefix; an absolute one resolves when it points into the bucket.
// Anything else is passed through as published and gets no key...
func EnclosureKey(ctx context.Context, enclosure, appPrefix string) *string {
	u, err := url.Parse(enclosure)
	if err != nil {
		return nil
	}

	if u.Scheme == "" {
		key := appPrefix + "/" + strings.TrimLeft(enclosure, "/")
		return &key
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return nil
	}

	if base, err := storage.Use(services.From(ctx).Builds.Disk).URL(ctx, appPrefix); err == nil {
		if rest, ok := strings.CutPrefix(enclosure, base+"/"); ok {
			key := appPrefix + "/" + rest
			return &key
		}
	}

	// Custom domains and CDNs we have no configuration for still carry the
	// prefix in their path...
	trimmed := strings.TrimLeft(u.Path, "/")
	if i := strings.Index(trimmed, appPrefix+"/"); i >= 0 {
		key := trimmed[i:]
		return &key
	}

	return nil
}

// ArtifactURL is where a device downloads a build: a pre-signed URL when the
// build is on our disk, so the artifact never passes through the app.
func ArtifactURL(ctx context.Context, build models.Build) string {
	if build.EnclosureKey == nil {
		return build.EnclosureURL
	}

	settings := services.From(ctx).Builds
	signed, err := storage.Use(settings.Disk).TemporaryURL(ctx, *build.EnclosureKey, settings.ArtifactTTL)
	if err != nil {
		slog.WarnContext(ctx, "Sparkly could not sign a build URL.", "key", *build.EnclosureKey, "error", err)
		return build.EnclosureURL
	}

	return signed
}

// IconURL is the app icon's public URL, or a temporary one on a private disk.
func IconURL(ctx context.Context, app models.App) *string {
	if app.IconPath == nil {
		return nil
	}

	if public := PublicURL(ctx, *app.IconPath); public != nil {
		return public
	}

	disk := storage.Use(services.From(ctx).Builds.Disk)
	signed, err := disk.TemporaryURL(ctx, *app.IconPath, time.Hour)
	if err != nil {
		return nil
	}

	return &signed
}

// PublicURL is a key's lasting public URL, or nil when the disk has none.
func PublicURL(ctx context.Context, key string) *string {
	public, err := storage.Use(services.From(ctx).Builds.Disk).URL(ctx, key)
	if err != nil {
		return nil
	}

	return &public
}

func isNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
}
