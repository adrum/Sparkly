import SwiftUI

/// The sidebar's filter: a checkbox for each index source, with a shortcut
/// back to all of them. The menu stays open so several can be changed at once.
struct FeedFilterMenu: View {
    @Environment(DirectoryStore.self) private var store

    private var isFiltered: Bool {
        store.visibleSources.count < store.sources.count
    }

    var body: some View {
        Menu {
            Button("All Feeds", systemImage: isFiltered ? "circle" : "checkmark.circle.fill") {
                store.showAllSources()
            }
            .disabled(!isFiltered)

            Section("Feeds") {
                ForEach(store.sources, id: \.self) { source in
                    Toggle(store.displayName(for: source), isOn: Binding(
                        get: { store.isVisible(source) },
                        set: { store.setVisible($0, for: source) }
                    ))
                }
            }
        } label: {
            Label(
                "Filter Feeds",
                systemImage: isFiltered
                    ? "line.3.horizontal.decrease.circle.fill"
                    : "line.3.horizontal.decrease.circle"
            )
        }
        .menuActionDismissBehavior(.disabled)
        .accessibilityValue(isFiltered ? "\(store.visibleSources.count) of \(store.sources.count) feeds shown" : "All feeds shown")
    }
}
