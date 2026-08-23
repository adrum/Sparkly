import Foundation
import Observation

@Observable
final class DeviceListViewModel: @unchecked Sendable {
    private(set) var simulators: [SimulatorDevice] = []
    private(set) var physicalDevices: [PhysicalDevice] = []
    private(set) var emulators: [EmulatorDevice] = []
    private(set) var availableAVDs: [AVDInfo] = []
    private(set) var isLoading = false
    private(set) var errorMessage: String?
    private(set) var launchingAVDs: Set<String> = []

    var selectedDevice: AnyDevice?

    private let simctlService: SimctlService
    private let deviceCtlService: DeviceCtlService
    private let adbService: ADBService
    private let avdManager: AVDManager

    /// All devices as unified AnyDevice array
    var allDevices: [AnyDevice] {
        // Hardware first: when a real device is plugged in, it is almost
        // always the one the build is for.
        let phys = physicalDevices.map { AnyDevice.physical($0) }
        let sims = simulators.map { AnyDevice.simulator($0) }
        let emus = emulators.map { AnyDevice.emulator($0) }
        return phys + sims + emus
    }

    var connectedPhysicalDevices: [PhysicalDevice] {
        physicalDevices.filter { $0.isConnected }
    }

    /// Legacy compatibility - returns simulators
    var devices: [SimulatorDevice] { simulators }

    var bootedSimulators: [SimulatorDevice] {
        simulators.filter { $0.isBooted }
    }

    var onlineEmulators: [EmulatorDevice] {
        emulators.filter { $0.isOnline }
    }

    var isAndroidAvailable: Bool {
        Task.init { await adbService.isAvailable() }
        // Sync check - just check if we have any emulators loaded
        return !emulators.isEmpty || adbService.isAvailable()
    }

    init(
        simctlService: SimctlService,
        deviceCtlService: DeviceCtlService = DeviceCtlService(),
        adbService: ADBService = ADBService(),
        avdManager: AVDManager = AVDManager()
    ) {
        self.simctlService = simctlService
        self.deviceCtlService = deviceCtlService
        self.adbService = adbService
        self.avdManager = avdManager
    }

    /// Available AVDs that are not currently running
    var launchableAVDs: [AVDInfo] {
        let runningAVDNames = Set(emulators.compactMap { $0.avdName })
        return availableAVDs.filter { !runningAVDNames.contains($0.name) }
    }

    @MainActor
    func refresh() async {
        isLoading = true
        errorMessage = nil
        defer { isLoading = false }

        // Fetch simulators, physical devices, emulators and AVDs in parallel
        async let simulatorsTask = fetchSimulators()
        async let physicalTask = fetchPhysicalDevices()
        async let emulatorsTask = fetchEmulators()
        async let avdsTask = fetchAvailableAVDs()

        let (sims, phys, emus, avds) = await (simulatorsTask, physicalTask, emulatorsTask, avdsTask)
        simulators = sims
        physicalDevices = phys
        emulators = emus
        availableAVDs = avds

        // Auto-select first ready device if none selected
        if selectedDevice == nil {
            if let connected = connectedPhysicalDevices.first {
                selectedDevice = .physical(connected)
            } else if let booted = bootedSimulators.first {
                selectedDevice = .simulator(booted)
            } else if let online = onlineEmulators.first {
                selectedDevice = .emulator(online)
            } else if let firstSim = simulators.first {
                selectedDevice = .simulator(firstSim)
            } else if let firstEmu = emulators.first {
                selectedDevice = .emulator(firstEmu)
            }
        }
    }

    private func fetchSimulators() async -> [SimulatorDevice] {
        do {
            return try await simctlService.listDevices()
        } catch {
            await MainActor.run {
                errorMessage = error.localizedDescription
            }
            return []
        }
    }

    private func fetchPhysicalDevices() async -> [PhysicalDevice] {
        guard await deviceCtlService.isAvailable() else { return [] }

        do {
            return try await deviceCtlService.listDevices()
        } catch {
            // Physical devices are optional; a devicectl hiccup is not an error state.
            return []
        }
    }

    private func fetchEmulators() async -> [EmulatorDevice] {
        guard await adbService.isAvailable() else { return [] }

        do {
            return try await adbService.listDevices()
        } catch {
            // Don't show error for Android - it's optional
            return []
        }
    }

    private func fetchAvailableAVDs() async -> [AVDInfo] {
        guard await avdManager.isAvailable() else { return [] }

        do {
            return try await avdManager.listAVDs()
        } catch {
            // Don't show error for AVDs - it's optional
            return []
        }
    }

    // MARK: - iOS Simulator Actions

    @MainActor
    func boot(_ device: SimulatorDevice) async {
        do {
            try await simctlService.boot(udid: device.udid)
            try await simctlService.openSimulatorApp()
            await refresh()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    @MainActor
    func shutdown(_ device: SimulatorDevice) async {
        do {
            try await simctlService.shutdown(udid: device.udid)
            await refresh()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    @MainActor
    func openSimulatorApp() async {
        do {
            try await simctlService.openSimulatorApp()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    // MARK: - Android Emulator Actions

    @MainActor
    func killEmulator(_ device: EmulatorDevice) async {
        do {
            try await avdManager.killEmulator(serial: device.serial)
            await refresh()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    @MainActor
    func launchAVD(_ avdName: String, coldBoot: Bool = false) async {
        launchingAVDs.insert(avdName)
        defer { launchingAVDs.remove(avdName) }

        do {
            try await avdManager.launchAVD(name: avdName, coldBoot: coldBoot)
            // Wait a bit for emulator to start, then refresh
            try? await Task.sleep(for: .seconds(3))
            await refresh()
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func isLaunchingAVD(_ name: String) -> Bool {
        launchingAVDs.contains(name)
    }

    // MARK: - App Management

    func listInstalledApps(on device: AnyDevice) async -> [InstalledApp] {
        switch device {
        case .simulator(let sim):
            guard sim.isBooted else { return [] }
            do {
                return try await simctlService.listInstalledApps(udid: sim.udid)
            } catch {
                return []
            }
        case .emulator(let emu):
            guard emu.isOnline else { return [] }
            do {
                return try await adbService.listInstalledApps(serial: emu.serial)
            } catch {
                return []
            }
        case .physical(let dev):
            guard dev.isConnected else { return [] }
            do {
                return try await deviceCtlService.listInstalledApps(deviceID: dev.identifier)
            } catch {
                return []
            }
        }
    }

    @MainActor
    func launchApp(_ app: InstalledApp, on device: AnyDevice) async {
        do {
            switch device {
            case .simulator(let sim):
                try await simctlService.launch(udid: sim.udid, bundleID: app.bundleID)
            case .emulator(let emu):
                try await adbService.launch(serial: emu.serial, packageName: app.bundleID)
            case .physical(let dev):
                try await deviceCtlService.launch(deviceID: dev.identifier, bundleID: app.bundleID)
            }
        } catch {
            errorMessage = error.localizedDescription
        }
    }

    func selectFirstBootedDevice() {
        if let connected = connectedPhysicalDevices.first {
            selectedDevice = .physical(connected)
        } else if let booted = bootedSimulators.first {
            selectedDevice = .simulator(booted)
        } else if let online = onlineEmulators.first {
            selectedDevice = .emulator(online)
        } else if let firstSim = simulators.first {
            selectedDevice = .simulator(firstSim)
        }
    }
}
