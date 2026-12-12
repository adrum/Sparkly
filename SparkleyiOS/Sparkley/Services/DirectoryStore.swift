import Foundation
import Observation
import SparkleyUpdater

/// The directory the UI shows: every iOS app from every index source.
@MainActor
@Observable
final class DirectoryStore {
    private static let sourcesKey = "indexSources"

    private(set) var sources: [URL]
    private(set) var apps: [DirectoryApp] = []
    private(set) var sourceErrors: [URL: String] = [:]
    private(set) var sourceTitles: [URL: String] = [:]
    /// Each source's device enrollment page, for those that offer one.
    private(set) var enrollmentURLs: [URL: URL] = [:]
    private(set) var isLoading = false
    private(set) var lastRefreshed: Date?

    private let client: DirectoryClient
    private let defaults: UserDefaults

    init(client: DirectoryClient = DirectoryClient(), defaults: UserDefaults = .standard) {
        self.client = client
        self.defaults = defaults

        // Nothing is bundled: the app shows only the indexes its user adds.
        sources = (defaults.stringArray(forKey: Self.sourcesKey) ?? []).compactMap(URL.init(string:))
    }

    // MARK: Sources

    /// Adds an index URL. Accepts a site root too, and looks for
    /// `sparkley-index.json` there.
    @discardableResult
    func addSource(_ text: String) -> Bool {
        var trimmed = text.trimmingCharacters(in: .whitespacesAndNewlines)
        if !trimmed.contains("://") { trimmed = "https://" + trimmed }

        guard var url = URL(string: trimmed), url.host() != nil else { return false }
        if url.pathExtension.lowercased() != "json" {
            url = url.appending(path: "sparkley-index.json")
        }
        guard !sources.contains(url) else { return false }

        sources.append(url)
        saveSources()
        return true
    }

    func removeSources(at offsets: IndexSet) {
        for index in offsets.sorted(by: >) { sources.remove(at: index) }
        saveSources()
    }

    private func saveSources() {
        defaults.set(sources.map(\.absoluteString), forKey: Self.sourcesKey)
    }

    // MARK: Loading

    func refresh() async {
        guard !isLoading else { return }
        isLoading = true
        defer { isLoading = false }

        let client = client
        let previous = Dictionary(apps.map { ($0.id, $0) }, uniquingKeysWith: { first, _ in first })

        // Indexes first, all at once.
        var found: [DirectoryApp] = []
        var errors: [URL: String] = [:]
        var titles: [URL: String] = [:]
        var enrollment: [URL: URL] = [:]

        await withTaskGroup(of: (URL, Result<DirectoryIndex, any Error>).self) { group in
            for source in sources {
                group.addTask {
                    do { return (source, .success(try await client.index(at: source))) }
                    catch { return (source, .failure(error)) }
                }
            }

            for await (source, result) in group {
                switch result {
                case .success(let index):
                    if let title = index.title { titles[source] = title }
                    if let url = index.deviceEnrollmentURL { enrollment[source] = url }
                    for entry in index.apps where entry.isInstallableOnDevice {
                        var app = DirectoryApp(entry: entry, source: source, sourceTitle: index.title, feed: .loading)
                        // Keep what was on screen until the new feed lands.
                        if let old = previous[app.id] { app.feed = old.feed }
                        found.append(app)
                    }
                case .failure(let error):
                    errors[source] = error.localizedDescription
                }
            }
        }

        let order = Dictionary(uniqueKeysWithValues: sources.enumerated().map { ($1, $0) })
        apps = found.sorted {
            (order[$0.source] ?? 0, $0.name.localizedLowercase) < (order[$1.source] ?? 0, $1.name.localizedLowercase)
        }
        sourceErrors = errors
        sourceTitles = titles
        enrollmentURLs = enrollment

        // Then every device feed, all at once.
        await withTaskGroup(of: (String, DirectoryApp.Feed).self) { group in
            for app in apps {
                guard let feedURL = app.entry.deviceAppcastURL else { continue }
                let id = app.id
                group.addTask {
                    do {
                        let feed = try await client.feed(at: feedURL)
                        return (id, .loaded(title: feed.title, builds: feed.updates))
                    } catch {
                        return (id, .failed(error.localizedDescription))
                    }
                }
            }

            for await (id, feed) in group {
                if let index = apps.firstIndex(where: { $0.id == id }) {
                    apps[index].feed = feed
                }
            }
        }

        lastRefreshed = .now
    }

    // MARK: Self-update

    /// Sparkley's own listing, when an index carries it.
    var thisApp: DirectoryApp? {
        apps.first(where: \.isThisApp)
    }

    /// A newer build of Sparkley itself, on the default channel, that this
    /// device can run.
    var selfUpdate: SparkleyUpdate? {
        guard let thisApp else { return nil }
        let current = Installer.currentBuild

        return thisApp.builds.first { build in
            build.channel == nil
                && build.version > current
                && build.minimumSystemVersion.map { Installer.supports($0) } ?? true
        }
    }
}
