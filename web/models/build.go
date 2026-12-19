package models

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// Build is a single <item> from an appcast.
type Build struct {
	model.Model

	ID               int64                    `json:"id"`
	AppFeedID        int64                    `json:"app_feed_id"`
	AppID            int64                    `json:"app_id"`
	Fingerprint      string                   `json:"fingerprint"`
	Title            *string                  `json:"title"`
	Version          string                   `json:"version"`
	VersionSort      *int64                   `json:"version_sort"`
	ShortVersion     *string                  `json:"short_version"`
	Channel          *string                  `json:"channel"`
	BundleID         *string                  `json:"bundle_id"`
	MinimumOSVersion *string                  `json:"minimum_os_version" db:"minimum_os_version"`
	ReleaseNotes     *string                  `json:"release_notes"`
	ReleaseNotesURL  *string                  `json:"release_notes_url" db:"release_notes_url"`
	PublishedAt      *time.Time               `json:"published_at"`
	EnclosureURL     string                   `json:"enclosure_url" db:"enclosure_url"`
	EnclosureKey     *string                  `json:"enclosure_key"`
	EnclosureLength  *int64                   `json:"enclosure_length"`
	ArtifactType     ArtifactType             `json:"artifact_type"`
	EdSignature      *string                  `json:"ed_signature"`
	Raw              *db.JSON[map[string]any] `json:"raw"`
	FirstSeenAt      *time.Time               `json:"first_seen_at"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`

	Feed *AppFeed `json:"feed,omitzero" model:"belongs_to,foreign_key=app_feed_id"`
	App  *App     `json:"app,omitzero" model:"belongs_to"`
}

type ArtifactType string

const (
	AppZip ArtifactType = "app_zip"
	IPA    ArtifactType = "ipa"
	APK    ArtifactType = "apk"
	AAB    ArtifactType = "aab"
)

// ArtifactFromPath is the artifact an enclosure URL or key declares by its
// extension. No match means "unstated", which is not the same as wrong...
func ArtifactFromPath(raw string) (ArtifactType, bool) {
	p := raw
	if u, err := url.Parse(raw); err == nil && u.Path != "" {
		p = u.Path
	}
	p = strings.ToLower(p)

	switch {
	case strings.HasSuffix(p, ".zip"):
		return AppZip, true
	case strings.HasSuffix(p, ".ipa"):
		return IPA, true
	case strings.HasSuffix(p, ".apk"):
		return APK, true
	case strings.HasSuffix(p, ".aab"):
		return AAB, true
	}

	return "", false
}

// IsOverTheAir reports whether a device can install the artifact by itself.
func (t ArtifactType) IsOverTheAir() bool {
	return t == IPA || t == APK
}

func (t ArtifactType) ContentType() string {
	switch t {
	case AppZip:
		return "application/zip"
	case APK:
		return "application/vnd.android.package-archive"
	default:
		return "application/octet-stream"
	}
}

// DisplayVersion reads like "1.2.3 (456)".
func (b Build) DisplayVersion() string {
	if b.ShortVersion == nil {
		return b.Version
	}

	return fmt.Sprintf("%s (%s)", *b.ShortVersion, b.Version)
}

// IsInstallable reports whether a tester can install the build straight from
// their device. Needs Feed loaded.
func (b Build) IsInstallable() bool {
	return b.Feed != nil && b.Feed.Variant == DeviceVariant && b.ArtifactType.IsOverTheAir()
}

// InFeedOrder is the order the spec fixes: sparkle:version numerically
// descending, pubDate breaking ties, versionless items last...
func InFeedOrder(q *model.Builder[Build]) *model.Builder[Build] {
	return q.OrderByRaw("version_sort is null").
		OrderByDesc("version_sort").
		OrderByDesc("published_at").
		OrderByDesc("id")
}
