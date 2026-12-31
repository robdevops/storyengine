import XCTest

/// Plays test/story in the simulator as a person would: allows notifications, leaves the app, waits for the next
/// message's notification and opens it, once with the app still open behind the others and once with it closed.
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

    // Whether the story's picture, the orange square of picture.js, is on a banner: the top of the screen, a pixel a point;
    // or, with a height, on as much of the screen.
    // The flame of the app's own icon has far less blue in its orange.
    func pictured(_ screen: XCUIScreenshot, _ h: Int = 130) -> Bool {
        let w = 400, full = screen.image
        let p = UnsafeMutablePointer<UInt8>.allocate(capacity: w * h * 4)
        defer { p.deallocate() }
        p.initialize(repeating: 0, count: w * h * 4)
        guard let whole = full.cgImage, let space = CGColorSpace(name: CGColorSpace.sRGB),
              let c = CGContext(data: p, width: w, height: h, bitsPerComponent: 8, bytesPerRow: w * 4, space: space, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue) else { return false }
        let tall = CGFloat(w) * full.size.height / full.size.width
        c.draw(whole, in: CGRect(x: 0, y: CGFloat(h) - tall, width: CGFloat(w), height: tall))
        return stride(from: 0, to: w * h * 4, by: 4).filter { p[$0] > 235 && (140...175).contains(p[$0 + 1]) && (60...100).contains(p[$0 + 2]) }.count > 300
    }

    // Waits for a banner with the story's picture and keeps a screenshot of it, before anything is tapped. A slow simulator
    // can miss the banner: then the picture has to be on the notification in the Notification Centre, where it stays.
    func lookFor(_ words: String) {
        let begun = Date()
        while Date().timeIntervalSince(begun) < 60 { // (the story's waits are of 40 seconds)
            if pictured(XCUIScreen.main.screenshot()) {
                Thread.sleep(forTimeInterval: 0.5) // (it slides in)
                picture("pictured " + words)
                return
            }
            Thread.sleep(forTimeInterval: 0.3)
        }
        let found = centre(words)
        let until = Date().addingTimeInterval(20)
        var there = false
        while !there && Date() < until {
            Thread.sleep(forTimeInterval: 1)
            there = pictured(XCUIScreen.main.screenshot(), 860)
        }
        picture((there ? "pictured " : "no picture ") + words)
        XCTAssertTrue(there, "no story picture on the notification (its words found: \(found))\n\(home.debugDescription)")
        XCUIDevice.shared.press(.home)
    }

    func noted(_ words: String) -> XCUIElement {
        home.descendants(matching: .any).matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch
    }

    // Opens the Notification Centre, and is whether the notification is there: below the clock, where no banner comes.
    // Another app's notification can lie over it: the list is moved up, which spreads it out.
    func centre(_ words: String) -> Bool {
        let note = noted(words)
        var came = false
        for (n, x) in [0.2, 0.5, 0.2, 0.35].enumerated() where !came {
            let top = home.coordinate(withNormalizedOffset: CGVector(dx: x, dy: 0)), low = home.coordinate(withNormalizedOffset: CGVector(dx: x, dy: 0.85))
            top.press(forDuration: 0.05, thenDragTo: low, withVelocity: n % 2 == 0 ? .slow : .default, thenHoldForDuration: 0.1)
            picture("swipe \(n) " + words)
            for k in 0..<3 where !came {
                came = note.waitForExistence(timeout: 4) && note.frame.midY > 200
                if came { break }
                let from = home.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.78)), to = home.coordinate(withNormalizedOffset: CGVector(dx: 0.5, dy: 0.45))
                from.press(forDuration: 0.05, thenDragTo: to, withVelocity: .default, thenHoldForDuration: 0.1)
                picture("spread \(n) \(k) " + words)
            }
        }
        return came
    }

    // Whether the app is known to be behind the others: on a slow simulator its state can be unknown while it is still in front.
    var behind: Bool { app.state == .runningBackground || app.state == .runningBackgroundSuspended }

    // Presses Home until the app has left the screen: it goes with an animation, and a slow simulator can miss the press.
    func leave(_ words: String) {
        XCUIDevice.shared.press(.home)
        let left = Date().addingTimeInterval(60)
        var again = Date().addingTimeInterval(5)
        while !behind && Date() < left {
            Thread.sleep(forTimeInterval: 0.2)
            if Date() > again {
                XCUIDevice.shared.press(.home)
                again = Date().addingTimeInterval(5)
            }
        }
        picture("left " + words)
        XCTAssertTrue(behind, "the app is still in front: \(app.state.rawValue)")
    }

    // Taps the banner as it comes. A search of the Home Screen takes longer than a banner is there, so its place is tapped
    // again and again: under the clock and above the first row of icons. If none is caught, the notification is opened from the
    // Notification Centre, in each of the ways that has.
    func open(_ words: String) {
        let banner = home.coordinate(withNormalizedOffset: CGVector(dx: 0, dy: 0)).withOffset(CGVector(dx: 200, dy: 74))
        let begun = Date()
        var said = "banner:"
        while Date().timeIntervalSince(begun) < 60 { // (the story's waits are of 40 seconds)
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
        let note = noted(words)
        XCTAssertTrue(centre(words), "no notification: \(words)\n\(said)\n\(home.debugDescription)")
        let ways: [(String, () -> Void)] = [
            ("touch", { note.press(forDuration: 0.15) }),
            ("twice", { note.doubleTap() }),
            ("aside", { note.swipeRight() }),
            ("held", { note.press(forDuration: 1.2) })
        ]
        for (name, way) in ways where note.exists {
            said += "\n\(name): type \(note.elementType.rawValue), \(note.frame), hittable \(note.isHittable)"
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
        lookFor("The doors are closing")
        open("The doors are closing")
        see("The doors are closing")
        see("Are you on the train") // the story so far is kept
    }
}
