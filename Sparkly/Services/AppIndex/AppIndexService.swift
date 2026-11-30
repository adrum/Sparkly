import Foundation

actor AppIndexService {
    private let session: URLSession
    private var indexURLs: [URL] = []
    private var cachedIndex: AppIndex?
    private let parser = AppcastParser()

    init(session: URLSession = .shared) {
        self.session = session
    }

    /// Configure with a single index URL (legacy support)
    func configure(indexURL: URL) {
        self.indexURLs = [indexURL]
        self.cachedIndex = nil
    }

    /// Configure with multiple index URLs
    func configure(indexURLs: [URL]) {
        self.indexURLs = indexURLs
        self.cachedIndex = nil
    }

    var configuredIndexURL: URL? {
        indexURLs.first
    }

    var configuredIndexURLs: [URL] {
        indexURLs
    }

    /// Fetch a single index (uses first configured URL for legacy compatibility)
    func fetchIndex() async throws -> AppIndex {
        guard let indexURL = indexURLs.first else {
            throw SparklyError.noIndexConfigured
        }

        return try await fetchIndex(from: indexURL)
    }

    /// Fetch and merge all configured indexes.
    ///
    /// A source that fails is reported rather than swallowed: one unreachable
    /// feed still lets the others load, but the caller learns which one went
    /// missing. When *every* source fails this throws, because an empty list
    /// and "nothing published yet" are indistinguishable otherwise — the case
    /// that bites whenever a `.test` host is configured and you are off its
    /// network.
    func fetchAllIndexes() async throws -> IndexFetchResult {
        guard !indexURLs.isEmpty else {
            throw SparklyError.noIndexConfigured
        }

        enum Outcome: Sendable {
            case loaded(AppIndex)
            case failed(IndexSourceFailure)
        }

        // Fetch all indexes in parallel.
        let outcomes = await withTaskGroup(of: Outcome.self) { group in
            for url in indexURLs {
                group.addTask {
                    do {
                        return .loaded(try await self.fetchIndex(from: url))
                    } catch {
                        return .failed(
                            IndexSourceFailure(url: url, message: error.localizedDescription)
                        )
                    }
                }
            }

            var results: [Outcome] = []
            for await outcome in group {
                results.append(outcome)
            }
            return results
        }

        let indexes = outcomes.compactMap { outcome -> AppIndex? in
            guard case .loaded(let index) = outcome else { return nil }
            return index
        }

        let failures = outcomes.compactMap { outcome -> IndexSourceFailure? in
            guard case .failed(let failure) = outcome else { return nil }
            return failure
        }

        guard !indexes.isEmpty else {
            throw SparklyError.allIndexSourcesFailed(failures)
        }

        let mergedIndex = AppIndex(
            version: indexes.first?.version ?? 1,
            title: indexes.count == 1 ? indexes.first?.title : "Combined Index",
            apps: indexes.flatMap { $0.apps }
        )

        cachedIndex = mergedIndex

        return IndexFetchResult(
            index: mergedIndex,
            failures: failures,
            sourceCount: indexURLs.count
        )
    }

    private func fetchIndex(from url: URL) async throws -> AppIndex {
        do {
            let data = try await fetchData(from: url)
            let decoder = JSONDecoder()
            return try decoder.decode(AppIndex.self, from: data)
        } catch let error as DecodingError {
            throw SparklyError.indexDecodingFailed(underlying: error)
        } catch let error as SparklyError {
            throw error
        } catch {
            throw SparklyError.indexFetchFailed(underlying: error)
        }
    }

    private func fetchData(from url: URL) async throws -> Data {
        if url.isFileURL {
            return try Data(contentsOf: url)
        } else {
            let (data, _) = try await session.data(from: url)
            return data
        }
    }

    func fetchAppcast(for app: AppEntry) async throws -> [AppcastItem] {
        let feeds = app.feeds

        guard !feeds.isEmpty else {
            throw SparklyError.noFeedsForApp(app.name)
        }

        var items: [AppcastItem] = []
        var firstFailure: Error?

        // Each feed is additive: one failing must not hide the builds another
        // loaded, which matters most for an app published across two feeds
        // where only the device one is reachable off-network.
        for feed in feeds {
            do {
                items += try await fetchAppcast(from: feed.url, flavor: feed.flavor)
            } catch {
                firstFailure = firstFailure ?? error
            }
        }

        // Only a total failure is worth reporting; a partial list is useful.
        if items.isEmpty, let firstFailure {
            throw firstFailure
        }

        return items
    }

    private func fetchAppcast(from url: URL, flavor: BuildFlavor) async throws -> [AppcastItem] {
        do {
            let data = try await fetchData(from: url)
            return try parser.parse(data: data).map { item in
                var item = item
                item.flavor = flavor
                return item
            }
        } catch let error as SparklyError {
            throw error
        } catch {
            throw SparklyError.appcastFetchFailed(url, underlying: error)
        }
    }

    func fetchAllAppcasts(for index: AppIndex) async throws -> [AppWithBuilds] {
        try await withThrowingTaskGroup(of: AppWithBuilds?.self) { group in
            for app in index.apps {
                group.addTask {
                    do {
                        let builds = try await self.fetchAppcast(for: app)
                        let sortedBuilds = builds.sorted { $0.pubDate > $1.pubDate }
                        return AppWithBuilds(app: app, builds: sortedBuilds)
                    } catch {
                        print("Failed to fetch appcast for \(app.name): \(error)")
                        return AppWithBuilds(app: app, builds: [])
                    }
                }
            }

            var results: [AppWithBuilds] = []
            for try await appWithBuilds in group {
                if let appWithBuilds {
                    results.append(appWithBuilds)
                }
            }
            return results.sorted { $0.app.name.localizedCaseInsensitiveCompare($1.app.name) == .orderedAscending }
        }
    }

    func getCachedIndex() -> AppIndex? {
        cachedIndex
    }
}
