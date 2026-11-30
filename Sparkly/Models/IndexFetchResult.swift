import Foundation

/// One index source that could not be read.
///
/// Carried rather than swallowed so the sidebar can say *which* feed is
/// unreachable, instead of leaving an empty list that looks the same as
/// "nothing has been published yet".
struct IndexSourceFailure: Sendable, Hashable, Identifiable {
    let url: URL
    let message: String

    var id: String { url.absoluteString }

    /// Host alone, which is what identifies a source to someone reading it.
    var displayName: String { url.host ?? url.absoluteString }
}

/// The outcome of reading every configured index source.
struct IndexFetchResult: Sendable {
    let index: AppIndex

    /// Sources that failed. Empty on a clean refresh.
    let failures: [IndexSourceFailure]

    /// How many sources were attempted, for "1 of 2 unreachable" phrasing.
    let sourceCount: Int

    var isPartial: Bool { !failures.isEmpty }

    /// Phrasing for a non-fatal warning, or nil when everything loaded.
    ///
    /// A single source names the host, because with one failure that is the
    /// useful fact; several are counted instead of listed, to keep it to a line.
    var partialFailureSummary: String? {
        guard !failures.isEmpty else { return nil }

        if failures.count == 1, let only = failures.first {
            return "Could not reach \(only.displayName)."
        }

        return "Could not reach \(failures.count) of \(sourceCount) index sources."
    }
}
