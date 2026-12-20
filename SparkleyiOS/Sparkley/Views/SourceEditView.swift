import SwiftUI

/// Renames an index source, changes its address, or removes it.
struct SourceEditView: View {
    @Environment(DirectoryStore.self) private var store
    @Environment(\.dismiss) private var dismiss
    let source: URL

    @State private var name = ""
    @State private var address = ""
    @State private var invalid = false
    @State private var confirmingDelete = false

    var body: some View {
        Form {
            Section {
                TextField(store.sourceTitles[source] ?? source.host() ?? "Name", text: $name)
                    .textInputAutocapitalization(.words)
            } header: {
                Text("Name")
            } footer: {
                Text("Leave it empty to use the index's own title.")
            }

            Section("Address") {
                TextField("https://builds.example.com", text: $address, axis: .vertical)
                    .font(.body.monospaced())
                    .textContentType(.URL)
                    .keyboardType(.URL)
                    .textInputAutocapitalization(.never)
                    .autocorrectionDisabled()
            }

            Section {
                Button("Remove Index", role: .destructive) { confirmingDelete = true }
            }
        }
        .navigationTitle(store.displayName(for: source))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar {
            ToolbarItem(placement: .confirmationAction) {
                Button("Save", action: save)
                    .disabled(address.trimmingCharacters(in: .whitespaces).isEmpty)
            }
        }
        .onAppear {
            name = store.sourceNames[source] ?? ""
            address = source.absoluteString
        }
        .alert("Not an Index URL", isPresented: $invalid) {
            Button("OK", role: .cancel) {}
        } message: {
            Text("Enter an https address that isn't already in the list.")
        }
        .confirmationDialog(
            "Remove \(store.displayName(for: source))?",
            isPresented: $confirmingDelete,
            titleVisibility: .visible
        ) {
            Button("Remove Index", role: .destructive) {
                store.removeSource(source)
                dismiss()
                Task { await store.refresh() }
            }
        } message: {
            Text("Its apps leave the list. You can add it again later.")
        }
    }

    private func save() {
        let changedAddress = DirectoryStore.indexURL(from: address) != source
        guard store.updateSource(source, name: name, address: address) else {
            invalid = true
            return
        }

        dismiss()
        if changedAddress { Task { await store.refresh() } }
    }
}
