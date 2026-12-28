# Let's Play Radio™

**Less setup. More CQ.™ Ham radio made easy.** It used to be called Ham Field Launcher, and the files still carry that name.

Maintained by Adam Watson, N4AKW. Website: [letsplayradio.com](https://letsplayradio.com)

One window for ham radio in the field on Windows, made for RACES and POTA.

- Getting started page: three questions give a new ham an ordered plan, with one-press installs
- USB GPS for your grid square and a clock check without internet
- Get help page: makes a report to read and share by hand, without your callsign or location
- Calculators: wire antenna lengths, battery time, distance and heading, Ohm's law, wavelength, reactance and resonance
- Radio setup page: choose a radio and sound interface, and get the cable, menu settings, sound and push-to-talk steps for that pair
- Finds the ham programs on the PC and starts them, one at a time or as a kit
- UTC and local time, National Weather Service forecast, alerts and radar, band conditions
- Live map of POTA stations
- Callsign lookup for US amateur and GMRS licenses, with FCC lists saved for offline use
- ICS forms 213, 214, 205, 205A, 211 and 309: start with the incident and your details filled in, take channels and net log entries, make a PDF, go out through your own mail app, wait in a list while offline, and open in flmsg (all but the 211)
- ICS-309 net log, contact log with ADIF export, checklists, frequencies, grid tools
- Checks programs for updates every two weeks, and keeps itself up to date
- Keeps working offline with the last data it loaded

The phone version is in [docs/forms](docs/forms). It has the ICS forms, live POTA spots, a contact log with ADIF export, channels, checklists, the calculators and callsign lookup. The callsign lists are made each week from the FCC's public files by [a workflow](.github/workflows/callsigns.yml), and kept on the branch `callsign-lists`. It is a web page that can be added to the Home Screen, works with no signal, and sends the PDF through the phone's own mail app. `calc.js`, `forms.js` and `pdf.js` there are copies of the ones in `web`, and `go test .` checks that they match.

## Get it

**The download is paused until the signed version 0.7.0 is ready.** Windows Defender blocked version 0.6.0 as `Trojan:Script/Wacatac.B!ml` on 2026-12-26. Microsoft reviewed the file the same day, found it was not malware, and removed the detection. If Windows still blocks a copy you have, please do not override it. Update Windows Defender, and [open an issue](https://github.com/ThicBluLin3/ham-field-launcher/issues) if it happens again.

## Build it

With Go installed, run `./release.sh "What changed."` on Linux, macOS or WSL. It tests and builds the program, and writes `latest.json` and `HamFieldLauncher.exe.gz`, which running launchers update from once they are on `main`.

Map outlines come from Natural Earth and the US Census Bureau, by way of the `world-atlas` and `us-atlas` packages.

## License

Free and open source under the [GNU General Public License](LICENSE), version 3 or later. Credits for the work of others in the program are in [web/credits.txt](web/credits.txt). The radio programs it opens or downloads are separate and have their own licenses.
