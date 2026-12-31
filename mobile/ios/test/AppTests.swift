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
        Thread.sleep(forTimeInterval: 50) // (the story's waits are of 40 seconds)
        picture("home " + words)
        let top = home.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.002))
        top.press(forDuration: 0.1, thenDragTo: home.coordinate(withNormalizedOffset: CGVector(dx: 0.3, dy: 0.8)))
        let note = home.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
        let came = note.waitForExistence(timeout: 60)
        picture("notification " + words)
        XCTAssertTrue(came, "no notification: \(words)\n\(home.debugDescription)")
        note.tap()
        XCTAssertTrue(app.wait(for: .runningForeground, timeout: 20), "the tap didn't open the app")
    }

    func testNotifications() {
        continueAfterFailure = false
        app.launch()
        see("Are you on the train", 60)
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
