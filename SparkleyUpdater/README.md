# SparkleyUpdater

A small, optional package an ad-hoc iOS app can embed to notice that a newer
build has been published and offer to install it.

It reads the app's own `appcast-device.xml` — the same feed [SPEC.md](../SPEC.md)
describes — applies the same ordering and channel rules, and hands the install
to iOS via `itms-services`. No dependencies, iOS 17+.

It is deliberately not a framework. There is one actor, one optional view
modifier, and no state beyond a throttle timestamp.

## Setup

**1. Add the package.** From inside this repo:

```swift
.package(path: "../Sparkley/SparkleyUpdater")
```

or by URL, pinned to a tag:

```swift
.package(url: "https://github.com/<org>/Sparkley.git", from: "1.0.0")
```

**2. Add two keys to the app's Info.plist.**

| Key | Required | Value |
|---|---|---|
| `SparkleyFeedURL` | yes | `https://your-host/apps/<slug>/appcast-device.xml` |
| `SparkleyChannel` | no | `beta`, `nightly`, … Omit for the default channel. |

Without `SparkleyFeedURL` the updater does nothing at all — that is the opt-out,
and it needs no code change at the call site.

**3. Opt in, one of two ways.**

The stock alert, which checks on launch and on each foreground:

```swift
ContentView()
    .sparkleyUpdatePrompt()
```

Or drive it yourself:

```swift
if let update = await SparkleyUpdater.shared?.checkForUpdate() {
    // update.displayVersion  -> "1.2.0 (42)"
    // update.releaseNotesText -> plain text, tags stripped
    await SparkleyUpdater.shared?.install(update)
}
```

`checkForUpdate()` never throws. A feed that cannot be reached — off the VPN, a
`.test` host, an expired certificate — is a normal condition for an internal
build server, so it logs through `os.Logger` and answers nil.

## Shipping safely

Everything that reaches the network or hands iOS an `itms-services` URL sits
behind a `SPARKLEY_ENABLED` compilation condition. Without it the
implementation is **not compiled at all**: `checkForUpdate()` returns nil and
`install(_:)` does nothing. Self-update code is a reliable way to get an app
rejected from the App Store, so a release build must not contain any.

Verified rather than asserted — `strings` over the built static library:

| Configuration | `itms-services` in the binary |
|---|---|
| Debug | present |
| Release | **absent** |

**One wrinkle worth knowing.** SwiftPM does not inherit
`SWIFT_ACTIVE_COMPILATION_CONDITIONS` from the app target, so an app cannot
switch this on for itself. The condition is tied to the build configuration in
`Package.swift` instead:

```swift
.define("SPARKLEY_ENABLED", .when(configuration: .debug))
```

So **Debug builds get updates; Release builds do not.** If your ad-hoc
distribution builds are Release, pick one:

- Give ad-hoc its own configuration that SwiftPM treats as debug, or
- depend on the package by path and change that one line, or
- add `.release` to the `.when(...)` and rely on App Store builds simply not
  shipping `SparkleyFeedURL` — weaker, since the code is then in the binary.

The first is the safest and is what Sparkley's own fastlane lanes assume.

## What the user sees

iOS shows its own confirmation sheet, then **terminates the app** and installs
over it. There is no silent install and nothing to await — once `install(_:)`
returns `true`, the system has taken over. The stock alert says so before they
tap, because being closed is otherwise surprising.

Two hard requirements from iOS, both of which fail silently if you miss them:

- **The manifest must be served over HTTPS.** Plain `http` does nothing at all
  — no error, no prompt. `install(_:)` checks for this and logs instead.
- **The IPA must be ad-hoc or enterprise signed, with the device's UDID in the
  embedded profile.** An App Store-signed build downloads and then fails with
  no useful message. Sparkly's device pane shows a connected device's UDID so
  it can be added to the profile.

## Manifest URLs

A static host has no server to generate manifests, so the default is the
per-build plist sitting next to the `.ipa` with the same basename:

```
…/app/MyApp-1.2.0-42.ipa  →  …/app/MyApp-1.2.0-42.plist
```

Override it if your layout differs:

```swift
SparkleyConfiguration(
    feedURL: feedURL,
    currentVersion: BuildVersion("42"),
    manifestURL: { update in
        URL(string: "https://host/manifests/\(update.version.raw).plist")
    }
)
```

## Feed rules

The same rules as the spec, so the package and the directory never disagree:

- Ordering is **numeric `sparkle:version` descending**. `pubDate` breaks ties
  only — it is never the primary key, because backfilled uploads lie about it.
  Anything without an orderable version sorts last.
- An item with no `sparkle:channel` is on the **default channel** and is offered
  to everyone. A named channel is only offered to an app asking for that same
  channel, matched case-insensitively, so a `beta` build never reaches someone
  who did not opt in.
- `sparkle:version` is read from the `<enclosure>` when present there, which
  wins over the item-level element.
- An item missing either a version or an enclosure is skipped rather than
  surfaced as a broken offer.
- Relative enclosure URLs resolve against the feed's own URL, which is the form
  the spec prefers.
- Release notes come from a feed we do not author, so `releaseNotesText`
  strips tags and is never handed to a web view as trusted markup.

## Throttling

`checkForUpdateIfDue()` is a no-op if it ran within
`minimumCheckInterval` (one hour by default). The view modifier uses it, so
moving in and out of the app does not re-check each time. `checkForUpdate()`
always checks.

## Tests

```sh
cd SparkleyUpdater && swift test
```

25 tests covering parsing, ordering, channel filtering, version comparison and
Info.plist reading. The package also builds for macOS so these run on the host
with no simulator; one test parses the real published
`sparkley-demo/appcast-device.xml`, kept as a fixture.
