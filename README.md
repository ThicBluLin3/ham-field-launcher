# Let's Play Radio™

**Less setup. More CQ.™ Ham radio made easy.** It used to be called Ham Field Launcher, and the files still carry that name.

Maintained by Adam Watson, N4AKW. Website: [letsplayradio.com](https://letsplayradio.com)

One window for ham radio in the field on Windows and Linux, made for RACES and POTA.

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

An iPhone and iPad app made from the same pages is in [iphone-ipad-app](iphone-ipad-app). It is not in the App Store yet.

## Get it

Download [HamFieldLauncher.zip](https://github.com/ThicBluLin3/ham-field-launcher/raw/main/HamFieldLauncher.zip), unzip it and run `HamFieldLauncher.exe`. It needs Windows 10 or 11, 32-bit or 64-bit.

The program is signed since version 0.7.0. The publisher is "Open Source Developer Adam Watson". Windows may still ask before running it, because it is new. If Windows shows another publisher, or names a virus or a Trojan, do not run it, and please [open an issue](https://github.com/ThicBluLin3/ham-field-launcher/issues).

For Linux, download [lets-play-radio_amd64.deb](https://github.com/ThicBluLin3/ham-field-launcher/raw/main/lets-play-radio_amd64.deb) and open it, or run `sudo apt install ./lets-play-radio_amd64.deb`. It needs a 64-bit PC with Linux Mint 22 or 27, or Ubuntu 24.04 or 26.04.

Windows Defender blocked version 0.6.0 as `Trojan:Script/Wacatac.B!ml` on 2026-12-26. Microsoft reviewed that file, found it was not malware, and removed the detection. Version 0.7.0 was sent to Microsoft on 2026-12-27, and their answer is still open. Version 0.7.1 only fixes installing and updating flrig, and finding World Radio League Desktop.

## Build it

With Go installed, run `./release.sh "What changed."` on Linux, macOS or WSL. It tests and builds the program, and writes `latest.json` and `HamFieldLauncher.exe.gz`, which running launchers update from once they are on `main`.

A Mac version is being tested and has no public download yet. `mac/build.sh` makes it on a Mac, and [a workflow](.github/workflows/mac.yml) builds and starts it on one of GitHub's Macs for each pull request. It shares the pages in `web`; `mac_text.go` changes their wording from Windows to Mac, and `programs_mac.go` lists the programs it looks for.

Map outlines come from Natural Earth and the US Census Bureau, by way of the `world-atlas` and `us-atlas` packages.

### Linux version

`linux/release.sh "What changed."` makes the download and `latest-linux.json`, which tells running Linux launchers that there is a new version. They do not install it by themselves. `linux/build.sh` makes one `.deb` for Debian, Ubuntu and Linux Mint, and `linux/try.sh` tries it on a throwaway Ubuntu. It shows the same pages in its own window (`linux/window.py`), installs programs from the system's own software catalog, and asks for a password first. Only `linux/admin` runs as administrator. Winlink Express and VARA are made for Windows only, so Pat takes their place. The flrig in Ubuntu 26.04 and Mint 27 crashes at the start, so the package brings a repaired build, made by `linux/flrig.sh`.

## License

Free and open source under the [GNU General Public License](LICENSE), version 3 or later, with an [additional permission for app stores](LICENSE-APP-STORE.md). Credits for the work of others in the program are in [web/credits.txt](web/credits.txt). The radio programs it opens or downloads are separate and have their own licenses.
