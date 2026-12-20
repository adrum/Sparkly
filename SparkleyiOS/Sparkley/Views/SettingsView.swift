import SwiftUI

struct SettingsView: View {
    @Environment(DirectoryStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    @Environment(\.openURL) private var openURL
    @State private var newSource = ""
    @State private var invalidSource = false

    var body: some View {
        NavigationStack {
            Form {
                Section {
                    ForEach(store.sources, id: \.self) { source in
                        NavigationLink {
                            SourceEditView(source: source)
                        } label: {
                            VStack(alignment: .leading, spacing: 2) {
                                Text(store.displayName(for: source))
                                Text(source.absoluteString)
                                    .font(.caption.monospaced())
                                    .foregroundStyle(.secondary)
                                    .lineLimit(1)
                                    .truncationMode(.middle)
                            }
                        }
                    }
                    .onDelete { offsets in
                        store.removeSources(at: offsets)
                        Task { await store.refresh() }
                    }

                    HStack {
                        TextField("https://builds.example.com", text: $newSource)
                            .textContentType(.URL)
                            .keyboardType(.URL)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled()
                            .onSubmit(add)
                        Button("Add", action: add)
                            .disabled(newSource.trimmingCharacters(in: .whitespaces).isEmpty)
                    }
                } header: {
                    Text("Index Sources")
                } footer: {
                    Text("A sparkley-index.json URL, or a site that serves one at its root. Tap one to rename or change it; swipe to remove it.")
                }

                Section {
                    LabeledContent("Model", value: UIDevice.current.model)
                    LabeledContent("iOS", value: UIDevice.current.systemVersion)

                    // In Safari, not in-app: only Safari can install the
                    // enrollment profile that reports the UDID.
                    ForEach(store.sources.filter { store.enrollmentURLs[$0] != nil }, id: \.self) { source in
                        Button {
                            if let url = store.enrollmentURLs[source] { openURL(url) }
                        } label: {
                            Label {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text("Register This Device")
                                    if store.enrollmentURLs.count > 1 {
                                        Text(store.displayName(for: source))
                                            .font(.caption)
                                            .foregroundStyle(.secondary)
                                    }
                                }
                            } icon: {
                                Image(systemName: "checkmark.seal")
                            }
                        }
                    }
                } header: {
                    Text("This Device")
                } footer: {
                    Text(store.enrollmentURLs.isEmpty
                        ? "Builds install only on devices registered in their provisioning profile. iOS doesn't let apps read the UDID; get it from Finder, or from Sparkley on a Mac with this device connected."
                        : "Builds install only on devices registered in their provisioning profile. Registering opens Safari, which downloads a profile that tells the build server this device's UDID, then removes itself. Install it from Settings when asked.")
                }

                Section("About") {
                    LabeledContent("Version", value: Installer.currentDisplayVersion)
                    if let updated = store.lastRefreshed {
                        LabeledContent("Last Refreshed") {
                            Text(updated, format: .relative(presentation: .named))
                        }
                    }
                }
            }
            .navigationTitle("Settings")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .confirmationAction) {
                    Button("Done") { dismiss() }
                }
            }
            .alert("Not an Index URL", isPresented: $invalidSource) {
                Button("OK", role: .cancel) {}
            } message: {
                Text("Enter an https address, or one that's already in the list.")
            }
        }
    }

    private func add() {
        if store.addSource(newSource) {
            newSource = ""
            Task { await store.refresh() }
        } else {
            invalidSource = true
        }
    }
}
