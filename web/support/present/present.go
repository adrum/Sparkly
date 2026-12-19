// Package present shapes models into the props the pages read, keeping
// admin-only details (enclosure sources, owners) out of tester pages.
package present

import (
	"cmp"
	"context"
	"slices"
	"time"

	"app/actions"
	"app/models"
)

type App struct {
	ID            int64             `json:"id"`
	Slug          string            `json:"slug"`
	Name          string            `json:"name"`
	BundleID      *string           `json:"bundleId"`
	Description   *string           `json:"description"`
	IconURL       *string           `json:"iconUrl"`
	IsHidden      bool              `json:"isHidden"`
	Platforms     []models.Platform `json:"platforms"`
	BuildCount    int64             `json:"buildCount"`
	LatestBuildAt *string           `json:"latestBuildAt"`
	LastSyncedAt  *string           `json:"lastSyncedAt"`
	SyncError     *string           `json:"syncError"`
	Feeds         []Feed            `json:"feeds,omitempty"`
	IsWatched     bool              `json:"isWatched"`
}

type Feed struct {
	ID           int64              `json:"id"`
	Kind         models.FeedKind    `json:"kind"`
	Label        string             `json:"label"`
	Filename     string             `json:"filename"`
	Platform     models.Platform    `json:"platform"`
	Variant      models.Variant     `json:"variant"`
	Title        *string            `json:"title"`
	BuildCount   int64              `json:"buildCount"`
	LastSyncedAt *string            `json:"lastSyncedAt"`
	SyncError    *string            `json:"syncError"`
	ItemErrors   []models.ItemError `json:"itemErrors"`
	Builds       []Build            `json:"builds,omitempty"`
}

type Build struct {
	ID               int64               `json:"id"`
	Version          string              `json:"version"`
	ShortVersion     *string             `json:"shortVersion"`
	DisplayVersion   string              `json:"displayVersion"`
	Title            *string             `json:"title"`
	Channel          *string             `json:"channel"`
	BundleID         *string             `json:"bundleId"`
	MinimumOSVersion *string             `json:"minimumOsVersion"`
	ReleaseNotes     *string             `json:"releaseNotes"`
	ReleaseNotesURL  *string             `json:"releaseNotesUrl"`
	PublishedAt      *string             `json:"publishedAt"`
	FirstSeenAt      *string             `json:"firstSeenAt"`
	SizeBytes        *int64              `json:"sizeBytes"`
	ArtifactType     models.ArtifactType `json:"artifactType"`
	Platform         models.Platform     `json:"platform"`
	Variant          models.Variant      `json:"variant"`
	FeedKind         models.FeedKind     `json:"feedKind"`
	FeedLabel        string              `json:"feedLabel"`
	IsInstallable    bool                `json:"isInstallable"`
	IsSigned         bool                `json:"isSigned"`
	EnclosureURL     *string             `json:"enclosureUrl"`
	EnclosureKey     *string             `json:"enclosureKey"`
}

type Device struct {
	ID                     int64           `json:"id"`
	Name                   string          `json:"name"`
	Platform               models.Platform `json:"platform"`
	UDID                   *string         `json:"udid"`
	Model                  *string         `json:"model"`
	OSVersion              *string         `json:"osVersion"`
	LastSeenAt             *string         `json:"lastSeenAt"`
	HasPushSubscription    bool            `json:"hasPushSubscription"`
	EnrolledAt             *string         `json:"enrolledAt"`
	AppleRegisteredAt      *string         `json:"appleRegisteredAt"`
	AppleRegistrationError *string         `json:"appleRegistrationError"`
	OwnerName              *string         `json:"ownerName"`
	OwnerEmail             *string         `json:"ownerEmail"`
}

type InstallEvent struct {
	ID           int64                `json:"id"`
	AppSlug      *string              `json:"appSlug"`
	AppName      *string              `json:"appName"`
	BuildVersion *string              `json:"buildVersion"`
	Status       models.InstallStatus `json:"status"`
	Source       string               `json:"source"`
	UserName     *string              `json:"userName"`
	DeviceName   *string              `json:"deviceName"`
	Error        *string              `json:"error"`
	CreatedAt    string               `json:"createdAt"`
}

// Detail says how much of an app a page gets.
type Detail struct {
	Feeds     bool
	Builds    bool
	Source    bool
	IsWatched bool
}

// AppOf presents an app with its feeds loaded, and their builds when Detail
// asks for them.
func AppOf(ctx context.Context, app models.App, detail Detail) App {
	presented := App{
		ID:            app.ID,
		Slug:          app.Slug,
		Name:          app.Name,
		BundleID:      app.BundleID,
		Description:   app.Description,
		IconURL:       actions.IconURL(ctx, app),
		IsHidden:      app.IsHidden,
		Platforms:     app.Platforms(),
		BuildCount:    app.BuildCount(),
		LatestBuildAt: timestamp(app.LatestBuildAt),
		LastSyncedAt:  timestamp(app.LastSyncedAt),
		SyncError:     app.SyncError,
		IsWatched:     detail.IsWatched,
	}
	if presented.Platforms == nil {
		presented.Platforms = []models.Platform{}
	}

	if detail.Feeds {
		feeds := slices.Clone(app.Feeds)
		slices.SortFunc(feeds, func(a, b models.AppFeed) int { return cmp.Compare(a.Kind, b.Kind) })

		for _, feed := range feeds {
			presented.Feeds = append(presented.Feeds, FeedOf(feed, detail))
		}
	}

	return presented
}

func FeedOf(feed models.AppFeed, detail Detail) Feed {
	presented := Feed{
		ID:           feed.ID,
		Kind:         feed.Kind,
		Label:        feed.Kind.Label(),
		Filename:     feed.Kind.Filename(),
		Platform:     feed.Platform,
		Variant:      feed.Variant,
		Title:        feed.Title,
		BuildCount:   feed.BuildCount,
		LastSyncedAt: timestamp(feed.LastSyncedAt),
		SyncError:    feed.SyncError,
		ItemErrors:   []models.ItemError{},
	}
	if feed.ItemErrors != nil {
		presented.ItemErrors = feed.ItemErrors.V
	}

	if detail.Builds {
		presented.Builds = []Build{}
		for _, build := range feed.Builds {
			build.Feed = &feed
			presented.Builds = append(presented.Builds, BuildOf(build, detail.Source))
		}
	}

	return presented
}

// BuildOf presents a build whose Feed is loaded. withSource adds the raw
// enclosure, which only admins see.
func BuildOf(build models.Build, withSource bool) Build {
	presented := Build{
		ID:               build.ID,
		Version:          build.Version,
		ShortVersion:     build.ShortVersion,
		DisplayVersion:   build.DisplayVersion(),
		Title:            build.Title,
		Channel:          build.Channel,
		BundleID:         build.BundleID,
		MinimumOSVersion: build.MinimumOSVersion,
		ReleaseNotes:     build.ReleaseNotes,
		ReleaseNotesURL:  build.ReleaseNotesURL,
		PublishedAt:      timestamp(build.PublishedAt),
		FirstSeenAt:      timestamp(build.FirstSeenAt),
		SizeBytes:        build.EnclosureLength,
		ArtifactType:     build.ArtifactType,
		IsInstallable:    build.IsInstallable(),
		IsSigned:         build.EdSignature != nil,
	}

	if build.Feed != nil {
		presented.Platform = build.Feed.Platform
		presented.Variant = build.Feed.Variant
		presented.FeedKind = build.Feed.Kind
		presented.FeedLabel = build.Feed.Kind.Label()
	}

	if withSource {
		presented.EnclosureURL = &build.EnclosureURL
		presented.EnclosureKey = build.EnclosureKey
	}

	return presented
}

// DeviceOf presents a device; withOwner adds who it belongs to, for admins.
// Needs PushSubscriptions loaded, and User too when withOwner is set.
func DeviceOf(device models.Device, withOwner bool) Device {
	presented := Device{
		ID:                     device.ID,
		Name:                   device.Name,
		Platform:               device.Platform,
		UDID:                   device.UDID,
		Model:                  device.DeviceModel,
		OSVersion:              device.OSVersion,
		LastSeenAt:             timestamp(device.LastSeenAt),
		HasPushSubscription:    len(device.PushSubscriptions) > 0,
		EnrolledAt:             timestamp(device.EnrolledAt),
		AppleRegisteredAt:      timestamp(device.AppleRegisteredAt),
		AppleRegistrationError: device.AppleRegistrationError,
	}

	if withOwner && device.User != nil {
		presented.OwnerName = &device.User.Name
		presented.OwnerEmail = &device.User.Email
	}

	return presented
}

func Devices(devices []models.Device, withOwner bool) []Device {
	presented := make([]Device, 0, len(devices))
	for _, device := range devices {
		presented = append(presented, DeviceOf(device, withOwner))
	}

	return presented
}

// InstallEventOf needs App, User and Device loaded.
func InstallEventOf(event models.InstallEvent) InstallEvent {
	presented := InstallEvent{
		ID:           event.ID,
		AppSlug:      event.AppSlug,
		BuildVersion: event.BuildVersion,
		Status:       event.Status,
		Source:       event.Source,
		Error:        event.Error,
		CreatedAt:    event.CreatedAt.UTC().Format(time.RFC3339),
	}
	if event.App != nil {
		presented.AppName = &event.App.Name
	}
	if event.User != nil {
		presented.UserName = &event.User.Name
	}
	if event.Device != nil {
		presented.DeviceName = &event.Device.Name
	}

	return presented
}

func timestamp(t *time.Time) *string {
	if t == nil {
		return nil
	}

	formatted := t.UTC().Format(time.RFC3339)

	return &formatted
}
