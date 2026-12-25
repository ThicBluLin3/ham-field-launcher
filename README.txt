HAM FIELD LAUNCHER

To start
1. Unzip, then double-click HamFieldLauncher.exe. Nothing is installed.
2. Windows may say "Windows protected your PC", because the file is not
   signed. Choose More info, then Run anyway.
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
  go build -trimpath -ldflags "-s -w -H windowsgui" -o HamFieldLauncher.exe .
