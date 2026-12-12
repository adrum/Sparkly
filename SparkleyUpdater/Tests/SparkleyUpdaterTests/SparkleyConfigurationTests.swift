import Foundation
import Testing

@testable import SparkleyUpdater

/// Stands in for a host app's Info.plist.
private final class StubBundle: Bundle, @unchecked Sendable {
    private let values: [String: Any]

    init(values: [String: Any]) {
        self.values = values
        super.init()
    }

    override func object(forInfoDictionaryKey key: String) -> Any? {
        values[key]
    }
}

@Test func readsTheFeedURLChannelAndBuildFromInfoPlist() throws {
    let configuration = SparkleyConfiguration.fromBundle(
        StubBundle(values: [
            "SparkleyFeedURL": "https://builds.example.com/apps/sparkley-demo/appcast-device.xml",
            "SparkleyChannel": "beta",
            "CFBundleVersion": "38",
        ])
    )

    let resolved = try #require(configuration)

    #expect(resolved.feedURL.absoluteString == "https://builds.example.com/apps/sparkley-demo/appcast-device.xml")
    #expect(resolved.channel == "beta")
    #expect(resolved.currentVersion == BuildVersion("38"))
}

@Test func noFeedURLMeansTheAppOptedOut() {
    #expect(SparkleyConfiguration.fromBundle(StubBundle(values: ["CFBundleVersion": "1"])) == nil)
    #expect(SparkleyConfiguration.fromBundle(StubBundle(values: ["SparkleyFeedURL": "   "])) == nil)
}

@Test func anAbsentChannelIsTheDefaultChannel() throws {
    let configuration = try #require(
        SparkleyConfiguration.fromBundle(
            StubBundle(values: [
                "SparkleyFeedURL": "https://example.test/appcast-device.xml",
                "SparkleyChannel": "",
                "CFBundleVersion": "1",
            ])
        )
    )

    #expect(configuration.channel == nil)
}

@Test func missingBuildNumberSortsBelowEveryPublishedBuild() throws {
    let configuration = try #require(
        SparkleyConfiguration.fromBundle(
            StubBundle(values: ["SparkleyFeedURL": "https://example.test/appcast-device.xml"])
        )
    )

    // "0" rather than something unorderable, so a published build still wins.
    #expect(configuration.currentVersion == BuildVersion("0"))
    #expect(BuildVersion("1") > configuration.currentVersion)
}

@Test func manifestSitsBesideTheArtifactWithTheSameBasename() {
    let update = SparkleyUpdate(
        version: BuildVersion("42"),
        shortVersion: "1.2.0",
        title: nil,
        channel: nil,
        releaseNotesHTML: nil,
        minimumSystemVersion: nil,
        publishedAt: nil,
        artifactURL: URL(string: "https://builds.example.com/apps/demo/app/Demo-1.2.0-42.ipa")!,
        guid: nil
    )

    #expect(
        SparkleyConfiguration.siblingManifestURL(update)?.absoluteString
            == "https://builds.example.com/apps/demo/app/Demo-1.2.0-42.plist"
    )
}

@Test func theManifestRuleCanBeReplaced() {
    let configuration = SparkleyConfiguration(
        feedURL: URL(string: "https://example.test/appcast-device.xml")!,
        currentVersion: BuildVersion("1"),
        manifestURL: { _ in URL(string: "https://example.test/custom/manifest.plist") }
    )

    let update = SparkleyUpdate(
        version: BuildVersion("2"),
        shortVersion: nil,
        title: nil,
        channel: nil,
        releaseNotesHTML: nil,
        minimumSystemVersion: nil,
        publishedAt: nil,
        artifactURL: URL(string: "https://example.test/app/A.ipa")!,
        guid: nil
    )

    #expect(configuration.manifestURL(update)?.absoluteString == "https://example.test/custom/manifest.plist")
}
