import Foundation
import SparklyUpdater

/// One iOS app from an index, with its device feed once that has loaded.
struct DirectoryApp: Identifiable, Sendable, Hashable {
    let entry: DirectoryIndex.Entry
    let source: URL
    let sourceTitle: String?
    var feed: Feed

    enum Feed: Sendable, Hashable {
        case loading
        case loaded(title: String?, builds: [SparklyUpdate])
        case failed(String)
    }

    /// Keyed on (source, platform, bundle id), as the spec requires.
    var id: String { "\(source.absoluteString)#\(entry.platform):\(entry.id)" }

    var name: String { entry.name }

    var builds: [SparklyUpdate] {
        if case let .loaded(_, builds) = feed { return builds }
        return []
    }

    var latest: SparklyUpdate? { builds.first }

    var channels: [String] {
        var seen = Set<String>()
        return builds.compactMap(\.channel).filter { seen.insert($0.lowercased()).inserted }
    }

    /// Whether this listing is Sparkly itself, which is how the directory
    /// updates the app reading it.
    var isThisApp: Bool {
        entry.id == Bundle.main.bundleIdentifier
    }
}
