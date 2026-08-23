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

    init(id: String, name: String, icon: URL?, platform: Platform, appcastURL: URL, deviceAppcastURL: URL? = nil) {
        self.id = id
        self.name = name
        self.icon = icon
        self.platform = platform
        self.appcastURL = appcastURL
        self.deviceAppcastURL = deviceAppcastURL
    }
}
