import SparkleyUpdater
import SwiftUI

/// Sparkley is listed in the directory it reads, so it updates itself from it.
struct SelfUpdateBanner: View {
    let app: DirectoryApp
    let update: SparkleyUpdate

    var body: some View {
        HStack(spacing: 12) {
            Image(systemName: "sparkles")
                .font(.title2)
                .foregroundStyle(.tint)
                .frame(width: 44)

            VStack(alignment: .leading, spacing: 2) {
                Text("Sparkley \(update.displayVersion) is available")
                    .font(.subheadline.weight(.semibold))
                Text("You have \(Installer.currentDisplayVersion).")
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }

            Spacer(minLength: 8)

            InstallButton(build: update, isThisApp: true)
        }
        .padding(.vertical, 4)
    }
}
