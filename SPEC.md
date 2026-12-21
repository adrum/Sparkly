# Sparkly bucket layout & filename spec

The **Sparkly Mac app is the primary client**; its conventions are canonical.
The web directory (PWA) and any other consumer follow them. Publishers (CI
lanes, scripts) write artifacts and appcasts; Sparkly reads them and generates
the index and OTA manifests.

**The appcast format is upstream Sparkle 2's, unchanged.** Every `sparkle:`
element in a feed means exactly what
[sparkle-project.org](https://sparkle-project.org/documentation/publishing/)
documents — nothing is added to or reinterpreted in that namespace, so a feed
here is a valid Sparkle appcast and a Sparkle appcast is a valid feed here.
Everything Sparkly adds lives in its own namespace,
`xmlns:sparkly="https://austindrummond.com/xml-namespaces/sparkly"`, which any
conforming XML parser ignores. Conventions (filenames, layout, ordering) wrap
the format; they never change it.

## Bucket layout

```
<bucket>/[<SPARKLY_PREFIX>/]
├── sparkly-index.json               ← DO NOT WRITE. Sparkly generates this.
│
└── <app-slug>/                       ← one directory per app; dir name is the app's stable ID
    ├── app.json                      (optional) metadata sidecar
    ├── icon.png                      (optional) app icon
    │
    ├── appcast.xml                   iOS Simulator      → zipped .app   ← the default feed
    ├── appcast-device.xml            iOS Device         → .ipa
    ├── appcast-android.xml           Android Device     → .apk
    ├── appcast-android-emulator.xml  Android Emulator   → .apk
    ├── appcast-android-aab.xml       Android App Bundle → .aab
    │
    └── builds/                       (free-form; artifacts go wherever you like)
        ├── MyApp-1.2.3-456.zip
        ├── MyApp-1.2.3-456.ipa
        └── MyApp-1.2.3-456.apk
```

## Rules

1. **`<app-slug>` is the app's identity.** Keep it stable forever — renaming
   the directory is a delete + create. Lowercase-hyphen (`bubble-popper`) or
   reverse-DNS (`com.example.myapp`) both work; pick one style and stick to it.
2. **A directory is recognized as an app** only if it contains at least one of
   the five appcast filenames. Directories without one are ignored.
3. **One appcast file per variant; the filename *is* the variant.**
   `appcast.xml` is the simulator feed — the Mac app's default. Never merge
   variants into one feed: separate files are what let a simulator build and a
   device build publish concurrently with no cross-feed race.
4. **Within a single feed**, publishers update by read-modify-write: fetch the
   published feed, prepend the new item, keep the most recent N (20 is the
   convention), write back as **one object put**. Last writer wins; a lost
   write costs at most one historical feed item, never an artifact.
5. **Only these five filenames are read.** Any other `appcast-*.xml` is
   ignored — use `<sparkle:channel>` inside a feed for tracks (beta, nightly),
   not new filenames.
6. **Never write `sparkly-index.json`.** Sparkly regenerates and overwrites
   it after every sync.
7. Deleting an item from an appcast removes that build from the directory;
   deleting the app directory removes the app. Artifacts are the publisher's
   to garbage-collect — Sparkly never deletes objects.

## Artifacts

The **feed determines the variant**; the extension is validated against it,
and a mismatched enclosure is rejected at sync with a per-item error, not
silently dropped:

| Feed | Allowed enclosure extensions | Installable via PWA |
|---|---|---|
| `appcast.xml` | `.zip`, `.app.zip` (must contain one `.app`) | no — Mac clients (Sparkly) only |
| `appcast-device.xml` | `.ipa` | **yes** — OTA via generated manifest |
| `appcast-android.xml` | `.apk` | yes — direct download |
| `appcast-android-emulator.xml` | `.apk` | no — Mac clients only |
| `appcast-android-aab.xml` | `.aab` | no — download only |

Filenames are otherwise free-form; `<Name>-<shortVersion>-<version>.<ext>` is
the convention, nothing parses it.

**iOS device IPAs must be ad-hoc or enterprise signed, with the tester's UDID
in the embedded profile.** An App Store-signed IPA downloads and then fails to
install with no useful error — surface the export method in the admin UI if
the embedded profile can be read.

## Appcast format

Standard Sparkle 2 appcast. Namespace:
`http://www.andymatuschak.org/xml-namespaces/sparkle`.

```xml
<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0"
     xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"
     xmlns:sparkly="https://austindrummond.com/xml-namespaces/sparkly">
  <channel>
    <title>MyApp — iOS Device</title>
    <item>
      <title>MyApp 1.2.3 (456) — Device</title>
      <guid isPermaLink="false">myapp-ios-device-456</guid>
      <pubDate>Wed, 15 Jan 2025 10:30:00 +0000</pubDate>
      <sparkle:version>456</sparkle:version>
      <sparkle:shortVersionString>1.2.3</sparkle:shortVersionString>
      <sparkly:bundleIdentifier>com.example.myapp</sparkly:bundleIdentifier>
      <sparkle:minimumSystemVersion>17.0</sparkle:minimumSystemVersion>
      <sparkle:channel>beta</sparkle:channel>
      <description><![CDATA[<ul><li>Fixed the thing.</li></ul>]]></description>
      <enclosure
        url="builds/MyApp-1.2.3-456.ipa"
        length="45000000"
        type="application/octet-stream" />
    </item>
  </channel>
</rss>
```

### Version semantics — fixed across all platforms

- `sparkle:version` = build number: `CFBundleVersion` (iOS) / `versionCode`
  (Android). Monotonic integer. **The sort key and identity component.**
- `sparkle:shortVersionString` = marketing version:
  `CFBundleShortVersionString` / `versionName`.
- Display order: numeric `sparkle:version` descending; `pubDate` breaks ties;
  items missing both sort last. `pubDate` alone is never trusted for order —
  backfilled uploads lie.

### Per `<item>`

| Element | Required | Notes |
|---|---|---|
| `<enclosure url>` | yes | Item skipped without it. Relative or absolute — see below. |
| `<sparkle:version>` | yes | Item skipped without it. Also accepted as an `<enclosure>` attribute, which wins if both present. |
| `<guid isPermaLink="false">` | strongly recommended | Build identity — see below. |
| `<sparkle:shortVersionString>` | recommended | Also accepted as an `<enclosure>` attribute. |
| `<pubDate>` | recommended | RFC 2822. Tiebreak only. |
| `<sparkly:bundleIdentifier>` | **yes for `appcast-device.xml`** | Goes into the generated OTA manifest. Falls back to `app.json → bundle_id`, then the slug. |
| `<description>` | optional | Release notes, HTML in CDATA. |
| `<sparkle:releaseNotesLink>` | optional | URL alternative; `<description>` wins if both present. |
| `<enclosure length>` | optional | Bytes; shown in the UI. Set it — it's free at publish time. |
| `<sparkle:edSignature>` | optional | Stored and displayed; **not verified** — code signing does integrity on-device. Absence is not suspicious. |
| `<sparkle:minimumSystemVersion>` | optional | Min iOS version; the PWA greys out builds the visitor's device can't run. Android feeds may use `<sparkly:minimumAndroidVersion>` (API level). |
| `<sparkle:channel>` | optional | Track within a feed. Absent = default channel. |

Unrecognized elements are preserved on round-trip, never dropped.

### Enclosure URLs

- **Relative to the app directory** (preferred) —
  `builds/MyApp-1.2.3-456.ipa`. Survives domain changes and always resolves
  through the server, which can emit pre-signed URLs for private buckets.
- **Absolute** — resolved back to an object key when the path contains the app
  slug; otherwise passed through untouched (must be publicly reachable).

### `<guid>` matters

It is the build's identity within a feed: with a stable guid, re-uploading an
artifact under a new URL *updates* the existing build; without one, identity
falls back to version + enclosure URL, so changing a URL creates a duplicate
and fires a spurious "new build" notification. Use something deterministic:
`<app-slug>-<feed-key>-<sparkle:version>` (e.g. `bubble-popper-ios-device-456`).

## OTA install manifests (iOS device feed)

**Publishers do not upload manifests into the directory's flow.** The server
generates a `manifest.plist` per item on demand — from the item's enclosure
URL (pre-signed if needed), `sparkly:bundleIdentifier`,
`shortVersionString`, and the app icon — and the PWA's install button is
`itms-services://?action=download-manifest&url=<generated-manifest-url>`.
Per-item, so **every listed version is installable**, not just the latest. A
publisher may still place its own `manifest.plist` under `builds/` for
itms-services use *outside* the directory; Sparkly ignores it.

## app.json (optional)

```json
{
  "name": "MyApp",
  "bundle_id": "com.example.myapp",
  "description": "Internal builds of MyApp"
}
```

All fields optional; supplies only what an appcast can't. Without it, the
display name is the slug.

## Icons

First match wins: `icon.png` → `icon@2x.png` → `icon.webp`, at the app
directory root. Square, 512×512 or larger. Also used as the OTA install
display image — one large square PNG covers both.

## Generated index (`sparkly-index.json`)

Written in the **Sparkly Mac app's index schema**, so the Mac app and the PWA
consume identical data:

> Earlier releases called this file `sparkley-index.json`. Generators write
> the same index under both names, and the iPhone and iPad app falls back to
> the old name when a site has only that, so sites and installed clients from
> before the rename keep working.

```json
{
  "version": 1,
  "title": "…",
  "apps": [
    { "id": "com.example.myapp", "slug": "<slug>", "name": "…", "icon": "…/icon.png", "platform": "ios",
      "appcastURL": "…/<slug>/appcast.xml", "deviceAppcastURL": "…/<slug>/appcast-device.xml" },
    { "id": "com.example.myapp.android", "slug": "<slug>", "name": "…", "icon": "…/icon.png", "platform": "android",
      "appcastURL": "…/<slug>/appcast-android-emulator.xml", "deviceAppcastURL": "…/<slug>/appcast-android.xml" }
  ]
}
```

A platform entry appears only when at least one of its feeds exists.

`deviceEnrollmentURL` (optional, top level) is where a tester registers an
iPhone or iPad so ad-hoc builds can be signed for it — see "Device
enrollment" below. Clients offer it as "Register this device"; an index
without it simply has no such button. Absolute, like every URL here.
`appcastURL` is the desktop-installable feed (simulator/emulator);
`deviceAppcastURL` is the hardware feed. **Both are optional, and an entry
needs at least one.** An ad-hoc iOS app with no simulator feed omits
`appcastURL` and ships only `deviceAppcastURL`.

Never put the same feed URL in both fields. The flavor of a build comes from
which field its feed arrived in, so a device feed listed as `appcastURL` has
its IPAs offered as simulator installs, which a simulator cannot run.

Every URL in the index must be **absolute**. Unlike an enclosure inside a
feed, these are not resolved against anything.

### Device enrollment

An ad-hoc or development build installs only on devices whose UDID is in its
provisioning profile, and no app or web page can read a UDID. iOS will hand
it over to a **Profile Service** profile, though, so `deviceEnrollmentURL`
points at a page that serves one:

1. The tester opens the URL in Safari on the device (signed in, so the device
   is attributed to them) and installs the `.mobileconfig` it downloads.
2. iOS posts the device's attributes — `UDID`, `PRODUCT`, `VERSION`,
   `DEVICE_NAME` — as a signed plist to the callback URL inside the profile,
   which must be https and is signed per tester (the installer carries no
   cookies). Nothing stays installed on the device.
3. The server answers with a **301** to a page Safari then shows.
4. Optionally the server registers the UDID with the developer account
   (App Store Connect API, `POST /v1/devices`), so the next build's
   profile already includes it.

The Sparkly web service implements this at `/devices/enroll` and publishes the
field in the index it generates. A static site cannot receive the callback;
it may still point the field at a Sparkly deployment.

### Who writes it

The rule that publishers never write `sparkly-index.json` is about not
fighting over one object: where the Sparkly web service scans a bucket, it
owns that file and overwrites it on every sync, so a second writer would lose.

A site with no bucket and no sync has no such owner, and whatever builds the
site **is** its index generator. A static-site generator writing this file at
its web root is correct and expected. The constraint is one writer per index,
not one piece of software for all time.

### `id` is the bundle identifier, not the slug

`id` is passed straight to `simctl launch --bundleID`, `devicectl … launch` and
`adb shell am start`, and is matched against the bundle ids of apps already
installed on a device. A slug there launches nothing and matches nothing, so
`id` is **the real bundle identifier for that platform** — an Android package
name is not an iOS bundle id, so each platform entry resolves its own.

It is taken from `sparkle:bundleIdentifier` on that platform's newest build,
falling back to `app.json → bundle_id`, and only as a last resort to the slug
(which is logged, because launching will fail). The slug travels in its own
`slug` field so an entry stays traceable to its prefix.

**`id` alone is therefore not unique.** Publishing the same reverse-DNS
identifier for iOS and Android is normal, so the index key is the pair
(`platform`, `id`). Consumers must key on both: keying on `id` alone shows one
platform's builds under the other.

## Publishing order

Upload artifacts **before** the appcast that references them — the directory
syncs on a schedule and hands testers a dead URL if the feed lands first. An
appcast write is a single object put: no multipart, no rename dance.

## Reference publishers

Fastlane lanes of this shape (`fastlane ios sim`,
`fastlane ios device`) implement this spec: `SPARKLY_PREFIX` env (default
`sparkly`) → `<slug>/appcast.xml` + `<slug>/appcast-device.xml` + `builds/`,
relative enclosures, deterministic guids, `sparkly:bundleIdentifier` on
device items, 20-item merged history, artifact-first ordering, R2 or S3
auto-detected from the environment.
