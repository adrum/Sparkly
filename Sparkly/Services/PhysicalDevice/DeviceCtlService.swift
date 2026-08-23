import Foundation

/// `xcrun devicectl` — CoreDevice's simctl for physical iPhones, iPads and
/// Vision Pros (Xcode 15+). Works over USB and Wi-Fi for paired devices.
actor DeviceCtlService {
    private var availabilityChecked = false
    private var available = false

    /// devicectl ships with Xcode 15+; absent (old Xcode / CLT-only), the
    /// physical-device features simply don't appear.
    func isAvailable() async -> Bool {
        if availabilityChecked { return available }
        availabilityChecked = true
        do {
            try await shell("xcrun", "--find", "devicectl")
            available = true
        } catch {
            available = false
        }
        return available
    }

    /// Paired devices, connected or not. `--json-output` writes to a file —
    /// stdout carries a human table, so the file is the machine interface.
    func listDevices() async throws -> [PhysicalDevice] {
        let output = FileManager.default.temporaryDirectory
            .appendingPathComponent("sparkly-devicectl-\(UUID().uuidString).json")
        defer { try? FileManager.default.removeItem(at: output) }

        do {
            try await shell("xcrun", "devicectl", "list", "devices", "--json-output", output.path)
        } catch let error as ShellError {
            throw SparklyError.shellCommandFailed(command: "devicectl list devices",
                                                  exitCode: exitCode(of: error), output: error.localizedDescription)
        }

        let data = try Data(contentsOf: output)
        let list = try JSONDecoder().decode(DeviceCtlList.self, from: data)
        return (list.result?.devices ?? [])
            .compactMap { $0.toPhysicalDevice() }
            .sorted { lhs, rhs in
                if lhs.isConnected != rhs.isConnected { return lhs.isConnected }
                return lhs.name.localizedCaseInsensitiveCompare(rhs.name) == .orderedAscending
            }
    }

    /// Installs a .app bundle or .ipa. The build must be signed for this
    /// device (a development or ad-hoc profile containing its UDID) — a
    /// simulator build is refused by the device, not by us.
    func install(deviceID: String, path: URL) async throws {
        do {
            try await shell("xcrun", "devicectl", "device", "install", "app",
                            "--device", deviceID, path.path)
        } catch let error as ShellError {
            throw SparklyError.installationFailed(path.lastPathComponent, underlying: error)
        }
    }

    func launch(deviceID: String, bundleID: String) async throws {
        do {
            try await shell("xcrun", "devicectl", "device", "process", "launch",
                            "--device", deviceID, bundleID)
        } catch let error as ShellError {
            throw SparklyError.launchFailed(bundleID, underlying: error)
        }
    }

    func uninstall(deviceID: String, bundleID: String) async throws {
        // Best-effort, like the simulator path: absent apps are not an error.
        try? await shell("xcrun", "devicectl", "device", "uninstall", "app",
                         "--device", deviceID, bundleID)
    }

    /// Third-party apps installed on the device.
    func listInstalledApps(deviceID: String) async throws -> [InstalledApp] {
        let output = FileManager.default.temporaryDirectory
            .appendingPathComponent("sparkly-devicectl-apps-\(UUID().uuidString).json")
        defer { try? FileManager.default.removeItem(at: output) }

        do {
            try await shell("xcrun", "devicectl", "device", "info", "apps",
                            "--device", deviceID, "--json-output", output.path)
        } catch {
            return []
        }

        struct AppsList: Codable {
            struct Result: Codable {
                struct App: Codable {
                    let bundleIdentifier: String?
                    let name: String?
                    let removable: Bool?
                }

                let apps: [App]?
            }

            let result: Result?
        }

        guard let data = try? Data(contentsOf: output),
              let list = try? JSONDecoder().decode(AppsList.self, from: data) else { return [] }
        return (list.result?.apps ?? [])
            .filter { ($0.removable ?? false) && !($0.bundleIdentifier ?? "").hasPrefix("com.apple.") }
            .compactMap { app in
                guard let bundleID = app.bundleIdentifier else { return nil }
                return InstalledApp(bundleID: bundleID, name: app.name ?? bundleID, platform: .ios)
            }
            .sorted { $0.name.localizedCaseInsensitiveCompare($1.name) == .orderedAscending }
    }

    private func exitCode(of error: ShellError) -> Int32 {
        if case .exitCode(let code, _) = error { return code }
        return -1
    }
}
