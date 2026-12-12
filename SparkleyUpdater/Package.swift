// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "SparkleyUpdater",
    platforms: [
        .iOS(.v17),
        // Host platform, so `swift test` can exercise the parsing and
        // ordering rules without a simulator.
        .macOS(.v14),
    ],
    products: [
        .library(name: "SparkleyUpdater", targets: ["SparkleyUpdater"]),
    ],
    targets: [
        .target(
            name: "SparkleyUpdater",
            swiftSettings: [
                /*
                 Everything that reaches the network or hands the system an
                 `itms-services` URL is compiled out unless this is defined,
                 so a release build carries no self-update code at all — that
                 is what gets an app rejected from the App Store.

                 SwiftPM does not inherit SWIFT_ACTIVE_COMPILATION_CONDITIONS
                 from the app target, so the condition is tied to the build
                 configuration here rather than set by the consuming app. See
                 README "Shipping safely" for ad-hoc Release builds.
                 */
                .define("SPARKLEY_ENABLED", .when(configuration: .debug)),
            ]
        ),
        .testTarget(
            name: "SparkleyUpdaterTests",
            dependencies: ["SparkleyUpdater"],
            resources: [.copy("Fixtures")]
        ),
    ]
)
