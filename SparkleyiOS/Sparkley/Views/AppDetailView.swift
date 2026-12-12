import SparkleyUpdater
import SwiftUI

struct AppDetailView: View {
    let app: DirectoryApp

    @Environment(DirectoryStore.self) private var store
    /// Nil shows every channel.
    @State private var channel: String?

    private var builds: [SparkleyUpdate] {
        guard let channel else { return app.builds }
        return app.builds.filter { $0.channel?.caseInsensitiveCompare(channel) == .orderedSame }
    }

    var body: some View {
        List {
            Section {
                header
            }

            switch app.feed {
            case .loading:
                Section {
                    HStack {
                        Spacer()
                        ProgressView()
                        Spacer()
                    }
                }
            case .failed(let message):
                Section {
                    ContentUnavailableView(
                        "Feed Unavailable",
                        systemImage: "exclamationmark.triangle",
                        description: Text(message)
                    )
                }
            case .loaded:
                if let latest = builds.first {
                    Section("Latest") {
                        BuildRowView(build: latest, isThisApp: app.isThisApp, expanded: true)
                    }
                }

                if builds.count > 1 {
                    Section("Earlier Builds") {
                        ForEach(builds.dropFirst()) { build in
                            BuildRowView(build: build, isThisApp: app.isThisApp)
                        }
                    }
                }

                if builds.isEmpty {
                    Section {
                        Text(channel == nil ? "No builds published yet." : "No builds on this channel.")
                            .foregroundStyle(.secondary)
                    }
                }

                Section {
                    Label(
                        "Builds are ad-hoc signed. This iPhone or iPad must be registered in the build's provisioning profile, or iOS stops the install after the download.",
                        systemImage: "info.circle"
                    )
                    .font(.footnote)
                    .foregroundStyle(.secondary)
                }
            }
        }
        .navigationTitle(app.name)
        .navigationBarTitleDisplayMode(.inline)
        .refreshable { await store.refresh() }
        .toolbar {
            if !app.channels.isEmpty {
                ToolbarItem(placement: .topBarTrailing) {
                    Menu {
                        Picker("Channel", selection: $channel) {
                            Text("All Channels").tag(String?.none)
                            ForEach(app.channels, id: \.self) { name in
                                Text(name.capitalized).tag(String?.some(name))
                            }
                        }
                    } label: {
                        Label("Channel", systemImage: channel == nil
                            ? "line.3.horizontal.decrease.circle"
                            : "line.3.horizontal.decrease.circle.fill")
                    }
                }
            }
        }
        .onChange(of: app.id) { channel = nil }
    }

    private var header: some View {
        HStack(spacing: 16) {
            AppIconView(url: app.entry.icon, size: 72)

            VStack(alignment: .leading, spacing: 4) {
                Text(app.name)
                    .font(.title2.weight(.semibold))
                Text(app.entry.id)
                    .font(.caption.monospaced())
                    .foregroundStyle(.secondary)
                    .textSelection(.enabled)
                if app.isThisApp {
                    Text("You're running \(Installer.currentDisplayVersion)")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }
            }

            Spacer(minLength: 0)
        }
        .padding(.vertical, 4)
    }
}

struct BuildRowView: View {
    let build: SparkleyUpdate
    var isThisApp = false
    var expanded = false

    @State private var showingNotes = false

    private var isInstalled: Bool {
        isThisApp && build.version == Installer.currentBuild
    }

    private var notes: String { build.releaseNotesText }

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            HStack(alignment: .firstTextBaseline, spacing: 12) {
                VStack(alignment: .leading, spacing: 3) {
                    HStack(spacing: 6) {
                        Text(build.displayVersion)
                            .font(.body.weight(.medium).monospacedDigit())
                        if let channel = build.channel {
                            Badge(text: channel, color: .orange)
                        }
                        if isInstalled {
                            Badge(text: "Installed", color: .green)
                        }
                    }

                    metadata
                        .font(.caption)
                        .foregroundStyle(.secondary)
                }

                Spacer(minLength: 8)

                InstallButton(build: build, isThisApp: isThisApp, prominent: expanded)
            }

            if !notes.isEmpty {
                if expanded || showingNotes {
                    Text(notes)
                        .font(.callout)
                        .foregroundStyle(.secondary)
                        .textSelection(.enabled)
                        .frame(maxWidth: .infinity, alignment: .leading)
                } else {
                    Button("Release Notes") { withAnimation { showingNotes = true } }
                        .font(.caption)
                        .buttonStyle(.borderless)
                }
            }
        }
        .padding(.vertical, 4)
        .contextMenu {
            ShareLink(item: build.artifactURL) {
                Label("Share IPA Link", systemImage: "square.and.arrow.up")
            }
            Button("Copy IPA Link", systemImage: "doc.on.doc") {
                UIPasteboard.general.url = build.artifactURL
            }
        }
    }

    private var metadata: some View {
        HStack(spacing: 4) {
            if let date = build.publishedAt {
                Text(date, format: .relative(presentation: .named))
            }
            if let length = build.artifactLength {
                Text("·")
                Text(length, format: .byteCount(style: .file))
            }
            if let minimum = build.minimumSystemVersion {
                Text("·")
                Text("iOS \(minimum)+")
                    .foregroundStyle(Installer.supports(minimum) ? Color.secondary : Color.red)
            }
        }
    }
}

private struct Badge: View {
    let text: String
    let color: Color

    var body: some View {
        Text(text)
            .font(.caption2.weight(.semibold))
            .padding(.horizontal, 6)
            .padding(.vertical, 1)
            .background(color.opacity(0.15), in: .capsule)
            .foregroundStyle(color)
    }
}
