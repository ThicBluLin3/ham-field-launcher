import UIKit

@main
final class AppDelegate: UIResponder, UIApplicationDelegate {
    func application(_ application: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
        #if DEBUG
        if ProcessInfo.processInfo.arguments.contains("-fresh") { Folder.empty() } // the tests start with nothing saved
        // The store pictures show made-up entries, which the test passes in.
        if let s = ProcessInfo.processInfo.environment["LPR_SAMPLE"], let all = try? JSONDecoder().decode([String: String].self, from: Data(s.utf8)) {
            for (key, value) in all where Saved.isOurs(key) { try? Saved.put(key, value) }
        }
        #endif
        return true
    }
}

final class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession, options: UIScene.ConnectionOptions) {
        guard let scene = scene as? UIWindowScene else { return }
        let window = UIWindow(windowScene: scene)
        window.rootViewController = MainController()
        window.makeKeyAndVisible()
        self.window = window
    }
}
