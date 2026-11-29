import Foundation

struct AppEntry: Codable, Sendable, Identifiable, Hashable {
    let id: String
    let name: String
    let icon: URL?
    let platform: Platform
    let appcastURL: URL
    /// Feed of device-signed builds (ad-hoc IPAs) for physical hardware.
    /// Absent, the app only offers simulator builds.
    let deviceAppcastURL: URL?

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

    init(id: String, name: String, icon: URL?, platform: Platform, appcastURL: URL, deviceAppcastURL: URL? = nil) {
        self.id = id
        self.name = name
        self.icon = icon
        self.platform = platform
        self.appcastURL = appcastURL
        self.deviceAppcastURL = deviceAppcastURL
    }
}
