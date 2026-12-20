import SwiftUI

struct AppListView: View {
    @Environment(DirectoryStore.self) private var store
    @Binding var selection: DirectoryApp.ID?
    let addSource: () -> Void
    @State private var search = ""

    private var filtered: [DirectoryApp] {
        guard !search.isEmpty else { return store.apps }
        return store.apps.filter {
            $0.name.localizedCaseInsensitiveContains(search) || $0.entry.id.localizedCaseInsensitiveContains(search)
        }
    }

    /// Apps grouped by the index they came from, in source order.
    private var groups: [(source: URL, apps: [DirectoryApp])] {
        store.visibleSources.compactMap { source in
            let apps = filtered.filter { $0.source == source }
            return apps.isEmpty ? nil : (source, apps)
        }
    }

    var body: some View {
        List(selection: $selection) {
            if let update = store.selfUpdate, let app = store.thisApp, search.isEmpty {
                Section {
                    SelfUpdateBanner(app: app, update: update)
                }
            }

            ForEach(groups, id: \.source) { group in
                Section {
                    ForEach(group.apps) { app in
                        NavigationLink(value: app.id) {
                            AppRowView(app: app)
                        }
                    }
                } header: {
                    if store.visibleSources.count > 1 {
                        Text(store.displayName(for: group.source))
                    }
                }
            }

            ForEach(store.visibleSources.filter { store.sourceErrors[$0] != nil }, id: \.self) { source in
                Section {
                    Label {
                        VStack(alignment: .leading, spacing: 2) {
                            Text("Couldn't read \(source.host() ?? source.absoluteString)")
                                .font(.subheadline.weight(.medium))
                            Text(store.sourceErrors[source] ?? "")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                    } icon: {
                        Image(systemName: "exclamationmark.triangle.fill")
                            .foregroundStyle(.orange)
                    }
                }
            }
        }
        .listStyle(.sidebar)
        .searchable(text: $search, prompt: "Search apps")
        .refreshable { await store.refresh() }
        .overlay {
            if store.sources.isEmpty {
                ContentUnavailableView {
                    Label("No Indexes", systemImage: "tray")
                } description: {
                    Text("Add the address of a Sparkley index to see its iPhone and iPad builds.")
                } actions: {
                    Button("Add Index", action: addSource)
                        .buttonStyle(.borderedProminent)
                }
            } else if store.visibleSources.isEmpty {
                ContentUnavailableView {
                    Label("All Feeds Hidden", systemImage: "line.3.horizontal.decrease.circle")
                } description: {
                    Text("Choose which feeds to show with the filter button.")
                } actions: {
                    Button("Show All Feeds") { store.showAllSources() }
                        .buttonStyle(.borderedProminent)
                }
            } else if store.apps.isEmpty {
                if store.isLoading {
                    ProgressView("Loading builds…")
                } else if store.sourceErrors.isEmpty {
                    ContentUnavailableView(
                        "No iOS Apps",
                        systemImage: "iphone.slash",
                        description: Text("This index doesn't publish any builds for iPhone or iPad yet.")
                    )
                }
            } else if !search.isEmpty && filtered.isEmpty {
                ContentUnavailableView.search(text: search)
            }
        }
    }
}

struct AppRowView: View {
    let app: DirectoryApp

    var body: some View {
        HStack(spacing: 12) {
            AppIconView(url: app.entry.icon, size: 44)

            VStack(alignment: .leading, spacing: 2) {
                HStack(spacing: 6) {
                    Text(app.name)
                        .font(.body.weight(.medium))
                    if app.isThisApp {
                        Text("This app")
                            .font(.caption2.weight(.semibold))
                            .padding(.horizontal, 6)
                            .padding(.vertical, 1)
                            .background(.tint.opacity(0.15), in: .capsule)
                            .foregroundStyle(.tint)
                    }
                }

                switch app.feed {
                case .loading:
                    Text("Loading…")
                        .font(.caption)
                        .foregroundStyle(.secondary)
                case .failed:
                    Label("Feed unavailable", systemImage: "exclamationmark.triangle")
                        .font(.caption)
                        .foregroundStyle(.orange)
                case .loaded:
                    if let latest = app.latest {
                        HStack(spacing: 4) {
                            Text(latest.displayVersion)
                            if let date = latest.publishedAt {
                                Text("·")
                                Text(date, format: .relative(presentation: .named))
                            }
                        }
                        .font(.caption)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                    } else {
                        Text("No builds yet")
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                }
            }
        }
        .padding(.vertical, 2)
    }
}

/// The index's icon URL, with a neutral placeholder while it loads or if it 404s.
struct AppIconView: View {
    let url: URL?
    let size: CGFloat

    var body: some View {
        AsyncImage(url: url) { phase in
            if let image = phase.image {
                image.resizable().scaledToFill()
            } else {
                Image(systemName: "app.dashed")
                    .font(.system(size: size * 0.5))
                    .foregroundStyle(.secondary)
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .background(.fill.tertiary)
            }
        }
        .frame(width: size, height: size)
        .clipShape(.rect(cornerRadius: size * 0.225, style: .continuous))
        .overlay {
            RoundedRectangle(cornerRadius: size * 0.225, style: .continuous)
                .strokeBorder(.separator, lineWidth: 0.5)
        }
        .accessibilityHidden(true)
    }
}
