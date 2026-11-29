import Foundation

struct AppWithBuilds: Identifiable, Sendable {
    let app: AppEntry
    let builds: [AppcastItem]

    /// Keyed on the entry's platform-qualified key, not its bundle identifier:
    /// the same id legitimately appears on both iOS and Android.
    var id: String { app.key }

    var latestBuild: AppcastItem? {
        builds.first
    }

    var sortedBuilds: [AppcastItem] {
        builds.sorted { $0.pubDate > $1.pubDate }
    }
}
