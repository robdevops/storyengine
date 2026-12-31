import XCTest

/// Plays test/story in the simulator as a person would: allows notifications, leaves the app, waits for the next
/// message's notification and opens it, once with the app still open behind the others and once with it closed.
final class AppTests: XCTestCase {
    let app = XCUIApplication(), home = XCUIApplication(bundleIdentifier: "com.apple.springboard")

    func picture(_ name: String) {
        let shot = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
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

    // Taps the notification where it stays, in the Notification Centre: a search of the Home Screen takes longer than a
    // banner is there.
    func open(_ words: String) {
        Thread.sleep(forTimeInterval: 47) // (the story's waits are of 40 seconds)
        picture("home " + words)
        Thread.sleep(forTimeInterval: 10) // (a swipe that starts on the banner moves the banner)
        let note = home.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
        var came = false
        for (n, (x, y)) in [(0.2, 0.0), (0.5, 0.0), (0.2, 0.01), (0.5, 0.01)].enumerated() where !came {
            let top = home.coordinate(withNormalizedOffset: CGVector(dx: x, dy: y)), low = home.coordinate(withNormalizedOffset: CGVector(dx: x, dy: 0.85))
            top.press(forDuration: 0.05, thenDragTo: low, withVelocity: n % 2 == 0 ? .slow : .fast, thenHoldForDuration: 0.1)
            came = note.waitForExistence(timeout: 8)
            picture("swipe \(n) " + words)
        }
        XCTAssertTrue(came, "no notification: \(words)\n\(home.debugDescription)")
        // what is found first can be a frame around the notification: each that has the words is tapped at its own place
        var opened = false
        for n in 0..<4 where !opened {
            let all = home.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", words)).allElementsBoundByIndex
            guard !all.isEmpty else { break }
            let one = all[n % all.count]
            print("TAP \(n) of \(all.count): type \(one.elementType.rawValue), \(one.frame), hittable \(one.isHittable)")
            one.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.5)).tap()
            opened = app.wait(for: .runningForeground, timeout: 12)
            picture("tap \(n) " + words)
        }
        XCTAssertTrue(opened, "the tap didn't open the app")
    }

    func testNotifications() {
        continueAfterFailure = false
        app.launch()
        see("Are you on the train", 180) // (the first page of a simulator just started has taken over a minute)
        text("Are you on the train").tap() // (from the list of chats into the chat; the first tap of all brings the question)
        let allow = home.buttons["Allow"]
        XCTAssertTrue(allow.waitForExistence(timeout: 20), "the app didn't ask to send notifications")
        picture("question")
        allow.tap()
        see("Yes, just now")
        text("Yes, just now").tap()
        see("look for a seat")
        XCUIDevice.shared.press(.home)
        open("Found two by the window")
        see("Found two by the window")

        text("Coming").tap()
        see("Bring Bob along")
        XCUIDevice.shared.press(.home)
        _ = home.wait(for: .runningForeground, timeout: 5)
        Thread.sleep(forTimeInterval: 3) // (for the player to hand the list over)
        app.terminate()
        open("The doors are closing")
        see("The doors are closing")
        see("Are you on the train") // the story so far is kept
    }
}
