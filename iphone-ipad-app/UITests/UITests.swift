import CoreLocation
import XCTest

/// Uses the app the way a person does. Pictures of each step are kept with the run.
final class UITests: XCTestCase {
    private var app: XCUIApplication!
    private var web: XCUIElement { app.webViews.firstMatch }

    override func setUp() { continueAfterFailure = false; app = XCUIApplication() }

    private func start(fresh: Bool = true) {
        app.launchArguments = fresh ? ["-fresh"] : []
        app.launch()
        XCTAssert(web.staticTexts["Start a form"].waitForExistence(timeout: 60), "the first screen did not open")
    }
    private func picture(_ name: String) {
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }
    private func button(_ words: String) -> XCUIElement { web.buttons.matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch }
    private func text(_ words: String) -> XCUIElement { web.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch }
    private func tab(_ name: String) { app.tabBars.buttons[name].firstMatch.tap() }
    private func type(_ s: String, in field: XCUIElement) {
        XCTAssert(field.waitForExistence(timeout: 20))
        // A box low on the page can sit under the Send bar, which then takes the tap.
        for _ in 0..<6 where field.frame.maxY > app.frame.height * 0.7 {
            let from = app.coordinate(withNormalizedOffset: CGVector(dx: 0.97, dy: 0.6))
            from.press(forDuration: 0.05, thenDragTo: app.coordinate(withNormalizedOffset: CGVector(dx: 0.97, dy: 0.35)), withVelocity: .slow, thenHoldForDuration: 0.2)
        }
        field.tap()
        field.typeText(s)
    }
    private func allowLocation() {
        let ok = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow While Using App"]
        if ok.waitForExistence(timeout: 10) { ok.tap() }
    }

    func testFormIsKept() {
        start()
        picture("1 home")
        button("ICS-214").tap()
        type("Net opened", in: web.textFields["What just happened?"])
        web.buttons["Add"].firstMatch.tap()
        XCTAssert(button("Net opened").waitForExistence(timeout: 10))
        picture("2 form")
        app.terminate()
        start(fresh: false)
        XCTAssert(text("Your forms").waitForExistence(timeout: 10), "the form was not kept")
        picture("3 kept")
        button("ICS-214").tap()
        XCTAssert(button("Net opened").waitForExistence(timeout: 10), "what was typed was not kept")
        button("See PDF").tap()
        let share = app.navigationBars.buttons["Share"]
        let opened = share.waitForExistence(timeout: 15)
        picture("4 pdf")
        XCTAssert(opened, "the PDF did not open")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssert(share.waitForNonExistence(timeout: 10), "the PDF did not close")
    }

    func testSend() {
        start()
        button("ICS-213").tap()
        button("Send").tap()
        XCTAssert(text("Ordinary email is not private").waitForExistence(timeout: 10))
        picture("5 send")
        button("Send the PDF").tap()
        sleep(5)
        picture("6 mail or share")
    }

    func testSpots() {
        start()
        tab("Spots")
        XCTAssert(text(", updated").waitForExistence(timeout: 40), "no spots came")
        picture("7 spots")
    }

    func testParks() {
        XCUIDevice.shared.location = XCUILocation(location: CLLocation(latitude: 35.9606, longitude: -83.9207))
        start()
        tab("Parks")
        button("Download the list").tap()
        XCTAssert(text(", saved").waitForExistence(timeout: 90), "the list did not come")
        button("Parks near me").tap()
        allowLocation()
        XCTAssert(button("US-TN").waitForExistence(timeout: 40), "no parks near Knoxville")
        picture("8 parks")
        button("US-TN").tap()
        XCTAssert(button("Log from this park").waitForExistence(timeout: 10))
        picture("9 park")
        button("Log from this park").tap()
        XCTAssert(text("more for a POTA activation").waitForExistence(timeout: 10))
        picture("10 contacts")
    }

    func testCallsignsAreKept() {
        start()
        tab("Callsigns")
        XCTAssert(text("The download is").waitForExistence(timeout: 40), "the lists were not found")
        web.buttons.matching(NSPredicate(format: "label == 'Download'")).firstMatch.tap()
        XCTAssert(text("Saved:").waitForExistence(timeout: 120), "the list was not saved")
        app.terminate()
        start(fresh: false)
        tab("Callsigns")
        XCTAssert(text("Saved:").waitForExistence(timeout: 10), "the list was not kept")
        type("W1AW\n", in: web.textFields.firstMatch)
        XCTAssert(text("ARRL").waitForExistence(timeout: 30), "W1AW was not found")
        XCTAssert(text("saved on this").exists, "the answer did not come from the saved list")
        picture("11 callsign")
    }
}
