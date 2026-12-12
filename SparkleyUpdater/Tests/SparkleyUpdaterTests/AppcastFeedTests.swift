import Foundation
import Testing

@testable import SparkleyUpdater

private let feedURL = URL(string: "https://builds.example.com/apps/sparkley-demo/appcast-device.xml")!

private func feed(items: String) throws -> AppcastFeed {
    let xml = """
    <?xml version="1.0" encoding="utf-8"?>
    <rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
      <channel>
        <title>Test Feed</title>
        \(items)
      </channel>
    </rss>
    """

    return try AppcastFeed.parse(Data(xml.utf8), feedURL: feedURL)
}

private func item(
    version: String,
    short: String? = "1.0.0",
    channel: String? = nil,
    pubDate: String? = nil,
    file: String = "App.ipa"
) -> String {
    var body = "<sparkle:version>\(version)</sparkle:version>"
    if let short { body += "<sparkle:shortVersionString>\(short)</sparkle:shortVersionString>" }
    if let channel { body += "<sparkle:channel>\(channel)</sparkle:channel>" }
    if let pubDate { body += "<pubDate>\(pubDate)</pubDate>" }

    return "<item>\(body)<enclosure url=\"app/\(file)\" length=\"10\" /></item>"
}

// MARK: - The real published feed

@Test func parsesTheRealDemoFeed() throws {
    let url = Bundle.module.url(forResource: "Fixtures/sparkley-demo", withExtension: "xml")
    let data = try Data(contentsOf: try #require(url))

    let parsed = try AppcastFeed.parse(data, feedURL: feedURL)

    #expect(parsed.title == "Sparkley Demo — iOS Device")
    #expect(parsed.updates.count == 2)

    let newest = try #require(parsed.updates.first)

    #expect(newest.version == BuildVersion("42"))
    #expect(newest.shortVersion == "1.2.0")
    #expect(newest.displayVersion == "1.2.0 (42)")
    #expect(newest.channel == "beta")
    #expect(newest.minimumSystemVersion == "17.0")
    #expect(newest.guid == "sparkley-demo-ios-device-42")
    #expect(newest.publishedAt != nil)
    #expect(newest.artifactLength == 1342)

    // Relative enclosures resolve against the feed's own location.
    #expect(
        newest.artifactURL.absoluteString
            == "https://builds.example.com/apps/sparkley-demo/app/SparkleyDemo-1.2.0-42.ipa"
    )

    // CDATA release notes survive, and flatten for a plain alert.
    #expect(newest.releaseNotesHTML?.contains("<li>") == true)
    #expect(newest.releaseNotesText.contains("• Added the thing everyone asked for."))
    #expect(!newest.releaseNotesText.contains("<"))
}

@Test func derivesTheSiblingManifestForTheRealFeed() throws {
    let url = Bundle.module.url(forResource: "Fixtures/sparkley-demo", withExtension: "xml")
    let parsed = try AppcastFeed.parse(try Data(contentsOf: try #require(url)), feedURL: feedURL)
    let newest = try #require(parsed.updates.first)

    #expect(
        SparkleyConfiguration.siblingManifestURL(newest)?.absoluteString
            == "https://builds.example.com/apps/sparkley-demo/app/SparkleyDemo-1.2.0-42.plist"
    )
}

// MARK: - Ordering

@Test func ordersByNumericVersionNotLexically() throws {
    let parsed = try feed(items: item(version: "9") + item(version: "10") + item(version: "2"))

    #expect(parsed.updates.map(\.version.raw) == ["10", "9", "2"])
}

@Test func usesPubDateOnlyToBreakVersionTies() throws {
    // Same version, different dates: the newer date wins.
    let parsed = try feed(
        items: item(version: "7", pubDate: "Mon, 17 Nov 2026 09:15:00 +0000", file: "Old.ipa")
            + item(version: "7", pubDate: "Sat, 29 Nov 2026 12:00:00 +0000", file: "New.ipa")
    )

    #expect(parsed.updates.first?.artifactURL.lastPathComponent == "New.ipa")
}

@Test func neverLetsPubDateOverrideVersion() throws {
    // An older build backfilled with a newer date must not jump the queue.
    let parsed = try feed(
        items: item(version: "1", pubDate: "Sat, 29 Nov 2026 12:00:00 +0000")
            + item(version: "50", pubDate: "Mon, 17 Nov 2026 09:15:00 +0000")
    )

    #expect(parsed.updates.map(\.version.raw) == ["50", "1"])
}

@Test func sortsUnorderableVersionsLast() throws {
    let parsed = try feed(items: item(version: "nightly") + item(version: "5"))

    #expect(parsed.updates.map(\.version.raw) == ["5", "nightly"])
}

// MARK: - Skipping

@Test func skipsItemsThatCannotBeInstalled() throws {
    let parsed = try feed(
        items: """
        <item><sparkle:version>1</sparkle:version></item>
        <item><enclosure url="app/NoVersion.ipa" /></item>
        \(item(version: "3"))
        """
    )

    #expect(parsed.updates.map(\.version.raw) == ["3"])
}

@Test func readsAVersionOffTheEnclosureAndLetsItWin() throws {
    let parsed = try feed(
        items: """
        <item>
          <sparkle:version>1</sparkle:version>
          <enclosure url="app/App.ipa" sparkle:version="2" sparkle:shortVersionString="9.9.9" />
        </item>
        """
    )

    #expect(parsed.updates.first?.version == BuildVersion("2"))
    #expect(parsed.updates.first?.shortVersion == "9.9.9")
}

@Test func rejectsNonXML() {
    #expect(throws: (any Error).self) {
        try AppcastFeed.parse(Data("<rss><channel><item>".utf8), feedURL: feedURL)
    }
}

// MARK: - Channels

@Test func defaultChannelSeesOnlyUnchannelledBuilds() throws {
    let parsed = try feed(items: item(version: "10", channel: "beta") + item(version: "5"))

    #expect(parsed.newestUpdate(channel: nil)?.version == BuildVersion("5"))
}

@Test func namedChannelSeesItsOwnBuildsAndTheDefault() throws {
    let parsed = try feed(
        items: item(version: "10", channel: "beta")
            + item(version: "8", channel: "nightly")
            + item(version: "5")
    )

    #expect(parsed.updates(channel: "beta").map(\.version.raw) == ["10", "5"])
    #expect(parsed.newestUpdate(channel: "beta")?.version == BuildVersion("10"))
}

@Test func channelMatchingIgnoresCase() throws {
    let parsed = try feed(items: item(version: "10", channel: "Beta"))

    #expect(parsed.newestUpdate(channel: "beta")?.version == BuildVersion("10"))
}

@Test func unknownChannelFallsBackToTheDefaultChannel() throws {
    let parsed = try feed(items: item(version: "10", channel: "beta") + item(version: "5"))

    #expect(parsed.newestUpdate(channel: "does-not-exist")?.version == BuildVersion("5"))
}
