import Foundation

/// One build offered by an `appcast-device.xml` feed.
public struct SparkleyUpdate: Sendable, Hashable, Identifiable {
    /// `sparkle:version` — the build number.
    public let version: BuildVersion

    /// `sparkle:shortVersionString` — the marketing version, when published.
    public let shortVersion: String?

    public let title: String?

    /// `sparkle:channel`. Nil means the default channel.
    public let channel: String?

    /// `<description>`, as published: HTML, usually inside CDATA.
    public let releaseNotesHTML: String?

    /// Minimum OS the build declares, if any.
    public let minimumSystemVersion: String?

    public let publishedAt: Date?

    /// Absolute URL of the `.ipa`, resolved against the feed URL.
    public let artifactURL: URL

    public let guid: String?

    /// `<enclosure length>` in bytes, when the publisher set it.
    public var artifactLength: Int64? = nil

    public var id: String { guid ?? "\(version.raw)-\(artifactURL.absoluteString)" }

    /// "1.2.0 (42)", or just the build number when no marketing version exists.
    public var displayVersion: String {
        guard let shortVersion else { return version.raw }

        return "\(shortVersion) (\(version.raw))"
    }

    /// Release notes with tags removed, for somewhere that cannot render HTML.
    ///
    /// The feed is published by CI we do not control, so the notes are never
    /// handed to a web view as trusted markup.
    public var releaseNotesText: String {
        guard let releaseNotesHTML else { return "" }

        var text = releaseNotesHTML
        for (pattern, replacement) in [
            ("<li[^>]*>", "\n• "),
            ("</(p|div|h[1-6]|ul|ol|li)>", "\n"),
            ("<br[^>]*>", "\n"),
            ("<[^>]+>", ""),
        ] {
            text = text.replacingOccurrences(
                of: pattern,
                with: replacement,
                options: [.regularExpression, .caseInsensitive]
            )
        }

        return text
            .replacingOccurrences(of: "&amp;", with: "&")
            .replacingOccurrences(of: "&lt;", with: "<")
            .replacingOccurrences(of: "&gt;", with: ">")
            .replacingOccurrences(of: "&quot;", with: "\"")
            .replacingOccurrences(of: "&#39;", with: "'")
            .replacingOccurrences(of: "&nbsp;", with: " ")
            .split(separator: "\n", omittingEmptySubsequences: false)
            .map { $0.trimmingCharacters(in: .whitespaces) }
            .joined(separator: "\n")
            .replacingOccurrences(of: "\n{3,}", with: "\n\n", options: .regularExpression)
            .trimmingCharacters(in: .whitespacesAndNewlines)
    }
}
