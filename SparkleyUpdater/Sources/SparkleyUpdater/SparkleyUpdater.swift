import Foundation
import os

#if canImport(UIKit)
import UIKit
#endif

/// Checks an `appcast-device.xml` for a newer ad-hoc build and hands the
/// install off to iOS.
///
/// Everything that touches the network or `itms-services` is compiled out
/// unless `SPARKLEY_ENABLED` is defined, so a release build carries no
/// self-update code. With it compiled out `checkForUpdate()` answers nil and
/// `install(_:)` does nothing — call sites need no `#if` of their own.
public actor SparkleyUpdater {
    /// Shared instance configured from Info.plist. Nil when the app has no
    /// `SparkleyFeedURL`, which is the opt-out.
    public static let shared: SparkleyUpdater? = {
        guard let configuration = SparkleyConfiguration.fromBundle() else { return nil }

        return SparkleyUpdater(configuration: configuration)
    }()

    public private(set) var configuration: SparkleyConfiguration

    private let session: URLSession
    private let log = Logger(subsystem: "dev.sparkley.updater", category: "updates")
    private var lastCheck: Date?

    /// Set once an install has been handed to iOS, so a second prompt cannot
    /// fire while the system confirmation sheet is up.
    private var didStartInstall = false

    public init(configuration: SparkleyConfiguration, session: URLSession = .shared) {
        self.configuration = configuration
        self.session = session
    }

    public func update(configuration: SparkleyConfiguration) {
        self.configuration = configuration
    }

    /// The newest build on this app's channel that is higher than its own
    /// `CFBundleVersion`, or nil when there is nothing to offer.
    ///
    /// Never throws: a feed that cannot be reached is a normal condition for an
    /// internal host (off the VPN, a `.test` domain, an expired certificate),
    /// and an app should not be told about it mid-launch.
    public func checkForUpdate() async -> SparkleyUpdate? {
        #if SPARKLEY_ENABLED
        guard !didStartInstall else { return nil }

        do {
            let feed = try await fetchFeed()

            guard let newest = feed.newestUpdate(channel: configuration.channel) else {
                log.debug("No builds on channel \(self.configuration.channel ?? "default", privacy: .public)")
                return nil
            }

            guard newest.version > configuration.currentVersion else {
                log.debug("Up to date at build \(self.configuration.currentVersion.raw, privacy: .public)")
                return nil
            }

            log.info("Build \(newest.version.raw, privacy: .public) available")

            return newest
        } catch {
            // Deliberately quiet: logged, never surfaced, never thrown.
            log.debug("Update check failed: \(error.localizedDescription, privacy: .public)")
            return nil
        }
        #else
        return nil
        #endif
    }

    /// As `checkForUpdate()`, but does nothing if it ran recently.
    ///
    /// Suitable for a foreground notification, which can fire repeatedly as the
    /// user moves between apps.
    public func checkForUpdateIfDue() async -> SparkleyUpdate? {
        #if SPARKLEY_ENABLED
        if let lastCheck, Date().timeIntervalSince(lastCheck) < configuration.minimumCheckInterval {
            return nil
        }

        lastCheck = Date()

        return await checkForUpdate()
        #else
        return nil
        #endif
    }

    /// Hands the build to iOS to install.
    ///
    /// iOS shows its own confirmation and then **terminates the app** to
    /// install over it. There is no silent install and no completion to wait
    /// for, so treat a `true` result as "the system took it from here".
    @discardableResult
    public func install(_ update: SparkleyUpdate) async -> Bool {
        #if SPARKLEY_ENABLED
        guard let manifestURL = configuration.manifestURL(update) else {
            log.error("No manifest URL for build \(update.version.raw, privacy: .public)")
            return false
        }

        // iOS silently refuses a manifest that is not served over HTTPS.
        guard manifestURL.scheme?.lowercased() == "https" else {
            log.error("Manifest must be served over HTTPS; got \(manifestURL.scheme ?? "none", privacy: .public)")
            return false
        }

        guard
            let encoded = manifestURL.absoluteString
                .addingPercentEncoding(withAllowedCharacters: .alphanumerics),
            let installURL = URL(string: "itms-services://?action=download-manifest&url=\(encoded)")
        else {
            log.error("Could not build an itms-services URL")
            return false
        }

        didStartInstall = true

        return await openInstallURL(installURL)
        #else
        return false
        #endif
    }

    #if SPARKLEY_ENABLED
    private func fetchFeed() async throws -> AppcastFeed {
        var request = URLRequest(url: configuration.feedURL)
        request.timeoutInterval = 10
        // The feed is small and changes often; a stale cache would hide a build.
        request.cachePolicy = .reloadIgnoringLocalCacheData

        let (data, response) = try await session.data(for: request)

        if let http = response as? HTTPURLResponse, !(200 ..< 300).contains(http.statusCode) {
            throw URLError(.badServerResponse)
        }

        return try AppcastFeed.parse(data, feedURL: configuration.feedURL)
    }

    private func openInstallURL(_ url: URL) async -> Bool {
        #if canImport(UIKit) && !os(macOS)
        return await MainActor.run {
            guard UIApplication.shared.canOpenURL(url) else {
                self.log.error("itms-services is not available on this device")
                return false
            }

            UIApplication.shared.open(url)
            return true
        }
        #else
        log.debug("Install is only available on iOS; would open \(url.absoluteString, privacy: .public)")
        return false
        #endif
    }
    #endif
}
