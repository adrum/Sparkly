package models

import (
	"go.laravel.com/model"
	"path"
	"strings"
	"time"

	"go.laravel.com/db"
)

// AppFeed mirrors one appcast file inside an app's prefix.
type AppFeed struct {
	model.Model

	ID           int64                 `json:"id"`
	AppID        int64                 `json:"app_id"`
	Kind         FeedKind              `json:"kind"`
	Platform     Platform              `json:"platform"`
	Variant      Variant               `json:"variant"`
	Title        *string               `json:"title"`
	Checksum     *string               `json:"checksum"`
	BuildCount   int64                 `json:"build_count" db:",default"`
	LastSyncedAt *time.Time            `json:"last_synced_at"`
	SyncError    *string               `json:"sync_error"`
	ItemErrors   *db.JSON[[]ItemError] `json:"item_errors"`
	CreatedAt    time.Time             `json:"created_at"`
	UpdatedAt    time.Time             `json:"updated_at"`

	App    *App    `json:"app,omitzero" model:"belongs_to"`
	Builds []Build `json:"builds,omitzero" model:"has_many"`
}

// ItemError is a per-item publishing problem found during sync, such as an
// enclosure whose extension contradicts the feed it was published in.
type ItemError struct {
	Version string `json:"version"`
	Reason  string `json:"reason"`
}

type Platform string

const (
	IOS     Platform = "ios"
	Android Platform = "android"
)

type Variant string

const (
	SimulatorVariant Variant = "simulator"
	DeviceVariant    Variant = "device"
)

// FeedKind names an appcast file. The filename is the variant: a simulator
// build and a device build never share a feed.
type FeedKind string

const (
	IOSSimulator    FeedKind = "ios_simulator"
	IOSDevice       FeedKind = "ios_device"
	AndroidEmulator FeedKind = "android_emulator"
	AndroidDevice   FeedKind = "android_device"
	AndroidBundle   FeedKind = "android_aab"
)

// FeedKinds lists every feed in the order Sparkly probes for them.
var FeedKinds = []FeedKind{IOSSimulator, IOSDevice, AndroidEmulator, AndroidDevice, AndroidBundle}

func FeedKindFromFilename(filename string) (FeedKind, bool) {
	name := strings.ToLower(path.Base(filename))
	for _, kind := range FeedKinds {
		if kind.Filename() == name {
			return kind, true
		}
	}

	return "", false
}

func (k FeedKind) Filename() string {
	switch k {
	case IOSSimulator:
		return "appcast.xml"
	case IOSDevice:
		return "appcast-device.xml"
	case AndroidEmulator:
		return "appcast-android-emulator.xml"
	case AndroidDevice:
		return "appcast-android.xml"
	default:
		return "appcast-android-aab.xml"
	}
}

func (k FeedKind) Platform() Platform {
	if k == IOSSimulator || k == IOSDevice {
		return IOS
	}

	return Android
}

func (k FeedKind) Variant() Variant {
	if k == IOSSimulator || k == AndroidEmulator {
		return SimulatorVariant
	}

	return DeviceVariant
}

// ExpectedArtifact is the artifact this feed's enclosures carry, used when an
// enclosure URL has no extension to go by.
func (k FeedKind) ExpectedArtifact() ArtifactType {
	switch k {
	case IOSSimulator:
		return AppZip
	case IOSDevice:
		return IPA
	case AndroidBundle:
		return AAB
	default:
		return APK
	}
}

func (k FeedKind) AllowedExtensions() []string {
	switch k {
	case IOSSimulator:
		return []string{".zip", ".app.zip"}
	case IOSDevice:
		return []string{".ipa"}
	case AndroidBundle:
		return []string{".aab"}
	default:
		return []string{".apk"}
	}
}

func (k FeedKind) Label() string {
	switch k {
	case IOSSimulator:
		return "iOS Simulator"
	case IOSDevice:
		return "iOS Device"
	case AndroidEmulator:
		return "Android Emulator"
	case AndroidDevice:
		return "Android Device"
	default:
		return "Android App Bundle"
	}
}

// StorageKey is the appcast's full object key on the build disk.
func (f AppFeed) StorageKey(app App, bucketPrefix string) string {
	return app.StoragePrefix(bucketPrefix) + "/" + f.Kind.Filename()
}
