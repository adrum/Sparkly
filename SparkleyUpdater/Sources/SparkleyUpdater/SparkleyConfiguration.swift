import Foundation

/// How the updater finds its feed and turns a build into an install link.
public struct SparkleyConfiguration: Sendable {
    /// Info.plist key holding the app's `appcast-device.xml` URL.
    public static let feedURLKey = "SparkleyFeedURL"

    /// Info.plist key holding the channel this build follows. Absent means the
    /// default channel, which never receives named-channel builds.
    public static let channelKey = "SparkleyChannel"

    public var feedURL: URL
    public var channel: String?

    /// The app's own build number, compared against the feed.
    public var currentVersion: BuildVersion

    /// Shortest gap between automatic foreground checks.
    public var minimumCheckInterval: TimeInterval

    /// Turns a build into the manifest `itms-services` should fetch.
    ///
    /// The default is the per-build plist sitting next to the `.ipa` with the
    /// same basename, which is what a static host has to publish: there is no
    /// server to generate manifests on demand. Replace it if your layout
    /// differs.
    public var manifestURL: @Sendable (SparkleyUpdate) -> URL?

    public init(
        feedURL: URL,
        channel: String? = nil,
        currentVersion: BuildVersion,
        minimumCheckInterval: TimeInterval = 60 * 60,
        manifestURL: @escaping @Sendable (SparkleyUpdate) -> URL? = SparkleyConfiguration.siblingManifestURL
    ) {
        self.feedURL = feedURL
        self.channel = channel
        self.currentVersion = currentVersion
        self.minimumCheckInterval = minimumCheckInterval
        self.manifestURL = manifestURL
    }

    /// `…/app/MyApp-1.2.0-42.ipa` → `…/app/MyApp-1.2.0-42.plist`
    public static let siblingManifestURL: @Sendable (SparkleyUpdate) -> URL? = { update in
        update.artifactURL.deletingPathExtension().appendingPathExtension("plist")
    }

    /// Reads the configuration out of a bundle's Info.plist.
    ///
    /// Returns nil when `SparkleyFeedURL` is absent, which is the opt-out: an
    /// app that never adds the key gets an updater that does nothing, with no
    /// code change at the call site.
    public static func fromBundle(_ bundle: Bundle = .main) -> SparkleyConfiguration? {
        guard
            let raw = bundle.object(forInfoDictionaryKey: feedURLKey) as? String,
            !raw.trimmingCharacters(in: .whitespaces).isEmpty,
            let feedURL = URL(string: raw.trimmingCharacters(in: .whitespaces))
        else {
            return nil
        }

        let channel = (bundle.object(forInfoDictionaryKey: channelKey) as? String)
            .flatMap { $0.trimmingCharacters(in: .whitespaces) }
            .flatMap { $0.isEmpty ? nil : $0 }

        // CFBundleVersion is the build number, which is what the feed's
        // sparkle:version is compared against.
        let current = (bundle.object(forInfoDictionaryKey: "CFBundleVersion") as? String) ?? "0"

        return SparkleyConfiguration(
            feedURL: feedURL,
            channel: channel,
            currentVersion: BuildVersion(current)
        )
    }
}
