import Foundation

/// Where the app keeps its files. The phone's own backup includes it.
enum Folder {
    static let url: URL = {
        let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0]
        return base.appendingPathComponent("LetsPlayRadio", isDirectory: true)
    }()

    static func make(_ name: String) throws -> URL {
        let dir = url.appendingPathComponent(name, isDirectory: true)
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        return dir
    }

    static func empty() { try? FileManager.default.removeItem(at: url) }
}

/// What the pages keep, one file for each entry. The pages work from their own
/// storage, which is filled from these files each time the app opens. So the
/// files are what counts, not the web view's storage.
enum Saved {
    static func isOurs(_ key: String) -> Bool { key.hasPrefix("ics.") && key.count < 200 }

    private static func file(_ key: String) throws -> URL {
        let name = Data(key.utf8).map { String(format: "%02x", $0) }.joined()
        return try Folder.make("saved").appendingPathComponent(name)
    }

    static func all() -> [String: String] {
        guard let dir = try? Folder.make("saved"),
              let files = try? FileManager.default.contentsOfDirectory(at: dir, includingPropertiesForKeys: nil) else { return [:] }
        var out: [String: String] = [:]
        for f in files {
            if let key = decode(f.lastPathComponent), isOurs(key), let v = try? String(contentsOf: f, encoding: .utf8) { out[key] = v }
        }
        return out
    }

    /// Writes the entry whole or not at all. No value removes it.
    static func put(_ key: String, _ value: String?) throws {
        let f = try file(key)
        if let value {
            try Data(value.utf8).write(to: f, options: .atomic)
        } else if FileManager.default.fileExists(atPath: f.path) {
            try FileManager.default.removeItem(at: f)
        }
    }

    private static func decode(_ hex: String) -> String? {
        let c = Array(hex)
        guard c.count % 2 == 0 else { return nil }
        var bytes: [UInt8] = []
        for i in stride(from: 0, to: c.count, by: 2) {
            guard let b = UInt8(String(c[i...i + 1]), radix: 16) else { return nil }
            bytes.append(b)
        }
        return String(bytes: bytes, encoding: .utf8)
    }
}
