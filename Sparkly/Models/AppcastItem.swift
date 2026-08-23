import Foundation

/// Whether a build runs on a simulator or on signed hardware. Simulator zips
/// hold unsigned .app bundles; device builds are ad-hoc-signed IPAs, and the
/// two are not interchangeable.
enum BuildFlavor: String, Sendable, Hashable {
    case simulator
    case device

    var displayName: String {
        switch self {
        case .simulator: "Simulator"
        case .device: "Device"
        }
    }
}

struct AppcastItem: Sendable, Identifiable, Hashable {
    var id: String { "\(flavor.rawValue)-\(bundleVersion)-\(shortVersion)" }

    let title: String
    let pubDate: Date
    let bundleVersion: String
    let shortVersion: String
    let releaseNotes: String?
    let enclosureURL: URL
    let enclosureLength: Int64?
    let edSignature: String?
    var flavor: BuildFlavor = .simulator

    var displayVersion: String {
        let base = "\(shortVersion) (\(bundleVersion))"
        return flavor == .device ? "\(base) · Device" : base
    }
}
