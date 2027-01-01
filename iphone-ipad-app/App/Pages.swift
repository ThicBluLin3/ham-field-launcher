import UIKit
import UniformTypeIdentifiers
import WebKit

/// Gives the web view the pages that come with the app. They are copied from
/// docs in the project when the app is built, so they open with no signal.
final class Pages: NSObject, WKURLSchemeHandler {
    static let scheme = "lpr"
    static let start = URL(string: "lpr://localhost/forms/index.html")!

    private var tasks: [ObjectIdentifier: Task<Void, Never>] = [:]
    private let root = Bundle.main.resourceURL!.appendingPathComponent("pages", isDirectory: true).standardizedFileURL

    func webView(_ webView: WKWebView, start task: WKURLSchemeTask) {
        guard let url = task.request.url else { return task.didFailWithError(URLError(.badURL)) }
        if url.path.hasPrefix("/pota/") { return spots(url, task) }
        let file = root.appendingPathComponent(url.path).standardizedFileURL
        guard file.path.hasPrefix(root.path + "/"), var data = try? Data(contentsOf: file) else { return answer(task, url, 404, "text/plain", Data()) }
        if file.pathExtension == "js", UIDevice.current.userInterfaceIdiom == .pad { data = Self.forPad(data) }
        let type = file.pathExtension == "js" ? "text/javascript" : UTType(filenameExtension: file.pathExtension)?.preferredMIMEType ?? "application/octet-stream"
        answer(task, url, 200, type, data)
    }

    func webView(_ webView: WKWebView, stop task: WKURLSchemeTask) {
        tasks.removeValue(forKey: ObjectIdentifier(task))?.cancel()
    }

    /// Asks POTA's server for the page. Only its own address is ever used.
    private func spots(_ url: URL, _ task: WKURLSchemeTask) {
        #if DEBUG
        if let made = ProcessInfo.processInfo.environment["LPR_SPOTS"] { return answer(task, url, 200, "application/json", Data(made.utf8)) } // for the store pictures
        #endif
        var to = URLComponents(url: url, resolvingAgainstBaseURL: false)!
        to.scheme = "https"
        to.host = "api.pota.app"
        to.percentEncodedPath = String(to.percentEncodedPath.dropFirst("/pota".count))
        let id = ObjectIdentifier(task), request = URLRequest(url: to.url!, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 20)
        tasks[id] = Task { @MainActor [weak self] in
            var status = 502, data = Data()
            if let (d, r) = try? await URLSession.shared.data(for: request) { data = d; status = (r as? HTTPURLResponse)?.statusCode ?? 502 }
            guard let self, self.tasks.removeValue(forKey: id) != nil else { return } // stopped meanwhile
            self.answer(task, url, status, "application/json", data)
        }
    }

    private func answer(_ task: WKURLSchemeTask, _ url: URL, _ status: Int, _ type: String, _ data: Data) {
        let text = type.hasPrefix("text/") || type.hasSuffix("json")
        task.didReceive(HTTPURLResponse(url: url, statusCode: status, httpVersion: "HTTP/1.1", headerFields: [
            "Content-Type": text ? type + "; charset=utf-8" : type, "Content-Length": "\(data.count)", "Cache-Control": "no-store",
        ])!)
        task.didReceive(data)
        task.didFinish()
    }

    /// The pages say "phone". On an iPad they should not.
    private static func forPad(_ data: Data) -> Data {
        var s = String(decoding: data, as: UTF8.self)
        for word in ["this", "the", "your", "This", "The", "Your"] { s = s.replacingOccurrences(of: "\(word) phone", with: "\(word) iPad") }
        return Data(s.utf8)
    }
}
