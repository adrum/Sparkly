import SwiftUI

/// Detail pane for a paired physical device: what it is, whether it's
/// reachable, and the third-party apps on it.
struct PhysicalDetailView: View {
    let device: PhysicalDevice
    let viewModel: DeviceListViewModel
    let knownApps: [AppWithBuilds]

    @State private var installedApps: [InstalledApp] = []
    @State private var isLoadingApps = false
    @State private var didCopyUDID = false

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            header
            if device.udid != nil {
                Divider()
                registration
            }
            Divider()
            appsList
        }
        .task(id: device.id) { await loadApps() }
    }

    /// The UDID has to reach whoever manages the signing certificates before
    /// this device can install an ad-hoc build, and nothing else in the
    /// toolchain surfaces it in a form a tester can hand over.
    @ViewBuilder
    private var registration: some View {
        if let udid = device.udid {
            HStack(spacing: 10) {
                VStack(alignment: .leading, spacing: 3) {
                    Text("Device UDID")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                    Text(udid)
                        .font(.system(.footnote, design: .monospaced))
                        .textSelection(.enabled)
                }

                Spacer()

                VStack(alignment: .trailing, spacing: 3) {
                    Button {
                        NSPasteboard.general.clearContents()
                        NSPasteboard.general.setString(udid, forType: .string)
                        didCopyUDID = true
                        Task {
                            try? await Task.sleep(for: .seconds(2))
                            didCopyUDID = false
                        }
                    } label: {
                        Label(didCopyUDID ? "Copied" : "Copy UDID",
                              systemImage: didCopyUDID ? "checkmark" : "doc.on.doc")
                    }
                    .controlSize(.small)

                    Text("Needed in the provisioning profile for ad-hoc builds.")
                        .font(.caption2)
                        .foregroundStyle(.secondary)
                }
            }
            .padding(.horizontal)
            .padding(.vertical, 10)
        }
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
