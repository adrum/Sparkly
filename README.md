# Sparkly

Distribute and install your team's development builds of iOS and Android apps. Think "Sparkle for internal builds": CI publishes builds as standard [Sparkle appcasts](https://sparkle-project.org/documentation/publishing/), and Sparkly's clients find them, download them and install them wherever you're testing.

It started as a Mac app for shipping builds to simulators, and that is still its heart. Around it are a few more pieces, all speaking the same [index and appcast format](SPEC.md):

| | What it's for | Where |
| --- | --- | --- |
| **Sparkly for Mac** | Install builds on iOS Simulators, Android Emulators and connected devices | [`Sparkly/`](Sparkly) |
| **Sparkley for iPhone and iPad** | Browse an index and install ad-hoc builds over the air, on the device itself | [`SparkleyiOS/`](SparkleyiOS) |
| **SparkleyUpdater** | A Swift package that lets your own ad-hoc iOS app update itself | [`SparkleyUpdater/`](SparkleyUpdater) |
| **Web service** | A self-hosted service: syncs your builds bucket, serves a tester web app, OTA installs, push notifications and device registration | [`web/`](web) |
| **Static site** | The same install page with no server, for any static host or bucket | [`examples/static-site/`](examples/static-site) |
| **The format** | Bucket layout, feed filenames, appcast fields and the index schema | [`SPEC.md`](SPEC.md) |

## Why Sparkly?

Building mobile apps means constantly testing new builds across simulators, emulators and real devices. Sparkly streamlines this for development teams by:

- **Centralizing build distribution:** host builds anywhere (S3, R2, a static site, GitHub Pages) and let Sparkly handle discovery and installation
- **Covering every place you test:** iOS Simulators, Android Emulators, connected iPhones and Android phones, and iPhones and iPads over the air
- **Using an existing format:** the [Sparkle appcast format](https://sparkle-project.org/documentation/publishing/) many teams already publish, unchanged
- **Needing no setup from developers:** once a team publishes an index, developers and testers just add its URL

## Quick Start

### Developers (Mac)

1. Download Sparkly from [Releases](https://github.com/adrum/Sparkly/releases)
2. Open **Settings** (⌘,) and add your team's index URL
3. Browse available builds in the sidebar and install with one click

### Testers (iPhone and iPad)

1. Install Sparkley on the device from your team's install page
2. Add your team's index URL in **Settings**; nothing is bundled
3. Tap **Install** on a build. iOS asks to confirm, then installs it from the Home Screen

Ad-hoc builds only install on devices registered in the build's provisioning profile. If your index offers device registration (see [the web service](#web-service)), **Settings → Register This Device** sends the device's UDID for you.

### Teams setting up distribution

1. Publish each app's builds and an appcast per variant (standard Sparkle format)
2. Publish an index that points at those appcasts, or let the web service or static site generate it for you

> The full bucket layout, feed filenames and appcast field reference live in
> [SPEC.md](SPEC.md). Hand that to whatever publishes your builds.

## Sparkly for Mac

- **Unified device management:** iOS Simulators, Android Emulators, and connected iPhones and Android phones, with a connected device's UDID on hand for provisioning profiles
- **One-click installation:** download and install builds to any running simulator, emulator or device, and launch them
- **Build caching:** previously downloaded builds are kept locally
- **Release notes:** see what's new in each build
- **Platform filtering and search** across every index source
- **Multiple index sources:** personal builds alongside team builds, or several teams' indexes at once

Requires macOS 14 (Sonoma) or later, Xcode for iOS Simulator and device support, and the Android SDK with `platform-tools` and `emulator` for Android.

## Sparkley for iPhone and iPad

A SwiftUI app (iOS 17+) for testers: browse every app in the indexes you add, see each build's version, date, size and release notes, filter by channel, and install over the air with iOS's own `itms-services` installer. It refuses builds that need a newer iOS, and warns about anything iOS would silently ignore, such as a manifest served over plain http.

When an index lists Sparkley itself, the app offers its own updates, so it can be distributed through the same feed it reads.

## SparkleyUpdater

A dependency-free Swift package for your own ad-hoc iOS app: it reads the app's `appcast-device.xml`, applies the same ordering and channel rules as the clients, and offers newer builds with a single view modifier. The update code compiles only into Debug builds, so App Store builds carry none of it. See [its README](SparkleyUpdater/README.md).

## Web service

A self-hosted Go service ([Laravel for Go](https://go.laravel.com), Inertia, React and Mantine) for teams that want more than static files:

- **Syncs a builds bucket** (S3, R2, Garage or any S3-compatible store) on a schedule and publishes the `sparkley-index.json` the clients read
- **A tester web app**, installable as a PWA: browse apps and builds, install over the air with short-lived signed links, and get push notifications for new builds of the apps you watch
- **Device registration:** a tester registers an iPhone or iPad from Safari, iOS reports its UDID, and with an App Store Connect API key the device is added to your team, so the next build includes it
- **Admin pages** for apps, devices, install history and the published index
- **Sign-in** with email and password, two-factor authentication, or any OpenID Connect provider

It ships as a container image, configured entirely with environment variables (see [`web/.env.example`](web/.env.example)):

```bash
docker run --env-file .env -p 8000:8000 ghcr.io/adrum/sparkly              # web
docker run --env-file .env ghcr.io/adrum/sparkly queue:work                # queue worker
docker run --env-file .env ghcr.io/adrum/sparkly schedule:work             # scheduler
docker run --env-file .env ghcr.io/adrum/sparkly sparkly:admin you@example.com
```

Set `MIGRATE_ON_START=true` to migrate before the web process starts. It needs PostgreSQL, and https in front of it, since iOS only installs over https.

## Static site

No server at all: [`examples/static-site/`](examples/static-site) is an install page plus two scripts. `publish-ios.mjs` adds an ad-hoc `.ipa` to the site (feed item, OTA manifest, icon), and `build-manifest.mjs` regenerates the page's app list and `sparkley-index.json`. Upload the result to any static host or bucket; iPhones install straight from the page.

## Creating a Sparkly Index

The index is a JSON file that lists your apps and their appcast URLs, one entry per app per platform. The web service and the static site generate it for you; you can also write it by hand:

```json
{
  "version": 1,
  "title": "Acme Corp Development Builds",
  "deviceEnrollmentURL": "https://builds.acme.com/devices/enroll",
  "apps": [
    {
      "id": "com.acme.app",
      "slug": "acme-app",
      "name": "Acme App",
      "icon": "https://builds.acme.com/acme-app/icon.png",
      "platform": "ios",
      "appcastURL": "https://builds.acme.com/acme-app/appcast.xml",
      "deviceAppcastURL": "https://builds.acme.com/acme-app/appcast-device.xml"
    },
    {
      "id": "com.acme.app",
      "slug": "acme-app",
      "name": "Acme App",
      "icon": "https://builds.acme.com/acme-app/icon.png",
      "platform": "android",
      "appcastURL": "https://builds.acme.com/acme-app/appcast-android-emulator.xml",
      "deviceAppcastURL": "https://builds.acme.com/acme-app/appcast-android.xml"
    }
  ]
}
```

### Index Fields

| Field                 | Required | Description                                                             |
| --------------------- | -------- | ----------------------------------------------------------------------- |
| `version`             | Yes      | Index format version (currently `1`)                                    |
| `title`               | No       | Display name for this index                                             |
| `deviceEnrollmentURL` | No       | Where testers register an iPhone or iPad; clients offer it when present |
| `apps`                | Yes      | Array of app entries                                                    |

### App Entry Fields

| Field              | Required          | Description                                                                 |
| ------------------ | ----------------- | --------------------------------------------------------------------------- |
| `id`               | Yes               | The real bundle identifier (iOS) or package name (Android)                  |
| `slug`             | No                | The app's folder in the bucket                                              |
| `name`             | Yes               | Display name                                                                |
| `icon`             | No                | URL to the app icon (square PNG, 512×512 or larger)                         |
| `platform`         | Yes               | `"ios"` or `"android"`                                                      |
| `appcastURL`       | One of these two  | The simulator or emulator feed                                              |
| `deviceAppcastURL` | One of these two  | The hardware feed: ad-hoc `.ipa` for iOS, `.apk` for Android                |

`id` alone isn't unique: publishing the same identifier for iOS and Android is normal, so clients key entries on `platform` and `id` together. Every URL in the index must be absolute.

## Creating Appcasts

Sparkly reads the standard [Sparkle appcast format](https://sparkle-project.org/documentation/publishing/), unchanged. Each variant of an app gets its own feed, and the filename says which:

| Feed                           | Builds                                   | Installed by                     |
| ------------------------------ | ---------------------------------------- | -------------------------------- |
| `appcast.xml`                  | iOS Simulator, zipped `.app`             | Mac                              |
| `appcast-device.xml`           | iOS devices, ad-hoc `.ipa`               | Mac, iPhone/iPad, web, static    |
| `appcast-android.xml`          | Android devices, `.apk`                  | Mac, web, static                 |
| `appcast-android-emulator.xml` | Android Emulator, `.apk`                 | Mac                              |
| `appcast-android-aab.xml`      | Android App Bundle, `.aab`               | Download only                    |

```xml
<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
  <channel>
    <title>Acme App: iOS Device</title>

    <item>
      <title>Acme App 2.1.0 (142)</title>
      <guid isPermaLink="false">acme-app-ios-device-142</guid>
      <pubDate>Mon, 15 Jan 2025 10:30:00 +0000</pubDate>
      <sparkle:version>142</sparkle:version>
      <sparkle:shortVersionString>2.1.0</sparkle:shortVersionString>
      <sparkle:bundleIdentifier>com.acme.app</sparkle:bundleIdentifier>
      <sparkle:minimumSystemVersion>17.0</sparkle:minimumSystemVersion>
      <description><![CDATA[
        <ul>
          <li>Added dark mode support</li>
          <li>Fixed crash on launch</li>
        </ul>
      ]]></description>
      <enclosure url="app/AcmeApp-2.1.0-142.ipa" length="45000000" type="application/octet-stream" />
    </item>
  </channel>
</rss>
```

Builds are ordered by `sparkle:version` numerically, newest first. Enclosure URLs may be relative to the app's folder. A stable `guid` per build means re-uploading a build updates it instead of listing it twice. [SPEC.md](SPEC.md) has every field.

### Build Artifacts

- **iOS Simulator:** a zipped `.app` built for the simulator (`xcodebuild -sdk iphonesimulator`)
- **iOS devices:** an ad-hoc or development-signed `.ipa` whose profile includes the testers' UDIDs. An App Store-signed `.ipa` downloads and then fails to install. Over-the-air installs need a `manifest.plist` beside each `.ipa` on a static host; the web service generates them itself.
- **Android:** an `.apk` (debug or release) for devices and emulators; `.aab` bundles are download only

## Hosting

Feeds and builds can live anywhere reachable over https. The layout every client and publisher here agrees on:

```
<bucket or site>/
├── sparkley-index.json               generated: don't hand-edit if a service or script owns it
└── acme-app/
    ├── app.json                      optional: name, bundle_id, description
    ├── icon.png                      optional
    ├── appcast.xml                   iOS Simulator
    ├── appcast-device.xml            iOS devices
    ├── appcast-android.xml           Android devices
    └── builds/                       artifacts, named however you like
```

Upload artifacts before the appcast that points at them, so a feed never lists a build that isn't there yet.

## Publishing with fastlane

[`fastlane/Fastfile`](fastlane/Fastfile) has the lanes this repo ships its own apps with, as examples for yours:

- `fastlane mac release_signed`: a Developer ID-signed, notarized Mac release on GitHub (`fastlane mac release` for an unsigned one), plus `fastlane mac generate_appcast` for its Sparkle feed
- `fastlane ios publish`: Sparkley for iPhone and iPad, development-signed, into a local static site checkout (`APPS_SITE_PATH`)
- `fastlane ios adhoc --env <name>`: Sparkley signed by another team under its own bundle id, through fastlane match, published to a static site in a bucket. Everything team-specific comes from a git-ignored `fastlane/.env.<name>`.

## Building from Source

```bash
git clone https://github.com/adrum/Sparkly.git
cd Sparkly
```

- **Mac app:** copy `Sparkly/Configuration/Local.xcconfig.example` to `Local.xcconfig` and set your team and bundle id, then open `Sparkly.xcodeproj` and run with ⌘R.
- **iPhone and iPad app:** copy `SparkleyiOS/Configuration/Local.xcconfig.example` to `Local.xcconfig`, then run `xcodegen generate` in `SparkleyiOS/` and open `Sparkley.xcodeproj`.
- **SparkleyUpdater:** `swift test` in `SparkleyUpdater/`.
- **Web service:** see [`web/`](web). With Go, Node and PostgreSQL: `cp .env.example .env`, `go run . key:generate`, `go run . migrate`, then `npm install` and `npm run dev`. Tests: `go test ./...`.

Account details (team IDs, bundle ids, keys) live in git-ignored `Local.xcconfig` and `.env` files, never in the repository.

## License

MIT License. See [LICENSE](LICENSE) for details.

## Acknowledgments

- [Sparkle](https://sparkle-project.org/) for the appcast format that makes this possible
- [Laravel for Go](https://go.laravel.com) for the web service
- Built with SwiftUI for macOS, iOS and iPadOS
