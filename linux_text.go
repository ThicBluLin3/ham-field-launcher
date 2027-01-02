package main

import "strings"

// The pages are written for Windows, and the Linux version changes the wording
// as it serves them, the way mac_text.go does for the Mac. A test checks that
// every text below is still in its page, and that no Windows advice is left.

func linuxSay(s string) string {
	return strings.NewReplacer(
		"Choose one in Windows Settings, Default apps, or use", "Choose one in your system settings, under default or preferred applications, or use",
		"no Windows installer was listed", "no Linux download was listed",
		"Windows' package list", "The system's package list",
	).Replace(s)
}

func linuxPage(name, s string) string {
	for _, x := range linuxPages[name] {
		s = strings.ReplaceAll(s, x[0], x[1])
	}
	return s
}

const linuxSound = "In your system settings, open Sound, and set output and input back to your normal speakers and microphone."

const linuxPort = `its name starts with /dev/ttyUSB or /dev/ttyACM, and it is the one that appears when you plug it in.`

var linuxPages = map[string][][2]string{
	"index.html": {},
	"app.js": {
		// A minimized window slows the page's timers down, which would make the
		// ID reminder late. The window (linux/window.py) then calls this.
		{`setTimeout(tick, 1000 - Date.now() % 1000 + 5);`, `clearTimeout(window.nextTick); window.nextTick = setTimeout(tick, 1000 - Date.now() % 1000 + 5); window.tick = tick;`},
		{`toast("Saved in your Downloads folder.");`, `toast("Choose where to keep the report.");`},
		{"In Windows: Settings > Time & language > Date & time > Sync now.", "In your system settings, open Date & Time and turn on the network or automatic time."},
		{`<p>Install one from the list below, or point the launcher at a program you already have.</p>`, `<p>Install one from the list below. Your system asks for your password first. You can also point the launcher at a program you already have.</p>`},
		// Updates: the system brings them, and the launcher shows them too.
		{`<label class="check" style="padding:4px 0"><input type="radio" name="mode" value="manual" ${auto ? "" : "checked"}><span><b>Manual.</b> Show it here, and wait for me to press Update.</span></label>`, `<p>It is shown here, and waits for you to press Update. Your system's own updater brings most of the same updates.</p>`},
		{`<label class="check" style="padding:4px 0"><input type="radio" name="mode" value="auto" ${auto ? "checked" : ""}><span><b>Automatic.</b> Install it for my ham radio programs, when the PC is plugged in and those programs are closed.</span></label>`, ``},
		{`<p class="small dim" style="margin-top:6px">Either way, installing accepts the publisher's license terms, and Windows may ask for permission.</p>`, `<p class="small dim" style="margin-top:6px">Your system asks for your password before it installs anything.</p>`},
		{`<label class="check"><input type="checkbox" id="keepnew" ${S.settings.keepOld ? "" : "checked"}>Download new versions of the launcher by itself</label><div class="row" style="margin-top:10px">${self?.ready ? ` + "`" + `<button class="btn main" id="selfgo">Restart now</button>` + "`" + ` : ` + "`" + `<button class="btn" id="selfcheck">Check for a new launcher</button>` + "`" + `}</div>`,
			`<p>${self?.out ? ` + "`" + `<b>Version ${esc(self.out)} is out.</b> Download it from the website and open it. Your system replaces the version you have and keeps your settings.` + "`" + ` : "The launcher tells you when a new version is out, and you download it from the website."}</p><div class="row" style="margin-top:10px"><button class="btn" id="selfcheck">Check for a new launcher</button><button class="link" data-url="https://letsplayradio.com/#download">Open letsplayradio.com</button></div>`},
		{`b.hidden = !self?.ready; if (self?.ready) b.textContent = ` + "`" + `Version ${self.ready} is ready. Restart now` + "`" + `;`, `b.hidden = !self?.out; if (self?.out) b.textContent = ` + "`" + `Version ${self.out} is out. Get it` + "`" + `;`},
		{`$("#newver").onclick = run(async () => {`, `$("#newver").onclick = run(async () => { if (self?.out) return api("open", { url: "https://letsplayradio.com/#download" });`},
		{`: self && new Date(self.checked).getFullYear() > 2000 ? `, `: self && !self.out && new Date(self.checked).getFullYear() > 2000 ? `},
		{"Set it in Windows before you go", "Set it in your system settings before you go"},
		{"Windows says this connection is metered, such as a phone hotspot.", "Your system says this connection is metered, such as a phone hotspot."},
		{"Needs Windows location turned on, and usually internet.", "Not every Linux system can give one. It usually needs internet."},
		{"Leave this off if Windows plays sound", "Leave this off if this PC plays sound"},
		{`<p style="margin-top:14px">To run from a USB stick, make a folder named HamFieldData beside the launcher and start it again. Everything is then kept there.</p>`, ``},
		{"asks SourceForge, GitLab, GitHub and Windows' own package service for version numbers.", "asks SourceForge and GitLab for version numbers. Programs you install come from your system's own software catalog."},
		{" New launcher versions come from GitHub.", " GitHub tells it when there is a new launcher version."},
		{"Windows did not give a location.", "Your system did not give a location."},
		{` If Windows already uses it as a location sensor, press "Use this PC's location" instead.`, ``},
		{"If Windows asks for permission, press Yes.", "When your system asks for a password, it is the one you log in with."},
	},
	"formspage.js": {
		{"Windows asks which app to use. Not every mail app is on its list.", "Your system asks which app to use. Not every mail app is on its list."},
		{"Windows could not share the PDF.", "The PDF could not be shared."},
	},
	"guide.js": {
		{"Look on the radio maker's website for a USB driver, and install it before you plug in the cable. Then one", "Linux already has the drivers for most of these radios. One"},
		{"Keep Windows sounds off the air", "Keep the PC's sounds off the air"},
		{"When the radio is connected, Windows may start using it as the speaker. In Windows, open Settings, System, Sound, and set output and input back to your normal speakers and microphone.", "When the radio is connected, the PC may start using it as the speaker. " + linuxSound},
		{"its COM port and the baud rate", "its serial port and the baud rate"},
		{"To correct it, open Windows Settings, Time & language, Date & time, and press Sync now.", "To correct it, open Date & Time in your system settings, and turn on the network or automatic time."},
		// Winlink Express and VARA are made for Windows only.
		{`"Install Winlink Express", ["Winlink sends email over the radio. On first start, add your callsign, choose a password, and enter a normal email address for password recovery. It is free. You can close the reminder to register."], { program: "winlink" }`,
			`"Install Pat for Winlink", ["Winlink sends email over the radio. Its usual program, Winlink Express, is made for Windows only. On Linux, hams use Pat, which is free and shows its pages in your web browser. Enter your callsign on the Setup page before you start it. If you have no Winlink account yet, ask someone in your group to help you make one."], { program: "pat", links: [link("Pat's own guide", "https://getpat.io/")] }`},
		{`["In Winlink Express, choose Telnet Winlink beside Open Session. Write a message to your own email and post it to the outbox. Then open the session and press Start. This checks your account before you add the radio."]`,
			`["In Pat, write a message to your own email and post it to the outbox. Then press Connect and choose telnet. This checks your account before you add the radio."]`},
		{`if (any) step("vara", vhf ? "Add VARA FM for sending by radio" : "Add VARA HF for sending by radio", ["VARA is the modem most Winlink stations use. It is free at a lower speed, and a paid key makes it faster."], { program: vhf ? "varafm" : "varahf" });`,
			`if (any) step("vara", "Ask your group how they send by radio", ["Most Winlink stations use the VARA modem, which is made for Windows only. Ask which other ways your group's stations accept, such as packet or ARDOP, before you count on Linux for this."]);`},
	},
	"rigs.js": {
		{"The IC-705 makes two COM ports", "The IC-705 makes two serial ports"},
		{"Has a COM port as well as sound", "Has a serial port as well as sound"},
		{"no COM port", "no serial port"},
		{"If no COM port shows, install the CP210x driver from Silicon Labs.", "Linux already has its driver."},
		{"Start with both Windows levels between 20 and 50%, and turn off AGC for the interface's microphone.", "Start with the PC's output and input levels for it between 20 and 50%."},
		{"Start with both Windows levels at 50%, and turn off AGC for the interface's microphone.", "Start with the PC's output and input levels for it at 50%."},
		{"Set the SignaLink's playback volume in Windows to 100%", "Set the SignaLink's output volume in your sound settings to 100%"},
		{"Silicon Labs Standard COM Port", "the SCU-17's second serial port"},
		{"It makes two COM ports. The Enhanced one is for control, and the Standard one is for push-to-talk.", "It makes two serial ports, one for control and one for push-to-talk. If the first one you try does not work, use the other."},
		{"Install Yaesu's virtual COM port driver before you plug it in.", "Linux already has its driver."},
		{"the RIGblaster's COM port", "the RIGblaster's serial port"},
		{"the COM port that appears when you plug it in", "the serial port that appears when you plug it in"},
		{`"Install the USB driver", [r.note, `, `"Connect the radio", [r.note, `},
		{"Look on ${r.brand === \"Not listed\" ? \"the radio maker\" : r.brand}'s website for a USB driver for this radio. Install it before you plug the radio in.", "Linux already has the drivers for most radios, so there is usually nothing to install."},
		{"Then connect one USB cable", "Connect one USB cable"},
		{"Check that Windows sees the radio", "Check that the PC sees the radio"},
		{`Right-click the Start button and open Device Manager. Under "Sound, video and game controllers" you should see ${dev}.`, `Open Sound in your system settings. Under output and under input you should see ${dev}. The name can be a little different on Linux.`},
		{` Under "Ports (COM & LPT)", note the radio's COM number, such as COM5.`, ` For the serial port, look in the port list of the radio program: ` + linuxPort},
		{` Under "Ports (COM & LPT)", find ${b.port} and note its COM number, such as COM5.`, ` The interface also makes a serial port. In the port lists of the radio programs, ` + linuxPort},
		{"Windows may start using the radio as its speaker, and that would put PC sounds on the air. Open Settings, System, Sound, and set output and input back to your normal speakers and microphone.", "The PC may start using the radio as its speaker, and that would put its sounds on the air. " + linuxSound},
		{"Choose your radio's model and its COM port", "Choose your radio's model and its serial port"},
		{"choose the COM port you noted", "choose the interface's serial port"},
		{"If a COM port appeared", "If a serial port appeared"},
		{"WSJT-X and Winlink's VARA ask for the same two things.", "WSJT-X asks for the same two things."},
		{"COM port and baud rate. Only one program can use the COM port at a time", "serial port and baud rate. Only one program can use the serial port at a time"},
		{"choose RTS and the COM port you noted", "choose RTS and the interface's serial port"},
		{"choose DTR and the COM port you noted", "choose DTR and the interface's serial port"},
		{"check the COM port and the baud rate", "check the serial port and the baud rate"},
		{"its Windows volume", "its volume on the PC"},
	},
}
