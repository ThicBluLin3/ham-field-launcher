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
        let races = ["Activation confirmed by the served agency or EC", "ID badge and vest", "Radio, mic, spare handheld", "Antennas, coax, adapters", "Batteries charged, power supply, fuses", "Laptop charged, USB cables, sound interface",
                     "PC clock checked", "ICS-213, ICS-214 and ICS-309 forms, pens", "Local frequency list loaded", "Winlink and flmsg message tested before leaving", "Water, food, medication, weather gear", "Check in with net control"] // as in radio.js
        return ["ics.details": json(["name": "Sam Rivers", "call": "W4XLP", "inc": "Spring Flood Exercise"]),
                "ics.log": json(["park": "US-2962", "parkName": "", "entries": entries, "draft": ["freq": "14.285", "mode": "SSB"], "saved": [String: Any]()] as [String: Any]),
                "ics.radio": json(["channels": [Any](), "lists": [["id": "r", "name": "RACES", "items": races, "done": races.indices.map { $0 < 6 }] as [String: Any]]]),
                "ics.form.s": json(form)]
    }
    func testPictures() {
        continueAfterFailure = false
        app.launchArguments = ["-fresh"]
        app.launchEnvironment = ["LPR_SAMPLE": json(sample())]
        app.launch()
        XCTAssert(web.staticTexts["Start a form"].waitForExistence(timeout: 90))
        picture("6 home")
        words(web.buttons, "ICS-214 activity log").tap() // the saved one is first
        XCTAssert(words(web.buttons, "Net opened").waitForExistence(timeout: 20))
        picture("1 form")
        words(web.buttons, "See PDF").tap()
        XCTAssert(app.navigationBars.buttons["Share"].waitForExistence(timeout: 20))
        sleep(2)
        picture("2 pdf")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssert(app.navigationBars.buttons["Share"].waitForNonExistence(timeout: 10))
        tab("Contacts")
        XCTAssert(words(web.staticTexts, "enough for POTA").waitForExistence(timeout: 20))
        picture("3 contacts")
        tab("Checklists")
        words(web.buttons, "RACES").tap()
        XCTAssert(words(web.staticTexts, "done").waitForExistence(timeout: 20))
        picture("4 checklist")
        tab("Calculators")
        words(web.buttons, "Battery life").tap()
        XCTAssert(words(web.staticTexts, "The average draw").waitForExistence(timeout: 20))
        picture("5 battery")
    }
}
