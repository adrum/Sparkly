package actions

import (
	"context"
	"encoding/xml"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
	"app/services"
)

// Install is what the PWA navigates to: an itms-services link for an IPA, a
// signed download for an APK.
type Install struct {
	InstallURL    string `json:"installUrl"`
	DownloadURL   string `json:"downloadUrl"`
	RequiresHTTPS bool   `json:"requiresHttps"`
	Kind          string `json:"kind"`
}

// ErrNotInstallable carries the message a tester sees when a build can't be
// installed from a device at all.
type ErrNotInstallable struct {
	Message string
}

func (e ErrNotInstallable) Error() string { return e.Message }

// Requester is who started an install, for the audit trail.
type Requester struct {
	User      models.User
	DeviceID  int64
	IPAddress string
	UserAgent string
}

// StartInstall records the install and returns where the device should go.
// Every link it issues is signed and short-lived, because iOS fetches the
// manifest and the IPA outside the browser, without the session...
func StartInstall(ctx context.Context, build models.Build, requester Requester) (Install, error) {
	if err := model.Load(ctx, &build, "app", "feed"); err != nil {
		return Install{}, err
	}

	device := requesterDevice(ctx, requester)

	if !build.IsInstallable() {
		reason, message := notInstallable(build)
		if _, err := recordInstall(ctx, build, requester, device, models.InstallRejected, &reason); err != nil {
			return Install{}, err
		}

		return Install{}, ErrNotInstallable{Message: message}
	}

	event, err := recordInstall(ctx, build, requester, device, models.InstallRequested, nil)
	if err != nil {
		return Install{}, err
	}

	ttl := services.From(ctx).Builds.ManifestTTL
	params := []any{"build", build.ID, "event", event.ID}

	download, err := urls.TemporarySignedRoute(ctx, "install.download", ttl, params...)
	if err != nil {
		return Install{}, err
	}

	if build.ArtifactType != models.IPA {
		return Install{InstallURL: download, DownloadURL: download, Kind: "download"}, nil
	}

	manifest, err := urls.TemporarySignedRoute(ctx, "install.manifest", ttl, params...)
	if err != nil {
		return Install{}, err
	}

	return Install{
		InstallURL:  "itms-services://?action=download-manifest&url=" + url.QueryEscape(manifest),
		DownloadURL: download,
		// iOS ignores a plain http manifest without a word, so the PWA warns...
		RequiresHTTPS: !strings.HasPrefix(manifest, "https://"),
		Kind:          "itms-services",
	}, nil
}

// MarkDownloaded records that the device came back for the artifact.
func MarkDownloaded(ctx context.Context, eventID int64) error {
	if eventID <= 0 {
		return nil
	}

	_, err := model.Query[models.InstallEvent]().
		WhereEq("id", eventID).
		WhereEq("status", models.InstallRequested).
		Update(ctx, db.Values{"status": models.InstallDownloaded})

	return err
}

func requesterDevice(ctx context.Context, requester Requester) *models.Device {
	if requester.DeviceID <= 0 {
		return nil
	}

	device, err := model.Query[models.Device]().
		WhereEq("id", requester.DeviceID).
		WhereEq("user_id", requester.User.ID).
		First(ctx)
	if err != nil {
		return nil
	}

	if err := model.Update(ctx, &device, db.Values{"last_seen_at": date.Now(ctx)}); err != nil {
		return nil
	}

	return &device
}

func notInstallable(build models.Build) (reason, message string) {
	switch build.ArtifactType {
	case models.AppZip:
		return "Simulator builds install from the Sparkly macOS app.",
			"This is a simulator build. Install it from the Sparkly macOS app."
	case models.AAB:
		return "App bundles are not directly installable.",
			"This is an Android App Bundle. Download it and install with bundletool."
	default:
		return "This build is not installable over the air.",
			"This build cannot be installed over the air."
	}
}

func recordInstall(ctx context.Context, build models.Build, requester Requester, device *models.Device, status models.InstallStatus, reason *string) (models.InstallEvent, error) {
	version := build.DisplayVersion()
	event := models.InstallEvent{
		BuildID:      &build.ID,
		AppID:        &build.AppID,
		UserID:       &requester.User.ID,
		AppSlug:      &build.App.Slug,
		BuildVersion: &version,
		Status:       status,
		Source:       "pwa",
		IPAddress:    optional(requester.IPAddress),
		UserAgent:    optional(requester.UserAgent),
		Error:        reason,
	}
	if device != nil {
		event.DeviceID = &device.ID
	}

	return event, model.Create(ctx, &event)
}

// InstallManifest is the plist installd reads to find the IPA.
func InstallManifest(ctx context.Context, build models.Build) (string, error) {
	if err := model.Load(ctx, &build, "app", "feed"); err != nil {
		return "", err
	}
	if !build.IsInstallable() {
		return "", errors.New("the build is not installable over the air")
	}

	assets := [][2]string{{"software-package", ArtifactURL(ctx, build)}}
	if build.App.IconPath != nil {
		if icon := PublicURL(ctx, *build.App.IconPath); icon != nil {
			assets = append(assets, [2]string{"display-image", *icon}, [2]string{"full-size-image", *icon})
		}
	}

	bundleID := build.App.Slug
	for _, candidate := range []*string{build.BundleID, build.App.BundleID} {
		if candidate != nil && *candidate != "" {
			bundleID = *candidate
			break
		}
	}

	bundleVersion := build.Version
	if build.ShortVersion != nil {
		bundleVersion = *build.ShortVersion
	}

	metadata := [][2]string{
		{"bundle-identifier", bundleID},
		{"bundle-version", bundleVersion},
		{"kind", "software"},
		{"title", build.App.Name},
	}

	return renderManifest(assets, metadata), nil
}

func renderManifest(assets, metadata [][2]string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>items</key>
	<array>
		<dict>
			<key>assets</key>
			<array>`)
	for _, asset := range assets {
		b.WriteString("\n\t\t\t\t<dict>\n\t\t\t\t\t<key>kind</key>\n\t\t\t\t\t<string>" + escape(asset[0]) +
			"</string>\n\t\t\t\t\t<key>url</key>\n\t\t\t\t\t<string>" + escape(asset[1]) + "</string>\n\t\t\t\t</dict>")
	}
	b.WriteString("\n\t\t\t</array>\n\t\t\t<key>metadata</key>\n\t\t\t<dict>")
	for _, entry := range metadata {
		b.WriteString("\n\t\t\t\t<key>" + escape(entry[0]) + "</key>\n\t\t\t\t<string>" + escape(entry[1]) + "</string>")
	}
	b.WriteString("\n\t\t\t</dict>\n\t\t</dict>\n\t</array>\n</dict>\n</plist>\n")

	return b.String()
}

func escape(value string) string {
	var b strings.Builder
	xml.EscapeText(&b, []byte(value))

	return b.String()
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

// ParseID reads a positive integer, or zero for anything else.
func ParseID(value string) int64 {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id < 0 {
		return 0
	}

	return id
}
