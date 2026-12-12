import Foundation

/// A `sparkle:version` or `CFBundleVersion`, ordered the way the Sparkley spec
/// fixes: numerically.
///
/// Both `42` and `1.2.3` turn up in the wild, so comparison is componentwise
/// rather than integer-only. A value that is not numeric at all orders below
/// every numeric one, which is how "items missing a usable version sort last"
/// falls out.
public struct BuildVersion: Sendable, Hashable, Comparable, CustomStringConvertible {
    public let raw: String

    /// Dot-separated integers, or nil when `raw` is not numeric.
    let components: [Int]?

    public init(_ raw: String) {
        self.raw = raw

        let parts = raw.split(separator: ".", omittingEmptySubsequences: false)
        let parsed = parts.map { Int($0) }

        // All-or-nothing: "1.2.beta" is not a version we can order.
        self.components = parsed.allSatisfy { $0 != nil } && !parsed.isEmpty
            ? parsed.compactMap { $0 }
            : nil
    }

    public var isNumeric: Bool { components != nil }

    public var description: String { raw }

    public static func < (lhs: Self, rhs: Self) -> Bool {
        switch (lhs.components, rhs.components) {
        case let (left?, right?):
            // Compare position by position, treating a missing trailing
            // component as zero so 1.2 == 1.2.0.
            for index in 0 ..< max(left.count, right.count) {
                let l = index < left.count ? left[index] : 0
                let r = index < right.count ? right[index] : 0

                if l != r { return l < r }
            }

            return false

        case (nil, _?):
            return true

        case (_?, nil):
            return false

        case (nil, nil):
            // Neither is orderable; keep it stable and arbitrary.
            return lhs.raw < rhs.raw
        }
    }
}
