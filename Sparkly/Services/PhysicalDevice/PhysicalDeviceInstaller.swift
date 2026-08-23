import Foundation

/// Installs a downloaded device build onto a physical device. IPAs go to
/// devicectl as they are; zipped .app bundles are extracted first, the same
/// way the simulator installer does it.
actor PhysicalDeviceInstaller {
    private let deviceCtlService: DeviceCtlService
    private let fileManager = FileManager.default

    init(deviceCtlService: DeviceCtlService) {
        self.deviceCtlService = deviceCtlService
    }

    func install(
        archivePath: URL,
        app: AppEntry,
        device: PhysicalDevice
    ) async throws {
        guard app.platform == .ios else {
            throw SparklyError.unsupportedPlatform(app.platform)
        }

        let payload = try await preparePayload(archivePath)
        try await deviceCtlService.install(deviceID: device.identifier, path: payload)
        // Launching needs Developer Mode on the device; installing does not.
        // A failed launch after a good install is not a failed install.
        try? await deviceCtlService.launch(deviceID: device.identifier, bundleID: app.id)
    }

    private func preparePayload(_ archivePath: URL) async throws -> URL {
        switch archivePath.pathExtension.lowercased() {
        case "ipa", "app":
            return archivePath

        case "zip":
            let extractionDirectory = archivePath.deletingLastPathComponent()
                .appendingPathComponent("extracted_\(UUID().uuidString)")
            try fileManager.createDirectory(at: extractionDirectory, withIntermediateDirectories: true)
            do {
                try await shell("unzip", "-o", "-q", archivePath.path, "-d", extractionDirectory.path)
            } catch let error as ShellError {
                try? fileManager.removeItem(at: extractionDirectory)
                throw SparklyError.extractionFailed(archivePath, underlying: error)
            }
            // The zip may hold a .ipa or a .app; either installs.
            if let found = try? findPayload(in: extractionDirectory) { return found }
            throw SparklyError.extractionFailed(archivePath, underlying: nil)

        default:
            throw SparklyError.extractionFailed(archivePath, underlying: nil)
        }
    }

    private func findPayload(in directory: URL) throws -> URL {
        let contents = try fileManager.contentsOfDirectory(
            at: directory,
            includingPropertiesForKeys: nil,
            options: [.skipsHiddenFiles]
        )

        if let payload = contents.first(where: { ["app", "ipa"].contains($0.pathExtension.lowercased()) }) {
            return payload
        }

        for item in contents {
            var isDirectory: ObjCBool = false
            if fileManager.fileExists(atPath: item.path, isDirectory: &isDirectory), isDirectory.boolValue,
               let found = try? findPayload(in: item) {
                return found
            }
        }

        throw SparklyError.extractionFailed(directory, underlying: nil)
    }
}
