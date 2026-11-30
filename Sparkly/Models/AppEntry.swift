import Foundation

struct AppEntry: Codable, Sendable, Identifiable, Hashable {
    let id: String
    let name: String
    let icon: URL?
    let platform: Platform
    /// Feed of desktop-installable builds — simulator zips, or emulator APKs.
    ///
    /// Optional, because an app can publish hardware builds only: an ad-hoc
    /// iOS app distributed to testers often has no simulator feed at all. An
    /// entry needs at least one of the two feeds to be worth listing.
    let appcastURL: URL?

    /// Feed of device-signed builds (ad-hoc IPAs) for physical hardware.
    /// Absent, the app only offers simulator builds.
    let deviceAppcastURL: URL?

    /// Every feed this entry publishes, with the flavor each one carries.
    ///
    /// The flavor comes from which field a feed arrived in, so the same URL
    /// must never be put in both — its builds would be offered as simulator
    /// installs as well, and a simulator cannot run a signed IPA.
    var feeds: [(url: URL, flavor: BuildFlavor)] {
        var result: [(url: URL, flavor: BuildFlavor)] = []
        if let appcastURL { result.append((appcastURL, .simulator)) }
        if let deviceAppcastURL { result.append((deviceAppcastURL, .device)) }
        return result
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case icon
        case platform
        case appcastURL
        case deviceAppcastURL
    }

    /// Identity of an entry within an index.
    ///
    /// `id` is the real bundle identifier — it is what gets passed to
    /// `simctl launch --bundleID` and friends — and it is deliberately NOT
    /// unique on its own: shipping the same reverse-DNS id on iOS and Android
    /// is normal. Anything that looks an entry up, or derives a cache or
    /// download key from one, keys on this instead.
    ///
    /// Safe to use as a single path component.
    var key: String { "\(platform.rawValue)-\(id)" }

    /// Stable key for one build of this app, across platforms and flavors.
    func downloadID(for item: AppcastItem) -> String {
        "\(key)-\(item.id)"
    }

    init(id: String, name: String, icon: URL?, platform: Platform, appcastURL: URL?, deviceAppcastURL: URL? = nil) {
        self.id = id
        self.name = name
        self.icon = icon
        self.platform = platform
        self.appcastURL = appcastURL
        self.deviceAppcastURL = deviceAppcastURL
    }
}
