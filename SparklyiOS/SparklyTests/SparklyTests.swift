import Foundation
import SparklyUpdater
import Testing
@testable import Sparkly

private let iOS17 = OperatingSystemVersion(majorVersion: 17, minorVersion: 4, patchVersion: 0)

private func build(_ ipa: String, minimum: String? = nil) throws -> SparklyUpdate {
    let xml = """
    <rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle"><channel>
      <item>
        <sparkle:version>7</sparkle:version>
        \(minimum.map { "<sparkle:minimumSystemVersion>\($0)</sparkle:minimumSystemVersion>" } ?? "")
        <enclosure url="\(ipa)" length="2048" />
      </item>
    </channel></rss>
    """
    let feed = try AppcastFeed.parse(Data(xml.utf8), feedURL: URL(string: "https://apps.example.com/apps/demo/appcast-device.xml")!)
    return try #require(feed.updates.first)
}

@Test func decodesTheAppsSiteIndexAndSkipsUnknownEntries() throws {
    let json = """
    {
      "version": 1,
      "title": "Builds",
      "apps": [
        { "id": "com.example.scout", "slug": "scout", "name": "Scout",
          "icon": "https://apps.example.com/apps/scout/icon.png", "platform": "ios",
          "deviceAppcastURL": "https://apps.example.com/apps/scout/appcast-device.xml" },
        { "id": "com.example.sim", "name": "Sim Only", "icon": null, "platform": "ios",
          "appcastURL": "https://apps.example.com/apps/sim/appcast.xml" },
        { "id": "com.example.tv", "name": "TV", "platform": "tvos",
          "deviceAppcastURL": "https://apps.example.com/apps/tv/appcast-device.xml" },
        { "name": "Broken" }
      ]
    }
    """

    let index = try JSONDecoder().decode(DirectoryIndex.self, from: Data(json.utf8))

    #expect(index.title == "Builds")
    #expect(index.deviceEnrollmentURL == nil)
    #expect(index.apps.count == 3)
    #expect(index.apps.filter(\.isInstallableOnDevice).map(\.id) == ["com.example.scout"])
}

@Test func readsTheDeviceEnrollmentURLOnlyWhenItIsHTTPS() throws {
    func decode(_ value: String) throws -> URL? {
        let json = #"{ "version": 1, "deviceEnrollmentURL": "\#(value)", "apps": [] }"#
        return try JSONDecoder().decode(DirectoryIndex.self, from: Data(json.utf8)).deviceEnrollmentURL
    }

    #expect(try decode("https://builds.example.com/devices/enroll")?.absoluteString == "https://builds.example.com/devices/enroll")
    #expect(try decode("http://builds.example.com/devices/enroll") == nil)
}

@Test func installURLPointsAtTheSiblingManifest() throws {
    let url = try Installer.installURL(for: build("app/Demo-1.0-7.ipa"), systemVersion: iOS17).get()

    #expect(url.absoluteString == "itms-services://?action=download-manifest&url=https%3A%2F%2Fapps.example.com%2Fapps%2Fdemo%2Fapp%2FDemo-1.0-7.plist")
}

@Test func refusesAPlainHTTPManifest() throws {
    let result = Installer.installURL(for: try build("http://insecure.example.com/Demo.ipa"), systemVersion: iOS17)

    guard case .failure(.insecureManifest) = result else {
        Issue.record("expected an insecure-manifest failure, got \(result)")
        return
    }
}

@Test func refusesABuildForANewerOS() throws {
    let result = Installer.installURL(for: try build("app/Demo.ipa", minimum: "26.0"), systemVersion: iOS17)

    #expect(result == .failure(.requiresNewerOS("26.0")))
}

@Test func comparesMinimumSystemVersions() {
    #expect(Installer.supports("17.0", on: iOS17))
    #expect(Installer.supports("17.4", on: iOS17))
    #expect(Installer.supports("17", on: iOS17))
    #expect(!Installer.supports("17.4.1", on: iOS17))
    #expect(!Installer.supports("18.0", on: iOS17))
}

@MainActor
@Test func addingASiteRootLooksForItsIndex() throws {
    let defaults = try #require(UserDefaults(suiteName: "SparklyTests-\(UUID().uuidString)"))
    let store = DirectoryStore(defaults: defaults)

    #expect(store.sources.isEmpty)
    #expect(store.addSource("builds.example.com"))
    #expect(store.sources.map(\.absoluteString) == ["https://builds.example.com/sparkly-index.json"])
    #expect(!store.addSource("https://builds.example.com/sparkly-index.json"))

    // Removing the last one leaves none: nothing is bundled to fall back on.
    store.removeSources(at: [0])
    #expect(store.sources.isEmpty)
}

@MainActor
@Test func editingASourceRenamesItAndMovesItInPlace() throws {
    let defaults = try #require(UserDefaults(suiteName: "SparklyTests-\(UUID().uuidString)"))
    let store = DirectoryStore(defaults: defaults)
    store.addSource("one.example.com")
    store.addSource("two.example.com")
    let one = store.sources[0]

    #expect(store.updateSource(one, name: "  Team Builds ", address: "three.example.com"))
    let three = try #require(URL(string: "https://three.example.com/sparkly-index.json"))
    #expect(store.sources.first == three)
    #expect(store.displayName(for: three) == "Team Builds")

    // Another source's address is taken, and a blank name goes back to the host.
    #expect(!store.updateSource(three, name: "", address: "two.example.com"))
    #expect(store.updateSource(three, name: "", address: three.absoluteString))
    #expect(store.displayName(for: three) == "three.example.com")

    // It all survives a relaunch.
    store.updateSource(three, name: "Team", address: three.absoluteString)
    let reloaded = DirectoryStore(defaults: defaults)
    #expect(reloaded.sources.count == 2)
    #expect(reloaded.displayName(for: three) == "Team")
}

@MainActor
@Test func hiddenFeedsLeaveTheSidebarUntilShownAgain() throws {
    let defaults = try #require(UserDefaults(suiteName: "SparklyTests-\(UUID().uuidString)"))
    let store = DirectoryStore(defaults: defaults)
    store.addSource("one.example.com")
    store.addSource("two.example.com")
    let (one, two) = (store.sources[0], store.sources[1])

    store.setVisible(false, for: one)
    #expect(store.visibleSources == [two])
    #expect(DirectoryStore(defaults: defaults).visibleSources == [two])

    // Editing keeps it hidden; removing forgets it.
    store.updateSource(one, name: "", address: "uno.example.com")
    let uno = store.sources[0]
    #expect(!store.isVisible(uno))

    store.showAllSources()
    #expect(store.visibleSources == [uno, two])

    store.setVisible(false, for: uno)
    store.removeSource(uno)
    #expect(store.hiddenSources.isEmpty)
    #expect(store.visibleSources == [two])
}

/// Serves only the old index file name, like a site published before the rename.
private final class LegacySiteProtocol: URLProtocol, @unchecked Sendable {
    override class func canInit(with request: URLRequest) -> Bool { true }
    override class func canonicalRequest(for request: URLRequest) -> URLRequest { request }
    override func stopLoading() {}

    override func startLoading() {
        guard let url = request.url else { return }
        let isLegacy = url.lastPathComponent == "sparkley-index.json"
        let body = isLegacy ? Data(#"{"version":1,"title":"Old Site","apps":[]}"#.utf8) : Data()
        let response = HTTPURLResponse(url: url, statusCode: isLegacy ? 200 : 404, httpVersion: nil, headerFields: nil)!
        client?.urlProtocol(self, didReceive: response, cacheStoragePolicy: .notAllowed)
        client?.urlProtocol(self, didLoad: body)
        client?.urlProtocolDidFinishLoading(self)
    }
}

@Test func aSiteWithOnlyTheOldIndexNameStillLoads() async throws {
    let configuration = URLSessionConfiguration.ephemeral
    configuration.protocolClasses = [LegacySiteProtocol.self]
    let client = DirectoryClient(session: URLSession(configuration: configuration))

    let index = try await client.index(at: try #require(URL(string: "https://builds.example.com/sparkly-index.json")))

    #expect(index.title == "Old Site")
}
