import SparkleyUpdater
import SwiftUI

/// Hands a build to iOS over `itms-services`. iOS asks for confirmation
/// itself, then downloads and installs from the home screen.
struct InstallButton: View {
    let build: SparkleyUpdate
    var isThisApp = false
    var prominent = false

    @Environment(\.openURL) private var openURL
    @State private var problem: Installer.Problem?
    @State private var confirmingSelfInstall = false

    private var isSupported: Bool {
        build.minimumSystemVersion.map { Installer.supports($0) } ?? true
    }

    var body: some View {
        Group {
            if prominent {
                button.buttonStyle(.borderedProminent)
            } else {
                button.buttonStyle(.bordered)
            }
        }
        .disabled(!isSupported)
        .alert(
            "Can't Install",
            isPresented: Binding(get: { problem != nil }, set: { if !$0 { problem = nil } }),
            presenting: problem
        ) { _ in
            Button("OK", role: .cancel) {}
        } message: { problem in
            Text(problem.localizedDescription)
        }
        .confirmationDialog(
            "Install Sparkley \(build.displayVersion)?",
            isPresented: $confirmingSelfInstall,
            titleVisibility: .visible
        ) {
            Button("Install") { install() }
        } message: {
            Text("iOS closes Sparkley to install the update. Open it again from the Home Screen when it finishes.")
        }
    }

    private var button: some View {
        Button {
            if isThisApp { confirmingSelfInstall = true } else { install() }
        } label: {
            Label(isSupported ? "Install" : "iOS \(build.minimumSystemVersion ?? "")+", systemImage: "arrow.down.app")
                .labelStyle(.titleOnly)
                .font(prominent ? .body.weight(.semibold) : .subheadline.weight(.medium))
        }
        .buttonBorderShape(.capsule)
        .controlSize(prominent ? .regular : .small)
        .accessibilityLabel(isSupported ? "Install \(build.displayVersion)" : "Requires iOS \(build.minimumSystemVersion ?? "")")
    }

    private func install() {
        switch Installer.installURL(for: build) {
        case .success(let url):
            openURL(url)
        case .failure(let failure):
            problem = failure
        }
    }
}
