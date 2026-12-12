import Foundation
import SparkleyUpdater

/// Everything about handing a build to iOS, kept free of UIKit so it is testable.
enum Installer {
    enum Problem: LocalizedError, Equatable {
        case insecureManifest(URL)
        case requiresNewerOS(String)

        var errorDescription: String? {
            switch self {
            case .insecureManifest(let url):
                "iOS only installs from https. This build's manifest is at \(url.absoluteString)."
            case .requiresNewerOS(let minimum):
                "This build needs iOS \(minimum) or later."
            }
        }
    }

    /// The manifest beside the IPA, same basename: what a static host serves,
    /// and what the apps site's publish script writes.
    static func manifestURL(for build: SparkleyUpdate) -> URL? {
        SparkleyConfiguration.siblingManifestURL(build)
    }

    /// `itms-services://?action=download-manifest&url=…`, or the reason iOS
    /// would silently ignore it.
    static func installURL(
        for build: SparkleyUpdate,
        systemVersion: OperatingSystemVersion = ProcessInfo.processInfo.operatingSystemVersion
    ) -> Result<URL, Problem> {
        if let minimum = build.minimumSystemVersion, !supports(minimum, on: systemVersion) {
            return .failure(.requiresNewerOS(minimum))
        }

        guard let manifest = manifestURL(for: build) else {
            return .failure(.insecureManifest(build.artifactURL))
        }

        // Plain http does nothing at all on iOS: no prompt, no error.
        guard manifest.scheme?.lowercased() == "https" else {
            return .failure(.insecureManifest(manifest))
        }

        // The manifest URL rides inside a query value, so everything but the
        // unreserved characters is escaped.
        let unreserved = CharacterSet(charactersIn: "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~")
        let encoded = manifest.absoluteString.addingPercentEncoding(withAllowedCharacters: unreserved) ?? ""

        guard let url = URL(string: "itms-services://?action=download-manifest&url=\(encoded)") else {
            return .failure(.insecureManifest(manifest))
        }

        return .success(url)
    }

    /// Whether `minimum` (e.g. "17.0") is satisfied by `version`.
    static func supports(
        _ minimum: String,
        on version: OperatingSystemVersion = ProcessInfo.processInfo.operatingSystemVersion
    ) -> Bool {
        let parts = minimum.split(separator: ".").map { Int($0) ?? 0 }
        let required = [parts.first ?? 0, parts.count > 1 ? parts[1] : 0, parts.count > 2 ? parts[2] : 0]
        let current = [version.majorVersion, version.minorVersion, version.patchVersion]

        for (have, need) in zip(current, required) where have != need {
            return have > need
        }

        return true
    }

    /// This app's own `CFBundleVersion`.
    static var currentBuild: BuildVersion {
        BuildVersion(Bundle.main.object(forInfoDictionaryKey: "CFBundleVersion") as? String ?? "0")
    }

    static var currentDisplayVersion: String {
        let short = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String
        return short.map { "\($0) (\(currentBuild.raw))" } ?? currentBuild.raw
    }
}
