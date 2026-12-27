LET'S PLAY RADIO
Less setup. More CQ.
Ham radio made easy

To start
1. Unzip, then double-click HamFieldLauncher.exe. Nothing is installed.
2. Windows may say "Windows protected your PC", because the program is new.
   Choose More info. If the publisher is "Open Source Developer Adam Watson",
   choose Run anyway. If it is anyone else, or if Windows names a virus or a
   Trojan, do not run it. Report it on the GitHub page below.
3. Enter your callsign and grid square in Setup, and press Save.

Needs Windows 10 or 11, 32-bit or 64-bit, with Microsoft Edge or Chrome.

Before you go out
Open it once while you have internet. The forecast, alerts, band report and
spots are kept for use offline, marked with their age.

If a program is not found
Press "Search this PC again", or open "This PC" to see everything installed.
Use "Add a program" to choose a file yourself.

Program updates
The launcher checks every two weeks, while it is open and online. On the
Updates page, choose Manual (you press Update) or Automatic (it installs
updates for ham programs by itself).

The launcher also downloads its own new versions, and installs them when you
restart or close it.

To run from a USB stick
Make a folder named HamFieldData beside HamFieldLauncher.exe.

To build from source
Install Go 1.27, then run:
  set GOOS=windows
  set GOARCH=386
  go build -trimpath -buildvcs=false -ldflags "-H windowsgui" -o HamFieldLauncher.exe .

License
Free and open source, under the GNU General Public License, version 3 or later.
See LICENSE.txt. Credits are in the launcher, at the bottom of Setup.
Source code: https://github.com/ThicBluLin3/ham-field-launcher
