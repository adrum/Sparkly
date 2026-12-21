import SwiftUI

@main
struct SparklyApp: App {
    @State private var store = DirectoryStore()

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(store)
        }
    }
}
