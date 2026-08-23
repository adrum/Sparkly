import Foundation

/// A paired physical device (iPhone, iPad, Vision Pro), as CoreDevice sees it.
struct PhysicalDevice: Identifiable, Sendable, Hashable {
    /// CoreDevice identifier — what `devicectl --device` takes.
    let identifier: String
    let name: String
    /// Marketing or product name, e.g. "iPhone 15 Pro (iPhone16,1)".
    let model: String
    let osVersion: String?
    let state: State

    var id: String { identifier }

    enum State: Sendable, Hashable {
        case available
        case unavailable
        case unknown

        init(text: String?) {
            switch text?.lowercased() {
            case .some(let t) where t.contains("available") && !t.contains("un"): self = .available
            case .some(let t) where t.contains("unavailable"): self = .unavailable
            default: self = .unknown
            }
        }
    }

    var isConnected: Bool { state == .available }

    var statusText: String {
        var parts: [String] = []
        if let osVersion { parts.append(osVersion) }
        parts.append(isConnected ? "Connected" : "Not connected")
        return parts.joined(separator: " · ")
    }

    var deviceIcon: String {
        let haystack = "\(name) \(model)".lowercased()
        if haystack.contains("vision") { return "vision.pro" }
        if haystack.contains("ipad") { return "ipad" }
        if haystack.contains("watch") { return "applewatch" }
        if haystack.contains("tv") { return "appletv" }
        return "iphone"
    }
}

// MARK: - devicectl JSON

/// The slice of `devicectl list devices --json-output` this app reads. Every
/// field is optional on purpose: the schema is Apple's, not ours, and a missing
/// key must degrade to a blank rather than a decode failure.
struct DeviceCtlList: Codable, Sendable {
    let result: Result?

    struct Result: Codable, Sendable {
        let devices: [Device]?
    }

    struct Device: Codable, Sendable {
        let identifier: String?
        let deviceProperties: DeviceProperties?
        let hardwareProperties: HardwareProperties?
        let connectionProperties: ConnectionProperties?

        struct DeviceProperties: Codable, Sendable {
            let name: String?
            let osVersionNumber: String?
        }

        struct HardwareProperties: Codable, Sendable {
            let marketingName: String?
            let productType: String?
            let platform: String?
        }

        struct ConnectionProperties: Codable, Sendable {
            let tunnelState: String?
            let pairingState: String?
        }

        func toPhysicalDevice() -> PhysicalDevice? {
            guard let identifier else { return nil }
            let model = [hardwareProperties?.marketingName, hardwareProperties?.productType]
                .compactMap { $0 }.joined(separator: " ")
            // devicectl reports availability in the tunnel state ("connected")
            // for wired/Wi-Fi reachable devices; anything else is not usable
            // right now but still worth listing.
            let tunnel = connectionProperties?.tunnelState?.lowercased()
            let state: PhysicalDevice.State = switch tunnel {
            case .some("connected"): .available
            case .some: .unavailable
            case .none: .unknown
            }
            return PhysicalDevice(
                identifier: identifier,
                name: deviceProperties?.name ?? model.ifEmpty("Device"),
                model: model.ifEmpty(hardwareProperties?.platform ?? "iOS device"),
                osVersion: deviceProperties?.osVersionNumber,
                state: state
            )
        }
    }
}

private extension String {
    func ifEmpty(_ fallback: String) -> String { isEmpty ? fallback : self }
}
