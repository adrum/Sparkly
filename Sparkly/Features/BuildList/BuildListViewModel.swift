import Foundation
import Observation

@Observable
final class BuildListViewModel: @unchecked Sendable {
    private(set) var apps: [AppWithBuilds] = []
    private(set) var isLoading = false
    private(set) var errorMessage: String?

    /// Set when the app list loaded but at least one index source did not, so
    /// a short list can be explained rather than quietly misread as complete.
    private(set) var sourceWarning: String?

    var selectedApp: AppEntry?
    var selectedBuild: AppcastItem?
    var searchText: String = ""
    var platformFilter: Platform?

    private let indexService: AppIndexService
    let downloadManager: DownloadManager
    private let cache: BuildCache
    private let simctlService: SimctlService
    private let adbService: ADBService
    private let simulatorInstaller: SimulatorInstaller
    private let emulatorInstaller: EmulatorInstaller
    private let physicalInstaller: PhysicalDeviceInstaller

    var filteredApps: [AppWithBuilds] {
        var result = apps

        if let filter = platformFilter {
            result = result.filter { $0.app.platform == filter }
        }

        if !searchText.isEmpty {
            result = result.filter { appWithBuilds in
                appWithBuilds.app.name.localizedCaseInsensitiveContains(searchText) ||
                appWithBuilds.app.id.localizedCaseInsensitiveContains(searchText)
            }
        }

        return result
    }

    var selectedAppBuilds: [AppcastItem] {
        guard let selectedApp else { return [] }
        return apps.first { $0.app.key == selectedApp.key }?.sortedBuilds ?? []
    }

    init(
        indexService: AppIndexService,
        downloadManager: DownloadManager,
        cache: BuildCache,
        simctlService: SimctlService,
        adbService: ADBService = ADBService(),
        deviceCtlService: DeviceCtlService = DeviceCtlService()
    ) {
        self.indexService = indexService
        self.downloadManager = downloadManager
        self.cache = cache
        self.simctlService = simctlService
        self.adbService = adbService
        self.simulatorInstaller = SimulatorInstaller(simctlService: simctlService)
        self.emulatorInstaller = EmulatorInstaller(adbService: adbService)
        self.physicalInstaller = PhysicalDeviceInstaller(deviceCtlService: deviceCtlService)
    }

    @MainActor
    func refresh() async {
        isLoading = true
        errorMessage = nil
        sourceWarning = nil
        defer { isLoading = false }

        do {
            let result = try await indexService.fetchAllIndexes()
            let appsWithBuilds = try await indexService.fetchAllAppcasts(for: result.index)
            apps = appsWithBuilds

            // Some sources loaded and some did not: the list is usable but
            // incomplete, which is worth saying without calling it an error.
            sourceWarning = result.partialFailureSummary
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    @MainActor
    func install(
        _ item: AppcastItem,
        for app: AppEntry,
        on device: AnyDevice
    ) async throws {
        let archivePath = try await downloadManager.download(item, for: app)

        switch device {
        case .simulator(let simulator):
            guard app.platform == .ios else {
                throw SparklyError.platformMismatch(expected: .ios, got: app.platform)
            }
            // A device-signed IPA does not run on a simulator, and vice versa.
            guard item.flavor == .simulator else {
                throw SparklyError.flavorMismatch(item.flavor, deviceName: simulator.name)
            }
            try await simulatorInstaller.install(archivePath: archivePath, app: app, device: simulator)

        case .physical(let physical):
            guard app.platform == .ios else {
                throw SparklyError.platformMismatch(expected: .ios, got: app.platform)
            }
            guard item.flavor == .device else {
                throw SparklyError.flavorMismatch(item.flavor, deviceName: physical.name)
            }
            try await physicalInstaller.install(archivePath: archivePath, app: app, device: physical)

        case .emulator(let emulator):
            guard app.platform == .android else {
                throw SparklyError.platformMismatch(expected: .android, got: app.platform)
            }
            try await emulatorInstaller.install(archivePath: archivePath, app: app, device: emulator)
        }
    }

    func isCached(_ item: AppcastItem, for app: AppEntry) async -> Bool {
        await cache.cachedPath(for: item, app: app) != nil
    }

    func isDownloading(_ item: AppcastItem, for app: AppEntry) -> Bool {
        downloadManager.isDownloading(item, for: app)
    }

    func downloadProgress(for item: AppcastItem, app: AppEntry) -> Double? {
        downloadManager.downloadInfo(for: item, app: app)?.progress
    }

    func cancelDownload(_ item: AppcastItem, for app: AppEntry) {
        downloadManager.cancel(app: app, item: item)
    }

    func selectFirstApp() {
        selectedApp = filteredApps.first?.app
    }
}
