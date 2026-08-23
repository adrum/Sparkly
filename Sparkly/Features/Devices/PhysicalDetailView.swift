import SwiftUI

/// Detail pane for a paired physical device: what it is, whether it's
/// reachable, and the third-party apps on it.
struct PhysicalDetailView: View {
    let device: PhysicalDevice
    let viewModel: DeviceListViewModel
    let knownApps: [AppWithBuilds]

    @State private var installedApps: [InstalledApp] = []
    @State private var isLoadingApps = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            header
            Divider()
            appsList
        }
        .task(id: device.id) { await loadApps() }
    }

    private var header: some View {
        HStack(spacing: 12) {
            Image(systemName: device.deviceIcon)
                .font(.system(size: 28))
                .foregroundStyle(device.isConnected ? .primary : .secondary)

            VStack(alignment: .leading, spacing: 2) {
                Text(device.name).font(.headline)
                Text([device.model, device.osVersion].compactMap { $0 }.joined(separator: " · "))
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }

            Spacer()

            HStack(spacing: 5) {
                Circle()
                    .fill(device.isConnected ? .green : .secondary)
                    .frame(width: 8, height: 8)
                Text(device.isConnected ? "Connected" : "Not connected")
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
        }
        .padding()
    }

    @ViewBuilder
    private var appsList: some View {
        if !device.isConnected {
            EmptyStateView(
                systemImage: "cable.connector.slash",
                title: "Not Connected",
                description: "Plug the device in, or make sure it is on the same network, then refresh."
            )
        } else if isLoadingApps {
            ProgressView("Reading installed apps…")
                .frame(maxWidth: .infinity, maxHeight: .infinity)
        } else if installedApps.isEmpty {
            EmptyStateView(
                systemImage: "square.dashed",
                title: "No Apps",
                description: "No third-party apps installed on \(device.name)."
            )
        } else {
            List(installedApps) { app in
                HStack {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(app.name)
                        Text(app.bundleID)
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                    Spacer()
                    Button("Launch") {
                        Task { await viewModel.launchApp(app, on: .physical(device)) }
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)
                }
                .padding(.vertical, 2)
            }
            .listStyle(.inset)
        }
    }

    private func loadApps() async {
        isLoadingApps = true
        defer { isLoadingApps = false }
        installedApps = await viewModel.listInstalledApps(on: .physical(device))
    }
}
