import CoreLocation
import XCTest

/// Takes the pictures for the store page. What they show is made up: no one can
/// have these callsigns, because the FCC keeps an X after the number for experiments.
final class StorePictures: XCTestCase {
    private let app = XCUIApplication()
    private var web: XCUIElement { app.webViews.firstMatch }

    private func words(_ type: XCUIElementQuery, _ words: String) -> XCUIElement { type.matching(NSPredicate(format: "label CONTAINS %@", words)).firstMatch }
    private func tab(_ name: String) { app.tabBars.buttons[name].firstMatch.tap() }
    private func picture(_ name: String) {
        sleep(1)
        let a = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        a.name = name
        a.lifetime = .keepAlways
        add(a)
    }
    private func json(_ x: Any) -> String { String(decoding: try! JSONSerialization.data(withJSONObject: x), as: UTF8.self) }

    private func sample() -> [String: String] {
        let now = Date(), iso = ISO8601DateFormatter(), local = DateFormatter()
        local.locale = Locale(identifier: "en_US_POSIX")
        local.dateFormat = "yyyy-MM-dd'T'HH:mm"
        func at(_ minutes: Double) -> String { local.string(from: now.addingTimeInterval(-minutes * 60)) }
        let calls = [("N5XBB", "59", "57"), ("K8XGS", "59", "59"), ("W7XYS", "55", "53"), ("KJ4XRA", "59", "59"), ("W4XTN", "59", "58"), ("N4XPK", "57", "55"),
                     ("K2XCV", "59", "59"), ("W9XLM", "59", "57"), ("N1XDW", "55", "55"), ("K5XRT", "59", "59"), ("W3XHB", "59", "59")]
        let entries: [[String: Any]] = calls.enumerated().map { i, c in
            ["id": "s\(i)", "time": iso.string(from: now.addingTimeInterval(Double(i - calls.count) * 20)), "call": c.0, "freq": "14.285", "band": "20m", "mode": "SSB", "sent": c.1, "rcvd": c.2,
             "theirRef": "", "notes": "", "myRef": "US-2962", "myCall": "W4XLP", "myGrid": "EM86", "changed": 1]
        }
        let notes = [(95.0, "Net opened. Six stations checked in"), (70, "Shelter at the high school is open"), (48, "Relayed a supply request to the EOC"), (21, "Repeater moved to backup power")]
        let form: [String: Any] = ["id": "s", "kind": "214", "state": "draft", "made": iso.string(from: now), "changed": iso.string(from: now), "sent": "", "to": "",
            "data": ["utc": false, "inc": "Spring Flood Exercise", "from": at(120), "to": at(-360), "name": "Sam Rivers, W4XLP", "pos": "Radio operator", "agency": "County RACES",
                     "log": notes.map { ["when": at($0.0), "what": $0.1] }, "people": [], "byName": "Sam Rivers, W4XLP", "byPos": "Radio operator", "bySig": "", "byWhen": at(0)] as [String: Any]]
        return ["ics.details": json(["name": "Sam Rivers", "call": "W4XLP", "inc": "Spring Flood Exercise"]),
                "ics.log": json(["park": "US-2962", "parkName": "Norris Dam State Park", "entries": entries, "draft": ["freq": "14.285", "mode": "SSB"], "saved": [String: Any]()] as [String: Any]),
                "ics.form.s": json(form)]
    }
    private func spots() -> String {
        let time = DateFormatter()
        time.locale = Locale(identifier: "en_US_POSIX")
        time.timeZone = TimeZone(identifier: "UTC")
        time.dateFormat = "yyyy-MM-dd'T'HH:mm:ss"
        let list = [("N4XPK", "14285", "SSB", "US-2931", "Big Ridge State Park"), ("KJ4XRA", "7074", "FT8", "US-2975", "Seven Islands Birding State Park"),
                    ("W4XTN", "14062", "CW", "US-2962", "Norris Dam State Park"), ("K8XGS", "7235", "SSB", "US-6249", "House Mountain State Natural Area"),
                    ("W7XYS", "21320", "SSB", "US-3967", "Whites Mill Wildlife Refuge"), ("N5XBB", "10118", "CW", "US-6264", "Roundtop Mountain State Natural Area"),
                    ("K2XCV", "18140", "SSB", "US-3939", "Forks Of The River Wildlife Management Area"), ("W9XLM", "14074", "FT8", "US-2931", "Big Ridge State Park")]
        return json(list.enumerated().map { i, s in
            ["activator": s.0, "frequency": s.1, "mode": s.2, "reference": s.3, "name": s.4, "locationDesc": "US-TN", "comments": "", "spotter": s.0, "spotTime": time.string(from: Date().addingTimeInterval(Double(-i) * 90))]
        })
    }

    func testPictures() {
        continueAfterFailure = false
        XCUIDevice.shared.location = XCUILocation(location: CLLocation(latitude: 35.9606, longitude: -83.9207))
        app.launchArguments = ["-fresh"]
        app.launchEnvironment = ["LPR_SAMPLE": json(sample()), "LPR_SPOTS": spots()]
        app.launch()
        XCTAssert(web.staticTexts["Start a form"].waitForExistence(timeout: 90))
        picture("6 home")
        tab("Spots")
        XCTAssert(words(web.staticTexts, ", updated").waitForExistence(timeout: 20))
        picture("1 spots")
        tab("Contacts")
        XCTAssert(words(web.staticTexts, "enough for POTA").waitForExistence(timeout: 20))
        picture("2 contacts")
        tab("Parks")
        words(web.buttons, "Download the list").tap()
        XCTAssert(words(web.staticTexts, ", saved").waitForExistence(timeout: 120))
        words(web.buttons, "Parks near me").tap()
        let ok = XCUIApplication(bundleIdentifier: "com.apple.springboard").buttons["Allow While Using App"]
        if ok.waitForExistence(timeout: 10) { ok.tap() }
        XCTAssert(words(web.buttons, "US-TN").waitForExistence(timeout: 40))
        sleep(6) // the message at the bottom goes away
        picture("3 parks")
        tab("Home")
        words(web.buttons, "ICS-214 activity log").tap() // the saved one is first
        XCTAssert(words(web.buttons, "Net opened").waitForExistence(timeout: 20))
        picture("4 form")
        words(web.buttons, "See PDF").tap()
        XCTAssert(app.navigationBars.buttons["Share"].waitForExistence(timeout: 20))
        sleep(2)
        picture("5 pdf")
    }
}
