package models

import (
	"go.laravel.com/model"
	"slices"
	"time"

	"go.laravel.com/db"
)

// App is one app published to the build disk: one row per bucket prefix.
type App struct {
	model.Model

	ID           int64              `json:"id"`
	Slug         string             `json:"slug"`
	Name         string             `json:"name"`
	BundleID     *string            `json:"bundle_id"`
	Description  *string            `json:"description"`
	IconPath     *string            `json:"icon_path"`
	IsHidden     bool               `json:"is_hidden" db:",default"`
	Overrides    *db.JSON[[]string] `json:"overrides"`
	LastSyncedAt *time.Time         `json:"last_synced_at"`
	SyncError    *string            `json:"sync_error"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`

	Feeds         []AppFeed  `json:"feeds,omitzero" model:"has_many"`
	Builds        []Build    `json:"builds,omitzero" model:"has_many"`
	LatestBuildAt *time.Time `json:"latest_build_at,omitzero" model:"max=builds.published_at"`
}

func (App) RouteKeyName() string { return "slug" }

// IsOverridden reports whether an admin has taken a field over by hand, which
// freezes it against the app.json sidecar on the build disk...
func (a App) IsOverridden(field string) bool {
	return a.Overrides != nil && slices.Contains(a.Overrides.V, field)
}

// StoragePrefix is the object key prefix the app's files live under.
func (a App) StoragePrefix(bucketPrefix string) string {
	if bucketPrefix == "" {
		return a.Slug
	}

	return bucketPrefix + "/" + a.Slug
}

func (a App) Platforms() []Platform {
	var platforms []Platform
	for _, feed := range a.Feeds {
		if !slices.Contains(platforms, feed.Platform) {
			platforms = append(platforms, feed.Platform)
		}
	}

	return platforms
}

func (a App) BuildCount() int64 {
	var total int64
	for _, feed := range a.Feeds {
		total += feed.BuildCount
	}

	return total
}
