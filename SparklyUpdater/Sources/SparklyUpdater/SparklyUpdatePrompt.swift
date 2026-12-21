#if canImport(SwiftUI)
import SwiftUI

/// Drop-in prompt: checks on appear and on every foreground, and offers
/// whatever it finds in a stock alert.
///
/// Entirely optional. An app that wants its own UI should call
/// `SparklyUpdater.shared?.checkForUpdate()` and ignore this file.
public struct SparklyUpdatePrompt: ViewModifier {
    private let updater: SparklyUpdater?

    @State private var update: SparklyUpdate?
    @State private var isInstalling = false

    public init(updater: SparklyUpdater? = SparklyUpdater.shared) {
        self.updater = updater
    }

    public func body(content: Content) -> some View {
        content
            .task { await check() }
            #if os(iOS)
            .onReceive(of: UIApplication.didBecomeActiveNotification) { await check() }
            #endif
            .alert(
                "Update available",
                isPresented: Binding(
                    get: { update != nil },
                    set: { if !$0 { update = nil } }
                ),
                presenting: update
            ) { offered in
                Button("Install") {
                    isInstalling = true
                    Task { await updater?.install(offered) }
                }
                Button("Later", role: .cancel) { update = nil }
            } message: { offered in
                // iOS closes the app to install over it, which is surprising
                // enough to be worth saying before they tap.
                Text(message(for: offered))
            }
    }

    private func message(for update: SparklyUpdate) -> String {
        var lines = ["Version \(update.displayVersion) is ready to install."]

        let notes = update.releaseNotesText
        if !notes.isEmpty {
            lines.append("")
            lines.append(notes)
        }

        lines.append("")
        lines.append("The app will close while iOS installs the update.")

        return lines.joined(separator: "\n")
    }

    private func check() async {
        guard !isInstalling else { return }

        if let found = await updater?.checkForUpdateIfDue() {
            update = found
        }
    }
}

public extension View {
    /// Offers a newer ad-hoc build in a stock alert, if there is one.
    ///
    /// Does nothing when the app has no `SparklyFeedURL` in its Info.plist,
    /// or when the package was built without `SPARKLY_ENABLED`.
    func sparklyUpdatePrompt(updater: SparklyUpdater? = SparklyUpdater.shared) -> some View {
        modifier(SparklyUpdatePrompt(updater: updater))
    }
}

#if os(iOS)
private extension View {
    /// `onReceive` for a Notification, with an async handler.
    func onReceive(
        of name: Notification.Name,
        perform action: @escaping @Sendable () async -> Void
    ) -> some View {
        task {
            let notifications = NotificationCenter.default.notifications(named: name)

            for await _ in notifications {
                await action()
            }
        }
    }
}
#endif
#endif
