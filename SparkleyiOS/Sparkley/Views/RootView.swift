import SwiftUI

/// Sidebar of apps and a detail pane on iPad; a navigation stack on iPhone.
struct RootView: View {
    @Environment(DirectoryStore.self) private var store
    @Environment(\.scenePhase) private var scenePhase
    @State private var selection: DirectoryApp.ID?
    @State private var showingSettings = false

    var body: some View {
        NavigationSplitView {
            AppListView(selection: $selection, addSource: { showingSettings = true })
                .navigationTitle("Sparkley")
                .toolbar {
                    if store.sources.count > 1 {
                        ToolbarItem(placement: .topBarTrailing) {
                            FeedFilterMenu()
                        }
                    }
                    ToolbarItem(placement: .topBarTrailing) {
                        Button("Settings", systemImage: "gearshape") { showingSettings = true }
                    }
                }
        } detail: {
            if let selection, let app = store.apps.first(where: { $0.id == selection }) {
                AppDetailView(app: app)
            } else {
                ContentUnavailableView(
                    "Choose an App",
                    systemImage: "square.stack.3d.up",
                    description: Text("Pick an app to see its builds and install one.")
                )
            }
        }
        .sheet(isPresented: $showingSettings) {
            SettingsView()
        }
        .task { await store.refresh() }
        // Coming back from the install sheet or another app: pick up new builds.
        .onChange(of: scenePhase) { _, phase in
            guard phase == .active, let last = store.lastRefreshed, last.timeIntervalSinceNow < -60 else { return }
            Task { await store.refresh() }
        }
    }
}
