import Foundation

/// `sparkley-index.json`, in the schema SPEC.md "Generated index" fixes.
struct DirectoryIndex: Decodable, Sendable {
    let version: Int
    let title: String?
    let apps: [Entry]

    /// Where a tester registers this device's UDID, when the index offers it.
    let deviceEnrollmentURL: URL?

    struct Entry: Decodable, Sendable, Hashable {
        /// The platform's real bundle identifier. Not unique on its own: the
        /// index key is the pair (platform, id).
        let id: String
        let slug: String?
        let name: String
        let icon: URL?

        /// Kept as a string so a platform this app has never heard of skips
        /// one entry instead of failing the whole index.
        let platform: String

        let appcastURL: URL?
        let deviceAppcastURL: URL?

        /// An iPhone or iPad can only install the iOS hardware feed.
        var isInstallableOnDevice: Bool {
            platform == "ios" && deviceAppcastURL != nil
        }
    }

    private enum CodingKeys: String, CodingKey {
        case version, title, apps, deviceEnrollmentURL
    }

    init(from decoder: any Decoder) throws {
        let container = try decoder.container(keyedBy: CodingKeys.self)
        version = try container.decode(Int.self, forKey: .version)
        title = try container.decodeIfPresent(String.self, forKey: .title)
        // Optional and new: a malformed value hides the button, not the index.
        deviceEnrollmentURL = (try? container.decodeIfPresent(URL.self, forKey: .deviceEnrollmentURL))
            .flatMap { $0 }
            .flatMap { $0.scheme?.lowercased() == "https" ? $0 : nil }

        // One malformed entry should not hide the rest of the directory.
        apps = try container.decode([Lossy<Entry>].self, forKey: .apps).compactMap(\.value)
    }
}

private struct Lossy<Value: Decodable>: Decodable {
    let value: Value?

    init(from decoder: any Decoder) throws {
        value = try? decoder.singleValueContainer().decode(Value.self)
    }
}
