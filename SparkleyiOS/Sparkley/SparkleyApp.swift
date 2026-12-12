import SwiftUI

@main
struct SparkleyApp: App {
    @State private var store = DirectoryStore()

    var body: some Scene {
        WindowGroup {
            RootView()
                .environment(store)
        }
    }
}
