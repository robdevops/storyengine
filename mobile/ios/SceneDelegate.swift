import Capacitor
import UIKit

/// The app's one window, with the page in it, which gets the notifications' plugin (Notes, in AppDelegate.swift).
class SceneDelegate: UIResponder, UIWindowSceneDelegate {
    var window: UIWindow?

    func scene(_ scene: UIScene, willConnectTo session: UISceneSession, options: UIScene.ConnectionOptions) {
        guard let scene = scene as? UIWindowScene else { return }
        clearInbox(options.urlContexts.map { $0.url.lastPathComponent })
        window = UIWindow(windowScene: scene)
        window?.rootViewController = PageViewController()
        window?.makeKeyAndVisible()
        SceneDelegateProxy.shared.scene(scene, willConnectTo: session, options: options)
    }

    /// Deletes the files other apps sent before, which the player has copied by now. iOS leaves that to the app.
    private func clearInbox(_ coming: [String]) {
        let files = FileManager.default
        guard let inbox = files.urls(for: .documentDirectory, in: .userDomainMask).first?.appendingPathComponent("Inbox") else { return }
        for file in (try? files.contentsOfDirectory(at: inbox, includingPropertiesForKeys: nil)) ?? [] where !coming.contains(file.lastPathComponent) {
            try? files.removeItem(at: file)
        }
    }

    func scene(_ scene: UIScene, openURLContexts contexts: Set<UIOpenURLContext>) {
        SceneDelegateProxy.shared.scene(scene, openURLContexts: contexts)
    }

    func scene(_ scene: UIScene, continue activity: NSUserActivity) {
        SceneDelegateProxy.shared.scene(scene, continue: activity)
    }
}

class PageViewController: CAPBridgeViewController {
    override func capacitorDidLoad() {
        let notes = Notes()
        bridge?.registerPluginInstance(notes)
        Notes.ready(notes)
    }
}
