import Capacitor
import UIKit
import UserNotifications

@main
class AppDelegate: UIResponder, UIApplicationDelegate {
    private let shown = Shown()

    // (set this early, so that a tap that starts the app is told too)
    func application(_ app: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
        UNUserNotificationCenter.current().delegate = shown
        return true
    }
}

/// What becomes of a notification that iOS shows.
class Shown: NSObject, UNUserNotificationCenterDelegate {
    // One that comes while the app is on the screen is shown as well: the player asks for those itself.
    func userNotificationCenter(_ center: UNUserNotificationCenter, willPresent note: UNNotification, withCompletionHandler done: @escaping (UNNotificationPresentationOptions) -> Void) {
        done([.banner, .list, .sound])
    }

    func userNotificationCenter(_ center: UNUserNotificationCenter, didReceive tap: UNNotificationResponse, withCompletionHandler done: @escaping () -> Void) {
        Notes.opened(tap.notification.request.content.userInfo["chat"] as? String ?? "")
        done()
    }
}

/// The page's side of the notifications (app.js): the permission, and a list {at, title, body, chat, loud} in order of
/// time, which iOS keeps and shows, each when it is due, also with the app closed or the phone restarted. They come in one
/// group. Unlike Android's, one shown while the app is closed can't take the place of the one before. "pic" is their story's
/// picture, a data address, shown beside the words.
class Notes: CAPPlugin, CAPBridgedPlugin {
    let identifier = "Notes"
    let jsName = "Notes"
    let pluginMethods: [CAPPluginMethod] = ["set", "checkPermissions", "requestPermissions"].map { CAPPluginMethod(name: $0, returnType: CAPPluginReturnPromise) }
    private static weak var page: Notes?
    private static var early: String? // the chat of a tap that came before the page
    private let center = UNUserNotificationCenter.current()

    static func ready(_ notes: Notes) {
        page = notes
        if let chat = early { opened(chat) }
    }

    // A notification tapped: its chat, kept until the page asks for it.
    static func opened(_ chat: String) {
        early = page == nil ? chat : nil
        page?.notifyListeners("opened", data: ["chat": chat], retainUntilConsumed: true)
    }

    // keep: those shown stay. Of those due by now the last is shown at once, and the rest wait.
    @objc func set(_ call: CAPPluginCall) {
        center.removeAllPendingNotificationRequests()
        if !call.getBool("keep", false) { center.removeAllDeliveredNotifications() }
        let list = call.getArray("list", []).compactMap { $0 as? JSObject }
        let pic = Notes.picture(call.getString("pic", ""))
        let wait = { (n: JSObject) in ((n["at"] as? NSNumber)?.doubleValue ?? 0) / 1000 - Date().timeIntervalSince1970 }
        if let due = list.last(where: { wait($0) <= 0 }) { add(due, "now", nil, pic) }
        for (i, n) in list.filter({ wait($0) > 0 }).prefix(60).enumerated() { // (iOS keeps 64 at most)
            add(n, "ahead \(i)", UNTimeIntervalNotificationTrigger(timeInterval: max(wait(n), 1), repeats: false), pic)
        }
        call.resolve()
    }

    // The picture as a PNG, as iOS takes no WebP here; nil for none, or one that can't be read.
    private static func picture(_ url: String) -> Data? {
        guard let comma = url.firstIndex(of: ","), let data = Data(base64Encoded: String(url[url.index(after: comma)...])) else { return nil }
        return UIImage(data: data)?.pngData()
    }

    private func add(_ n: JSObject, _ id: String, _ when: UNNotificationTrigger?, _ pic: Data?) {
        let note = UNMutableNotificationContent()
        note.title = n["title"] as? String ?? ""
        note.body = n["body"] as? String ?? ""
        note.userInfo = ["chat": n["chat"] as? String ?? ""]
        note.threadIdentifier = "story"
        if (n["loud"] as? NSNumber)?.boolValue == true { note.sound = .default }
        if let pic { // (iOS takes the file away into its own keeping, so each has one)
            let file = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString + ".png")
            if (try? pic.write(to: file)) != nil, let shown = try? UNNotificationAttachment(identifier: "", url: file) { note.attachments = [shown] }
        }
        center.add(UNNotificationRequest(identifier: id, content: note, trigger: when))
    }

    @objc override func checkPermissions(_ call: CAPPluginCall) {
        Notes.tell(call)
    }

    private static func tell(_ call: CAPPluginCall) {
        UNUserNotificationCenter.current().getNotificationSettings { s in
            call.resolve(["display": s.authorizationStatus == .notDetermined ? "prompt" : s.authorizationStatus == .denied ? "denied" : "granted"])
        }
    }

    @objc override func requestPermissions(_ call: CAPPluginCall) {
        center.requestAuthorization(options: [.alert, .sound]) { _, _ in Notes.tell(call) }
    }
}
