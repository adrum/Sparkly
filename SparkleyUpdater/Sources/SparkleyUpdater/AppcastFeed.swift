import Foundation

/// A parsed `appcast-device.xml`.
///
/// Pure, dependency-free, and always compiled — only the networking and the
/// install hand-off are gated behind `SPARKLEY_ENABLED`, so these rules stay
/// testable in any configuration.
public struct AppcastFeed: Sendable {
    public let title: String?

    /// Every usable item, already in the spec's display order.
    public let updates: [SparkleyUpdate]

    public enum ParseError: Error, Sendable {
        case notXML
        case noChannel
    }

    /// - Parameter feedURL: used to resolve relative enclosure URLs, which is
    ///   the form the spec prefers.
    public static func parse(_ data: Data, feedURL: URL) throws -> AppcastFeed {
        let delegate = Delegate(feedURL: feedURL)
        let parser = XMLParser(data: data)
        parser.delegate = delegate
        parser.shouldProcessNamespaces = false

        guard parser.parse() else { throw ParseError.notXML }
        guard delegate.sawChannel else { throw ParseError.noChannel }

        return AppcastFeed(title: delegate.channelTitle, updates: ordered(delegate.updates))
    }

    /// Numeric `sparkle:version` descending, `pubDate` breaking ties only, and
    /// anything without an orderable version last.
    ///
    /// `pubDate` is never the primary key: backfilled uploads lie about it.
    static func ordered(_ updates: [SparkleyUpdate]) -> [SparkleyUpdate] {
        updates.sorted { lhs, rhs in
            if lhs.version.isNumeric != rhs.version.isNumeric {
                return lhs.version.isNumeric
            }

            if lhs.version != rhs.version {
                return lhs.version > rhs.version
            }

            switch (lhs.publishedAt, rhs.publishedAt) {
            case let (l?, r?) where l != r:
                return l > r
            case (nil, _?):
                return false
            case (_?, nil):
                return true
            default:
                return false
            }
        }
    }

    /// The newest build on `channel`.
    ///
    /// An item with no `sparkle:channel` is on the default channel and is
    /// always eligible; a named channel only matches a request for that same
    /// channel, so a `beta` build never reaches someone who did not ask.
    public func newestUpdate(channel: String?) -> SparkleyUpdate? {
        updates.first { $0.isOn(channel: channel) }
    }

    /// Every build on `channel`, newest first.
    public func updates(channel: String?) -> [SparkleyUpdate] {
        updates.filter { $0.isOn(channel: channel) }
    }
}

extension SparkleyUpdate {
    /// Whether this build should be offered to someone on `channel`.
    func isOn(channel requested: String?) -> Bool {
        guard let mine = channel, !mine.isEmpty else {
            // No channel on the item: the default channel, open to everyone.
            return true
        }

        guard let requested, !requested.isEmpty else { return false }

        return mine.compare(requested, options: .caseInsensitive) == .orderedSame
    }
}

// MARK: - XMLParser

private final class Delegate: NSObject, XMLParserDelegate {
    private let feedURL: URL

    var channelTitle: String?
    var updates: [SparkleyUpdate] = []
    var sawChannel = false

    private var inItem = false
    private var inChannel = false
    private var elementPath: [String] = []
    private var text = ""

    /// Fields of the item being read.
    private var version: String?
    private var shortVersion: String?
    private var title: String?
    private var channel: String?
    private var releaseNotes: String?
    private var minimumSystemVersion: String?
    private var pubDate: Date?
    private var guid: String?
    private var enclosureURL: URL?
    private var enclosureLength: Int64?

    /// RFC 2822, which is what `<pubDate>` carries.
    private static let pubDateFormatter: DateFormatter = {
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: "en_US_POSIX")
        formatter.dateFormat = "EEE, dd MMM yyyy HH:mm:ss Z"
        return formatter
    }()

    init(feedURL: URL) {
        self.feedURL = feedURL
    }

    func parser(
        _ parser: XMLParser,
        didStartElement elementName: String,
        namespaceURI: String?,
        qualifiedName qName: String?,
        attributes attributeDict: [String: String] = [:]
    ) {
        elementPath.append(elementName)
        text = ""

        switch elementName {
        case "channel":
            inChannel = true
            sawChannel = true

        case "item":
            inItem = true
            resetItem()

        case "enclosure" where inItem:
            if let url = attributeDict["url"] {
                // Relative is the spec's preferred form, and resolves against
                // the feed's own location.
                enclosureURL = URL(string: url, relativeTo: feedURL)?.absoluteURL
            }

            enclosureLength = attributeDict["length"].flatMap { Int64($0) }.flatMap { $0 > 0 ? $0 : nil }

            // Sparkle allows the version on the enclosure, and it wins there.
            if let attribute = attributeDict["sparkle:version"], !attribute.isEmpty {
                version = attribute
            }
            if let attribute = attributeDict["sparkle:shortVersionString"], !attribute.isEmpty {
                shortVersion = attribute
            }

        default:
            break
        }
    }

    func parser(_ parser: XMLParser, foundCharacters string: String) {
        text += string
    }

    func parser(_ parser: XMLParser, foundCDATA CDATABlock: Data) {
        text += String(data: CDATABlock, encoding: .utf8) ?? ""
    }

    func parser(
        _ parser: XMLParser,
        didEndElement elementName: String,
        namespaceURI: String?,
        qualifiedName qName: String?
    ) {
        defer {
            if !elementPath.isEmpty { elementPath.removeLast() }
            text = ""
        }

        let value = text.trimmingCharacters(in: .whitespacesAndNewlines)

        if inItem {
            switch elementName {
            case "sparkle:version" where !value.isEmpty:
                // Only if the enclosure did not already supply one.
                if version == nil { version = value }
            case "sparkle:shortVersionString" where !value.isEmpty:
                if shortVersion == nil { shortVersion = value }
            case "sparkle:channel":
                channel = value.isEmpty ? nil : value
            case "sparkle:minimumSystemVersion":
                minimumSystemVersion = value.isEmpty ? nil : value
            case "title":
                title = value.isEmpty ? nil : value
            case "description":
                releaseNotes = value.isEmpty ? nil : value
            case "guid":
                guid = value.isEmpty ? nil : value
            case "pubDate":
                pubDate = Self.pubDateFormatter.date(from: value)
            case "item":
                finishItem()
            default:
                break
            }

            return
        }

        if inChannel, elementName == "title", channelTitle == nil, !value.isEmpty {
            channelTitle = value
        }
    }

    private func finishItem() {
        inItem = false

        // An item without both a version and an enclosure is not installable,
        // so it is skipped rather than surfaced as a broken offer.
        guard let version, let enclosureURL else {
            resetItem()
            return
        }

        updates.append(
            SparkleyUpdate(
                version: BuildVersion(version),
                shortVersion: shortVersion,
                title: title,
                channel: channel,
                releaseNotesHTML: releaseNotes,
                minimumSystemVersion: minimumSystemVersion,
                publishedAt: pubDate,
                artifactURL: enclosureURL,
                guid: guid,
                artifactLength: enclosureLength
            )
        )

        resetItem()
    }

    private func resetItem() {
        version = nil
        shortVersion = nil
        title = nil
        channel = nil
        releaseNotes = nil
        minimumSystemVersion = nil
        pubDate = nil
        guid = nil
        enclosureURL = nil
        enclosureLength = nil
    }
}
