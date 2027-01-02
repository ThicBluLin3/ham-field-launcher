package main

import (
	"regexp"
	"strings"
)

// The pages are written for Windows. The Mac version changes the wording as it
// serves them, so both versions share one set of pages. A test checks that
// every text below is still in its page, and that no Windows advice is left.

// macSay changes messages that come from the program itself.
func macSay(s string) string {
	s = strings.NewReplacer(
		"Choose one in Windows Settings, Default apps, or use", "Choose one in the Mail app's settings, or use",
		"no Windows installer was listed", "no Mac download was listed",
	).Replace(s)
	return pcWord.ReplaceAllString(s, "Mac")
}

var pcWord = regexp.MustCompile(`\bPC\b`)

const noKeying = "\x00KEYING" // a radio's own menu item, "PC KEYING", stays

func macPage(name, s string) string {
	for _, x := range macPages[name] {
		s = strings.ReplaceAll(s, x[0], x[1])
	}
	s = strings.ReplaceAll(s, "PC KEYING", noKeying)
	s = pcWord.ReplaceAllString(s, "Mac")
	return strings.ReplaceAll(s, noKeying, "PC KEYING")
}

const macSound = "In System Settings, open Sound, and set output and input back to your normal speakers and microphone."

var macPages = map[string][][2]string{
	"index.html": {},
	"app.js": {
		// macOS slows the timers of a hidden page down, which would make the ID
		// reminder late. The window (mac/window.m) then calls this every second.
		{`setTimeout(tick, 1000 - Date.now() % 1000 + 5);`, `clearTimeout(window.nextTick); window.nextTick = setTimeout(tick, 1000 - Date.now() % 1000 + 5); window.tick = tick;`},
		{`toast("Saved in your Downloads folder.");`, `toast("Choose where to keep the report.");`},
		{`setInterval(() => api("ping", {}).catch(() => { }), 20000);`, `setInterval(() => api("ping", {}).catch(() => { }), 20000);
  addEventListener("pagehide", () => { fetch("/api/bye", { method: "POST", headers: { "X-HFL": "1" }, body: "{}", keepalive: true }).catch(() => { }); });`},
		{"In Windows: Settings > Time & language > Date & time > Sync now.", "On the Mac: System Settings > General > Date & Time > Set time and date automatically."},
		{`<p>Install one from the list below, or point the launcher at a program you already have.</p>`, `<p>Get one from the list below, drag it into your Applications folder, then search again.</p>`},
		{`<summary>Not found on this PC (${miss.length})</summary>`, `<summary>Not found on this PC (${miss.length})</summary><p>Most downloads open as a disk with the program in it. Drag the program from there into your Applications folder, eject the disk, then press Search this PC again.</p>`},
		// Updates: the launcher finds them, and the user installs them.
		{`<label class="check" style="padding:4px 0"><input type="radio" name="mode" value="manual" ${auto ? "" : "checked"}><span><b>Manual.</b> Show it here, and wait for me to press Update.</span></label>`, `<p>It is shown here. Open the program's page, download the new version for Mac, and drag it into your Applications folder.</p>`},
		{`<label class="check" style="padding:4px 0"><input type="radio" name="mode" value="auto" ${auto ? "checked" : ""}><span><b>Automatic.</b> Install it for my ham radio programs, when the PC is plugged in and those programs are closed.</span></label>`, ``},
		{`<p class="small dim" style="margin-top:6px">Either way, installing accepts the publisher's license terms, and Windows may ask for permission.</p>`, ``},
		{`<label class="check"><input type="checkbox" id="keepnew" ${S.settings.keepOld ? "" : "checked"}>Download new versions of the launcher by itself</label><div class="row" style="margin-top:10px">${self?.ready ? ` + "`" + `<button class="btn main" id="selfgo">Restart now</button>` + "`" + ` : ` + "`" + `<button class="btn" id="selfcheck">Check for a new launcher</button>` + "`" + `}</div>`,
			`<p>The Mac version does not update itself yet. New versions are on the website.</p><button class="link" data-url="https://letsplayradio.com">Open letsplayradio.com</button>`},
		{"Set it in Windows before you go", "Set it in System Settings before you go"},
		{"Windows says this connection is metered, such as a phone hotspot.", "This connection is metered, such as a phone hotspot."},
		{"and the PC is plugged in, and skips metered connections such as phone hotspots.", "and the Mac is plugged in. It cannot tell when you are on a phone hotspot, so turn the weekly update off if your data is limited."},
		{"Needs Windows location turned on, and usually internet.", "The Mac asks for permission. It needs Location Services in System Settings, and usually internet."},
		{"Leave this off if Windows plays sound", "Leave this off if the Mac plays sound"},
		{`<p style="margin-top:14px">To run from a USB stick, make a folder named HamFieldData beside the launcher and start it again. Everything is then kept there.</p>`, ``},
		{"asks SourceForge, GitLab, GitHub and Windows' own package service for version numbers.", "asks SourceForge and GitLab for version numbers."},
		{" New launcher versions come from GitHub.", ""},
		{"Windows did not give a location.", "The Mac did not give a location."},
		{`If Windows already uses it as a location sensor, press "Use this PC's location" instead.`, `Some need a driver from their maker first.`},
		{"const radioPort = /CP210|", "const radioPort = /usbserial|SLAB|wch|CP210|"},
		{"<dt>A program does not install</dt><dd>Check the internet connection, close the program if it is open, and try again. If Windows asks for permission, press Yes. You can also use the program's own download page.</dd>",
			"<dt>macOS will not open a program you downloaded</dt><dd>Drag it into your Applications folder first. If macOS still blocks it, and you got it from its maker's own page, hold Control, click it and choose Open. On macOS 15 or newer, open System Settings, Privacy &amp; Security, and press Open Anyway instead. Never do that if macOS says the program contains malware.</dd>"},
		{"On the Launch page, press Search this PC again.</dd>", "Check that it is in your Applications folder. Then, on the Launch page, press Search this PC again.</dd>"},
	},
	"formspage.js": {
		{"A folder opens with the PDF", "Finder opens with the PDF"},
		{"Windows asks which app to use. Not every mail app is on its list.", "The Mac asks which app to use. Not every mail app is on its list."},
		{"Windows could not share the PDF.", "The Mac could not share the PDF."},
	},
	"guide.js": {
		{"Look on the radio maker's website for a USB driver, and install it before you plug in the cable. Then one", "Most of these radios work without a driver on a Mac. If yours does not show up, look on the radio maker's website for a Mac driver. One"},
		{"Keep Windows sounds off the air", "Keep the Mac's sounds off the air"},
		{"When the radio is connected, Windows may start using it as the speaker. In Windows, open Settings, System, Sound, and set output and input back to your normal speakers and microphone.", "When the radio is connected, the Mac may start using it as the speaker. " + macSound},
		{"its COM port and the baud rate", "its serial port and the baud rate"},
		{"To correct it, open Windows Settings, Time & language, Date & time, and press Sync now.", "To correct it, open System Settings, General, Date & Time, and turn on Set time and date automatically."},
		// Winlink Express and VARA are made for Windows only.
		{`"Install Winlink Express", ["Winlink sends email over the radio. On first start, add your callsign, choose a password, and enter a normal email address for password recovery. It is free. You can close the reminder to register."], { program: "winlink" }`,
			`"Set up Winlink", ["Winlink sends email over the radio. Its usual program, Winlink Express, is made for Windows only. On a Mac, hams use Pat, which is free. Pat is started from Terminal and shows its pages in your browser, so ask someone in your group to help with the first setup."], { links: [link("Pat, a Winlink program for Mac", "https://getpat.io/"), link("What Winlink says about Macs", "https://winlink.org/node/1610")] }`},
		{`["In Winlink Express, choose Telnet Winlink beside Open Session. Write a message to your own email and post it to the outbox. Then open the session and press Start. This checks your account before you add the radio."]`,
			`["In Pat, write a message to your own email and post it to the outbox. Then press Connect and choose telnet. This checks your account before you add the radio."]`},
		{`if (any) step("vara", vhf ? "Add VARA FM for sending by radio" : "Add VARA HF for sending by radio", ["VARA is the modem most Winlink stations use. It is free at a lower speed, and a paid key makes it faster."], { program: vhf ? "varafm" : "varahf" });`,
			`if (any) step("vara", "Ask your group how they send by radio", ["Most Winlink stations use the VARA modem, which is made for Windows only. Ask which other ways your group's stations accept, such as packet or ARDOP, before you count on a Mac for this."]);`},
	},
	"rigs.js": {
		{"The IC-705 makes two COM ports", "The IC-705 makes two serial ports"},
		{"Has a COM port as well as sound", "Has a serial port as well as sound"},
		{"no COM port", "no serial port"},
		{"If no COM port shows, install the CP210x driver from Silicon Labs.", "If no serial port shows, install the CP210x driver for Mac from Silicon Labs."},
		{"Start with both Windows levels between 20 and 50%, and turn off AGC for the interface's microphone.", "Start with the Mac's input and output levels for it between 20 and 50%."},
		{"Start with both Windows levels at 50%, and turn off AGC for the interface's microphone.", "Start with the Mac's input and output levels for it at 50%."},
		{"Set the SignaLink's playback volume in Windows to 100%", "Set the SignaLink's output volume in System Settings, Sound to 100%"},
		{"Silicon Labs Standard COM Port", "the SCU-17's second serial port"},
		{"It makes two COM ports. The Enhanced one is for control, and the Standard one is for push-to-talk.", "It makes two serial ports, one for control and one for push-to-talk. If the first one you try does not work, use the other."},
		{"Install Yaesu's virtual COM port driver before you plug it in.", "If no serial port shows, look on Yaesu's website or at Silicon Labs for a CP210x driver for Mac."},
		{"the RIGblaster's COM port", "the RIGblaster's serial port"},
		{"the COM port that appears when you plug it in", "the serial port that appears when you plug it in"},
		{"website for a USB driver for this radio. Install it before you plug the radio in.", "website for a Mac driver if the radio does not show up by itself. Many need none."},
		{"Check that Windows sees the radio", "Check that the Mac sees the radio"},
		{`Right-click the Start button and open Device Manager. Under "Sound, video and game controllers" you should see ${dev}.`, `Open System Settings, Sound. Under Output and under Input you should see ${dev}.`},
		{` Under "Ports (COM & LPT)", note the radio's COM number, such as COM5.`, ` For the serial port, look in the port list of the radio program. Its name starts with /dev/cu. and is the one that appears when the radio is plugged in.`},
		{` Under "Ports (COM & LPT)", find ${b.port} and note its COM number, such as COM5.`, ` The interface also makes a serial port. In the port lists of the radio programs, its name starts with /dev/cu. and is the one that appears when you plug it in.`},
		{"Windows may start using the radio as its speaker, and that would put PC sounds on the air. Open Settings, System, Sound, and set output and input back to your normal speakers and microphone.", "The Mac may start using the radio as its speaker, and that would put its sounds on the air. " + macSound},
		{"Choose your radio's model and its COM port", "Choose your radio's model and its serial port"},
		{"Tick PortAudio. For both Capture and Playback, choose ${dev}. Then press Save.", "Tick PortAudio. For both Capture and Playback, choose ${dev}. Then press Save. If macOS asks whether fldigi may use the microphone, press Allow, or it hears nothing."},
		{"choose the COM port you noted", "choose the interface's serial port"},
		{"If a COM port appeared", "If a serial port appeared"},
		{"WSJT-X and Winlink's VARA ask for the same two things.", "WSJT-X asks for the same two things."},
		{"COM port and baud rate. Only one program can use the COM port at a time", "serial port and baud rate. Only one program can use the serial port at a time"},
		{"choose RTS and the COM port you noted", "choose RTS and the interface's serial port"},
		{"choose DTR and the COM port you noted", "choose DTR and the interface's serial port"},
		{"check the COM port and the baud rate", "check the serial port and the baud rate"},
		{"its Windows volume", "its volume on the Mac"},
	},
}
