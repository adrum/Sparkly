import Foundation
import SparklyUpdater

/// Fetches indexes and device feeds. Stateless, so it can run anywhere.
struct DirectoryClient: Sendable {
    var session: URLSession = .shared

    enum Failure: LocalizedError {
        case http(Int, URL)

        var errorDescription: String? {
            switch self {
            case let .http(status, url):
                "\(url.host() ?? url.absoluteString) answered \(status)."
            }
        }
    }

    func index(at url: URL) async throws -> DirectoryIndex {
        do {
            return try JSONDecoder().decode(DirectoryIndex.self, from: await fetch(url))
        } catch Failure.http(404, _) where url.lastPathComponent == Self.indexFile {
            // Sites published before the rename have only the old file.
            let legacy = url.deletingLastPathComponent().appending(path: Self.legacyIndexFile)
            return try JSONDecoder().decode(DirectoryIndex.self, from: await fetch(legacy))
        }
    }

    static let indexFile = "sparkly-index.json"
    static let legacyIndexFile = "sparkley-index.json"

    func feed(at url: URL) async throws -> AppcastFeed {
        try AppcastFeed.parse(await fetch(url), feedURL: url)
    }

    private func fetch(_ url: URL) async throws -> Data {
        // Builds land several times a day; a cached feed hides the newest one.
        let request = URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 20)
        let (data, response) = try await session.data(for: request)

        if let http = response as? HTTPURLResponse, !(200 ..< 300).contains(http.statusCode) {
            throw Failure.http(http.statusCode, url)
        }

        return data
    }
}
