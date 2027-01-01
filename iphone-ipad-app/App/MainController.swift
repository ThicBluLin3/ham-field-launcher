import CoreLocation
import MessageUI
import PDFKit
import SafariServices
import UIKit
import WebKit

/// The one screen of the app: the pages, and the tabs under them.
final class MainController: UIViewController {
    private struct Tab { let at, title, symbol: String }
    private let tabs = [
        Tab(at: "", title: "Home", symbol: "house"),
        Tab(at: "spots", title: "Spots", symbol: "antenna.radiowaves.left.and.right"),
        Tab(at: "parks", title: "Parks", symbol: "tree"),
        Tab(at: "log", title: "Contacts", symbol: "list.bullet.rectangle"),
        Tab(at: "calls", title: "Callsigns", symbol: "person.text.rectangle"),
    ]
    private let bar = UITabBar()
    private let place = Place()
    private var web: WKWebView!
    private var mailed: ((String) -> Void)?
    private var exported: ((Bool) -> Void)?

    override var preferredStatusBarStyle: UIStatusBarStyle { .lightContent }

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = UIColor(named: "Head")
        let set = WKWebViewConfiguration()
        set.setURLSchemeHandler(Pages(), forURLScheme: Pages.scheme)
        set.userContentController.addScriptMessageHandler(Relay(self), contentWorld: .page, name: "lpr")
        web = WKWebView(frame: .zero, configuration: set)
        web.navigationDelegate = self
        web.uiDelegate = self
        web.isOpaque = false
        web.backgroundColor = .clear
        web.scrollView.contentInsetAdjustmentBehavior = .never
        #if DEBUG
        web.isInspectable = true
        #endif
        bar.items = tabs.enumerated().map { UITabBarItem(title: $1.title, image: UIImage(systemName: $1.symbol), tag: $0) }
        bar.selectedItem = bar.items?.first
        bar.delegate = self
        bar.overrideUserInterfaceStyle = .dark // the bar is on dark green, in light mode too
        bar.tintColor = UIColor(red: 1, green: 0xC2 / 255, blue: 0x47 / 255, alpha: 1)
        for v in [web!, bar] { v.translatesAutoresizingMaskIntoConstraints = false; view.addSubview(v) }
        NSLayoutConstraint.activate([
            web.topAnchor.constraint(equalTo: view.topAnchor), web.leadingAnchor.constraint(equalTo: view.leadingAnchor), web.trailingAnchor.constraint(equalTo: view.trailingAnchor),
            web.bottomAnchor.constraint(equalTo: bar.topAnchor),
            bar.leadingAnchor.constraint(equalTo: view.leadingAnchor), bar.trailingAnchor.constraint(equalTo: view.trailingAnchor), bar.bottomAnchor.constraint(equalTo: view.bottomAnchor),
        ])
        open()
    }

    /// Opens the pages, with what is saved now.
    private func open() {
        let saved = (try? JSONSerialization.data(withJSONObject: Saved.all())).map { String(decoding: $0, as: UTF8.self) } ?? "{}"
        let code = (try? String(contentsOf: Bundle.main.url(forResource: "native", withExtension: "js")!, encoding: .utf8)) ?? ""
        let all = "{ const mails = \(MFMailComposeViewController.canSendMail()), saved = \(saved);\n\(code)\n}"
        let scripts = web.configuration.userContentController
        scripts.removeAllUserScripts()
        scripts.addUserScript(WKUserScript(source: all, injectionTime: .atDocumentStart, forMainFrameOnly: true, in: .page))
        web.load(URLRequest(url: Pages.start))
    }

    // MARK: what the pages ask for

    fileprivate func asked(_ body: [String: Any], reply: @escaping (Any?, String?) -> Void) {
        switch body["what"] as? String {
        case "save":
            guard let key = body["key"] as? String, Saved.isOurs(key) else { return reply(nil, "key") }
            do { try Saved.put(key, body["value"] as? String); reply(true, nil) } catch { reply(nil, "full") }
        case "at":
            let at = body["at"] as? String ?? "", root = at.hasPrefix("logs/") ? "log" : at
            bar.selectedItem = bar.items?[tabs.firstIndex { $0.at == root } ?? 0]
            reply(true, nil)
        case "locate":
            place.find { reply($0, nil) }
        case "show":
            guard let f = file(body) else { return reply(nil, "file") }
            let look = UINavigationController(rootViewController: Look(f))
            look.modalPresentationStyle = .fullScreen
            present(look, animated: true)
            reply(true, nil)
        case "export":
            guard let f = file(body) else { return reply(nil, "file") }
            exported = { reply($0, nil) }
            let picker = UIDocumentPickerViewController(forExporting: [f], asCopy: true)
            picker.delegate = self
            present(picker, animated: true)
        case "share":
            guard let f = file(body) else { return reply(nil, "file") }
            let share = UIActivityViewController(activityItems: [f], applicationActivities: nil)
            var told = false // some choices in the sheet report twice
            share.completionWithItemsHandler = { _, done, _, _ in if !told { told = true; reply(done, nil) } }
            share.popoverPresentationController?.sourceView = bar
            share.popoverPresentationController?.sourceRect = CGRect(x: bar.bounds.midX, y: 0, width: 1, height: 1)
            present(share, animated: true)
        case "mail":
            guard MFMailComposeViewController.canSendMail() else { return reply("failed", nil) }
            let mail = MFMailComposeViewController()
            mail.mailComposeDelegate = self
            mail.setToRecipients(body["to"] as? [String])
            mail.setSubject(body["subject"] as? String ?? "")
            mail.setMessageBody(body["text"] as? String ?? "", isHTML: false)
            if let f = body["file"] as? [String: Any], let d = Self.data(f) { mail.addAttachmentData(d, mimeType: f["type"] as? String ?? "application/pdf", fileName: Self.name(f)) }
            mailed = { reply($0, nil) }
            present(mail, animated: true)
        case "parks":
            Task { reply(orNull(await Parks.shared.info()), nil) }
        case "parks.load":
            Task { do { reply(orNull(try await Parks.shared.load()), nil) } catch { reply(nil, "download") } }
        case "parks.find":
            let q = body["q"] as? String ?? "", lat = body["lat"] as? Double, lon = body["lon"] as? Double
            Task { reply(await Parks.shared.find(q, lat: lat, lon: lon), nil) }
        default:
            reply(nil, "unknown")
        }
    }

    private static func data(_ f: [String: Any]) -> Data? { (f["data"] as? String).flatMap { Data(base64Encoded: $0) } }
    private static func name(_ f: [String: Any]) -> String {
        let n = (f["name"] as? String ?? "").components(separatedBy: CharacterSet(charactersIn: "/\\:")).joined(separator: "-")
        return n.isEmpty || n.hasPrefix(".") ? "file" : n
    }
    /// Puts a file from the pages where other screens can read it.
    private func file(_ body: [String: Any]) -> URL? {
        guard let f = body["file"] as? [String: Any], let d = Self.data(f) else { return nil }
        let url = FileManager.default.temporaryDirectory.appendingPathComponent(Self.name(f))
        return (try? d.write(to: url, options: .atomic)) == nil ? nil : url
    }
}

/// Keeps the web view from holding on to the screen.
private final class Relay: NSObject, WKScriptMessageHandlerWithReply {
    weak var to: MainController?
    init(_ to: MainController) { self.to = to }
    func userContentController(_ c: WKUserContentController, didReceive m: WKScriptMessage) async -> (Any?, String?) {
        guard m.frameInfo.isMainFrame, m.frameInfo.securityOrigin.protocol == Pages.scheme, let to, let body = m.body as? [String: Any] else { return (nil, "refused") }
        return await withCheckedContinuation { go in to.asked(body) { go.resume(returning: ($0, $1)) } }
    }
}

extension MainController: UITabBarDelegate {
    func tabBar(_ tabBar: UITabBar, didSelect item: UITabBarItem) {
        web.evaluateJavaScript("lprNative.open?.('\(tabs[item.tag].at)')")
    }
}

extension MainController: WKNavigationDelegate, WKUIDelegate {
    func webView(_ webView: WKWebView, decidePolicyFor action: WKNavigationAction) async -> WKNavigationActionPolicy {
        guard let url = action.request.url else { return .cancel }
        if url.scheme == Pages.scheme { return .allow }
        outside(url)
        return .cancel
    }

    /// A link that opens a new window goes to Safari, inside the app.
    func webView(_ webView: WKWebView, createWebViewWith set: WKWebViewConfiguration, for action: WKNavigationAction, windowFeatures: WKWindowFeatures) -> WKWebView? {
        if let url = action.request.url { outside(url) }
        return nil
    }

    private func outside(_ url: URL) {
        if url.scheme == "https", url.host != "maps.apple.com" { present(SFSafariViewController(url: url), animated: true) }
        else if url.scheme == "https" || url.scheme == "mailto" { UIApplication.shared.open(url) }
    }

    func webViewWebContentProcessDidTerminate(_ webView: WKWebView) { open() }
}

extension MainController: MFMailComposeViewControllerDelegate, UIDocumentPickerDelegate {
    func mailComposeController(_ c: MFMailComposeViewController, didFinishWith result: MFMailComposeResult, error: Error?) {
        let said = switch result { case .sent: "sent"; case .saved: "saved"; case .cancelled: "cancelled"; default: "failed" }
        c.dismiss(animated: true)
        mailed?(said)
        mailed = nil
    }

    func documentPicker(_ c: UIDocumentPickerViewController, didPickDocumentsAt urls: [URL]) { exported?(true); exported = nil }
    func documentPickerWasCancelled(_ c: UIDocumentPickerViewController) { exported?(false); exported = nil }
}

/// Shows one PDF, with Done and a share button.
private final class Look: UIViewController {
    private let file: URL
    init(_ file: URL) { self.file = file; super.init(nibName: nil, bundle: nil) }
    required init?(coder: NSCoder) { nil }

    override func loadView() {
        let pdf = PDFView()
        pdf.autoScales = true
        pdf.document = PDFDocument(url: file)
        view = pdf
    }

    override func viewDidLoad() {
        super.viewDidLoad()
        title = file.deletingPathExtension().lastPathComponent
        navigationItem.leftBarButtonItem = UIBarButtonItem(systemItem: .done, primaryAction: UIAction { [weak self] _ in self?.dismiss(animated: true) })
        navigationItem.rightBarButtonItem = UIBarButtonItem(systemItem: .action, primaryAction: UIAction { [weak self] _ in
            guard let self else { return }
            let share = UIActivityViewController(activityItems: [file], applicationActivities: nil)
            share.popoverPresentationController?.barButtonItem = navigationItem.rightBarButtonItem
            present(share, animated: true)
        })
    }
}

/// Finds where the phone is, once each time it is asked. The codes are the web's:
/// 1 is not allowed, and 2 is not found.
final class Place: NSObject, CLLocationManagerDelegate {
    private let manager = CLLocationManager()
    private var waiting: [([String: Any]) -> Void] = []

    override init() {
        super.init()
        manager.delegate = self
        manager.desiredAccuracy = kCLLocationAccuracyHundredMeters
    }

    func find(_ done: @escaping ([String: Any]) -> Void) {
        waiting.append(done)
        if manager.authorizationStatus == .notDetermined { manager.requestWhenInUseAuthorization() } else { go() }
    }

    private func go() {
        switch manager.authorizationStatus {
        case .notDetermined: break
        case .denied, .restricted: tell(["code": 1])
        default: manager.requestLocation()
        }
    }

    private func tell(_ what: [String: Any]) {
        let all = waiting
        waiting = []
        for f in all { f(what) }
    }

    func locationManagerDidChangeAuthorization(_ m: CLLocationManager) { if !waiting.isEmpty { go() } }
    func locationManager(_ m: CLLocationManager, didUpdateLocations l: [CLLocation]) {
        if let c = l.last?.coordinate { tell(["lat": c.latitude, "lon": c.longitude]) }
    }
    func locationManager(_ m: CLLocationManager, didFailWithError error: Error) { tell(["code": (error as? CLError)?.code == .denied ? 1 : 2]) }
}
