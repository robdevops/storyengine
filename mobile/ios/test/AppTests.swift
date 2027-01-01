import XCTest

/// testNotifications plays test/story in the simulator as a person would: allows notifications, leaves the app, waits for the next
/// message's notification and opens it, once with the app still open behind the others and once with it closed.
/// testFile is for an app without a story of its own: it is sent a file, as from Files or a share sheet, closed and open.
final class AppTests: XCTestCase {
    let app = XCUIApplication(), home = XCUIApplication(bundleIdentifier: "com.apple.springboard")

    func picture(_ name: String, _ screen: XCUIScreenshot = XCUIScreen.main.screenshot()) {
        let shot = XCTAttachment(screenshot: screen)
        shot.name = name
        shot.lifetime = .keepAlways
        add(shot)
    }

    func text(_ words: String) -> XCUIElement {
        app.webViews.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
    }

    func see(_ words: String, _ seconds: TimeInterval = 30) {
        let there = text(words).waitForExistence(timeout: seconds)
        picture(words)
        XCTAssertTrue(there, "not on the screen: \(words)\n\(app.debugDescription)")
    }

    // Taps the words until what they lead to is there: a slow simulator can miss a tap too.
    func tap(_ words: String, until next: XCUIElement) {
        for _ in 0..<4 {
            text(words).tap()
            if next.waitForExistence(timeout: 12) { return }
        }
        picture("no answer " + words)
        XCTFail("nothing came of a tap on: \(words)\n\(app.debugDescription)")
    }

    // Presses Home until the app has left the screen: it goes with an animation, and a slow simulator can miss the press.
    func leave(_ words: String) {
        XCUIDevice.shared.press(.home)
        let left = Date().addingTimeInterval(20)
        var again = Date().addingTimeInterval(5)
        while app.state == .runningForeground && Date() < left {
            Thread.sleep(forTimeInterval: 0.2)
            if Date() > again {
                XCUIDevice.shared.press(.home)
                again = Date().addingTimeInterval(5)
            }
        }
        if app.state == .runningForeground { picture("stuck " + words) }
        XCTAssertNotEqual(app.state, .runningForeground, "the app is still in front")
    }

    // Taps the banner as it comes. A search of the Home Screen takes longer than a banner is there, so its place is tapped
    // again and again: under the clock and above the first row of icons. If none is caught, the notification is opened from the
    // Notification Centre, in each of the ways that has.
    func open(_ words: String) {
        let banner = home.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0)).withOffset(CGVector(dx: 200, dy: 74))
        let begun = Date()
        var said = "banner:"
        while Date().timeIntervalSince(begun) < 120 { // (the story's waits are of 40 seconds, and a slow simulator has taken 70)
            let before = XCUIScreen.main.screenshot()
            banner.tap()
            if app.wait(for: .runningForeground, timeout: 2) { // (a tap too many would land in the app)
                picture("shown " + words, before)
                picture("banner " + words)
                return
            }
            said += String(format: " %.0f", Date().timeIntervalSince(begun))
        }
        picture("home " + words)
        let note = home.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
        var came = false
        for (n, x) in [0.2, 0.5, 0.2].enumerated() where !came {
            let top = home.coordinate(withNormalizedOffset: CGVector(dx: x, dy: 0)), low = home.coordinate(withNormalizedOffset: CGVector(dx: x, dy: 0.85))
            top.press(forDuration: 0.05, thenDragTo: low, withVelocity: .slow, thenHoldForDuration: 0.1)
            came = note.waitForExistence(timeout: 8)
            picture("swipe \(n) " + words)
        }
        XCTAssertTrue(came, "no notification: \(words)\n\(said)\n\(home.debugDescription)")
        let ways: [(String, () -> Void)] = [
            ("touch", { note.press(forDuration: 0.15) }),
            ("twice", { note.doubleTap() }),
            ("aside", { note.swipeRight() }),
            ("held", { note.press(forDuration: 1.2) })
        ]
        for (name, way) in ways where note.exists {
            guard let seen = try? note.snapshot() else { continue } // (a banner can go between two looks at it)
            said += "\n\(name): type \(seen.elementType.rawValue), \(seen.frame)"
            way()
            let opened = app.wait(for: .runningForeground, timeout: 8)
            picture("\(name) " + words)
            if opened { return }
            let button = home.buttons["Open"]
            if button.exists { button.tap() }
            if app.wait(for: .runningForeground, timeout: 5) { return }
        }
        XCTFail("the notification didn't open the app\n\(said)\n\(home.debugDescription)")
    }

    func testFile() throws {
        continueAfterFailure = false
        guard #available(iOS 16.4, *) else { throw XCTSkip("needs iOS 16.4") }
        func file(_ name: String, _ words: String) throws -> URL {
            let url = FileManager.default.temporaryDirectory.appendingPathComponent(name)
            try ":: StoryTitle\n\(name)\n\n:: Start\n[chat Alice]\nAlice: \(words)\n[[Good|End]]\n\n:: End\nAlice: See you there.\n[ending You found the gate.]\n".write(to: url, atomically: true, encoding: .utf8)
            return url
        }
        app.open(try file("The gate.twee", "The gate is open."))
        let allow = home.buttons["Allow"]
        see("The gate is open", 180)
        see("sounds ambient") // (sounds.js says so at the top)
        text("The gate is open").tap()
        if allow.waitForExistence(timeout: 12) { allow.tap() }
        app.open(try file("The lamp.twee", "Who lit the lamp?"))
        see("Who lit the lamp", 60)
    }

    func testNotifications() {
        continueAfterFailure = false
        app.launch()
        see("Are you on the train", 180) // (the first page of a simulator just started has taken over a minute)
        let allow = home.buttons["Allow"]
        tap("Are you on the train", until: allow) // (from the list of chats into the chat; the first tap of all brings the question)
        picture("question")
        allow.tap()
        see("Yes, just now")
        tap("Yes, just now", until: text("look for a seat"))
        see("look for a seat")
        leave("Found two by the window")
        open("Found two by the window")
        see("Found two by the window")

        tap("Coming", until: text("Bring Bob along"))
        see("Bring Bob along")
        leave("The doors are closing")
        Thread.sleep(forTimeInterval: 3) // (for the player to hand the list over)
        app.terminate()
        open("The doors are closing")
        see("The doors are closing")
        see("Are you on the train") // the story so far is kept
    }
}
