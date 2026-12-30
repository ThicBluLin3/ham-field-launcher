import Foundation

/// What the pages get for nothing is null.
func orNull(_ v: Any?) -> Any { v ?? NSNull() }

/// POTA's list of parks, kept in the app so it can be searched with no signal.
actor Parks {
    static let shared = Parks()
    static let source = URL(string: "https://pota.app/all_parks_ext.csv")!
    static let fewest = 1000 // a list shorter than this is a bad file

    struct Park {
        var ref, name, place: String
        var lat, lon: Double?
    }
    struct Problem: Error {}

    private var list: [Park]?
    private var busy = false

    private func file() throws -> URL { try Folder.make("parks").appendingPathComponent("parks.txt") }

    private func parks() -> [Park] {
        if let list { return list }
        guard let text = try? String(contentsOf: file(), encoding: .utf8) else { return [] }
        let l = text.split(separator: "\n").compactMap { line -> Park? in
            let v = line.split(separator: "\t", omittingEmptySubsequences: false).map(String.init)
            return v.count == 5 ? Park(ref: v[0], name: v[1], place: v[2], lat: Double(v[3]), lon: Double(v[4])) : nil
        }
        list = l
        return l
    }

    func info() -> [String: Any]? {
        guard let f = try? file(), let a = try? FileManager.default.attributesOfItem(atPath: f.path), let d = a[.modificationDate] as? Date else { return nil }
        let n = parks().count
        return n == 0 ? nil : ["date": d.timeIntervalSince1970 * 1000, "count": n]
    }

    /// Gets the newest list. The saved one stays until the new one is complete.
    func load() async throws -> [String: Any]? {
        if busy { throw Problem() }
        busy = true
        defer { busy = false }
        let (data, answer) = try await URLSession.shared.data(from: Self.source)
        guard (answer as? HTTPURLResponse)?.statusCode == 200 else { throw Problem() }
        let new = Self.read(data)
        guard new.count >= Self.fewest, new.count * 2 >= parks().count else { throw Problem() }
        let text = new.map { p in [p.ref, p.name, p.place, p.lat.map { "\($0)" } ?? "", p.lon.map { "\($0)" } ?? ""].joined(separator: "\t") }.joined(separator: "\n")
        try Data(text.utf8).write(to: file(), options: .atomic)
        list = new
        return info()
    }

    /// The active parks in POTA's file.
    static func read(_ data: Data) -> [Park] {
        var at: [Int]?, out: [Park] = []
        rows(data) { v in
            guard let c = at else {
                let head = v.map { $0.trimmingCharacters(in: CharacterSet(charactersIn: "\u{feff}")) }
                let found = ["reference", "name", "active", "locationDesc", "latitude", "longitude"].compactMap { head.firstIndex(of: $0) }
                if found.count == 6 { at = found }
                return found.count == 6
            }
            guard v.count > c.max()!, v[c[2]] == "1" else { return true }
            var p = Park(ref: plain(v[c[0]]), name: plain(v[c[1]]), place: plain(v[c[3]]), lat: Double(v[c[4]]), lon: Double(v[c[5]]))
            if p.lat == nil || p.lon == nil || (p.lat == 0 && p.lon == 0) { p.lat = nil; p.lon = nil }
            out.append(p)
            return true
        }
        return out
    }

    private static func plain(_ s: String) -> String {
        s.split(whereSeparator: { $0.isWhitespace || $0.isNewline }).joined(separator: " ")
    }

    /// Reads a CSV file row by row, until each says to stop.
    private static func rows(_ data: Data, each: ([String]) -> Bool) {
        var row: [String] = [], cell: [UInt8] = [], quoted = false, was: UInt8 = 0
        func end() { row.append(String(decoding: cell, as: UTF8.self)); cell.removeAll(keepingCapacity: true) }
        for b in data {
            if quoted {
                if b == 34 { quoted = false } else { cell.append(b) }
            } else {
                switch b {
                case 34: // two quotes in a quoted cell stand for one
                    if was == 34 { cell.append(34) }
                    quoted = true
                case 44: end()
                case 13: break
                case 10:
                    end()
                    if !each(row) { return }
                    row.removeAll(keepingCapacity: true)
                default: cell.append(b)
                }
            }
            was = b
        }
        if !cell.isEmpty || !row.isEmpty { end(); _ = each(row) }
    }

    /// The parks whose number, name or place has all the words, nearest first.
    func find(_ q: String, lat: Double?, lon: Double?) -> [String: Any] {
        let words = q.lowercased().split(separator: " ").map(String.init)
        var hits: [(park: Park, km: Double)] = []
        for p in parks() {
            if !words.isEmpty {
                let text = "\(p.ref) \(p.name) \(p.place)".lowercased()
                if !words.allSatisfy(text.contains) { continue }
            }
            var km = Double.infinity
            if let lat, let lon, let a = p.lat, let b = p.lon { km = Self.km(lat, lon, a, b) }
            hits.append((p, km))
        }
        hits.sort { $0.km != $1.km ? $0.km < $1.km : $0.park.ref < $1.park.ref }
        return ["total": hits.count, "parks": hits.prefix(40).map { h -> [String: Any] in
            ["ref": h.park.ref, "name": h.park.name, "where": h.park.place, "lat": orNull(h.park.lat), "lon": orNull(h.park.lon)]
        }]
    }

    private static func km(_ a: Double, _ b: Double, _ c: Double, _ d: Double) -> Double {
        let r = Double.pi / 180, x = sin((c - a) * r / 2), y = sin((d - b) * r / 2)
        return 12742 * asin(min(1, sqrt(x * x + cos(a * r) * cos(c * r) * y * y)))
    }
}
