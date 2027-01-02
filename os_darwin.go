package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func init() {
	catalogue, sources, sfInstaller = macCatalogue, macSources, macInstaller
	pageText, say, printKey = macPage, macSay, "Command-P"
	selfUpdates = false // the file the launcher updates itself from is for Windows
}

// tool runs one of macOS's own command line tools.
func tool(limit time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	b, err := exec.CommandContext(ctx, name, args...).Output()
	var x *exec.ExitError
	if errors.As(err, &x) && len(x.Stderr) > 0 {
		err = errors.New(strings.TrimSpace(string(x.Stderr)))
	}
	return strings.TrimSpace(string(b)), err
}

// bundle is the .app folder the launcher runs from, or "".
func bundle() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if i := strings.Index(exe, ".app/Contents/MacOS/"); i > 0 {
		return exe[:i+4]
	}
	return ""
}

// detach starts the launcher again on its own and reports that this copy can
// end. macOS only passes on a second click on the icon to a program that has
// ended, and that click is what opens the window again. The one that stays
// runs from a copy of its own: macOS can take away the file of a downloaded
// program when its icon is moved or replaced, and that hung the launcher.
func detach() bool {
	const mark = "HFL_ON_ITS_OWN"
	if os.Getenv(mark) != "" || bundle() == "" {
		os.Unsetenv(mark)
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	if own, err := ownCopy(filepath.Join(dataDir(), "program"), bundle(), filepath.Base(exe)); err == nil {
		exe = own
	} else {
		log.Printf("running from the downloaded file: %v", err)
	}
	c := exec.Command(exe, os.Args[1:]...)
	c.Env = append(os.Environ(), mark+"=1")
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return c.Start() == nil
}

func shortcutDirs() []string  { return nil }
func programRoots() []string  { return nil }
func searchRoots() []scanRoot { return nil }
func storeApps() []App        { return nil }
func registryApps() []App     { return macApps(macAppDirs()) }

func registryVersions() [][2]string     { return nil }
func meteredNetwork() bool              { return false } // macOS has no plain answer
func runInstaller(string, string) error { return errors.New("programs are installed by hand on a Mac") }
func wingetInstall(string, string) error {
	return errors.New("programs are installed by hand on a Mac")
}
func wingetUpgrades() ([]wingetRow, error) { return nil, nil }
func runningFile() string                  { return "" }

func runningExes() map[string]bool {
	out, err := tool(5*time.Second, "/bin/ps", "-axo", "comm=")
	if err != nil {
		log.Printf("running programs: %v", err)
	}
	return appsIn(out)
}

// shellOpen opens a program, file, folder or address the way a double-click
// does. With options, a program gets a new copy, or it would not see them.
func shellOpen(path, args, _ string) error {
	a := []string{path}
	if l := splitArgs(args); len(l) > 0 {
		a = append([]string{"-n", path, "--args"}, l...)
	}
	_, err := tool(30*time.Second, "/usr/bin/open", a...)
	return err
}

func showFile(path string) error {
	_, err := tool(30*time.Second, "/usr/bin/open", "-R", path)
	return err
}

func documentsDir() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(h, "Documents")
}

func pickFile() (string, error) {
	p, err := tool(10*time.Minute, "/usr/bin/osascript",
		"-e", `activate`,
		"-e", `POSIX path of (choose file with prompt "Choose a program" default location (POSIX file "/Applications"))`)
	if err != nil {
		if strings.Contains(err.Error(), "-128") { // cancelled
			return "", nil
		}
		return "", err
	}
	return strings.TrimSuffix(p, "/"), nil
}

func messageBox(title, text string) {
	tool(10*time.Minute, "/usr/bin/osascript", "-e", "on run a", "-e", "activate", "-e", "display alert (item 1 of a) message (item 2 of a) as critical", "-e", "end run", title, text)
}

var browser *exec.Cmd // the window, when the launcher opened its own

// ownWindow tells which process shows the page, and the file in which it waits
// for the address. The app's own window (mac/window.m) sets it. Without it, as
// when the launcher is started by itself, the page is shown in a browser.
var ownWindow = func() (w struct {
	pid  int
	file string
}) {
	pid, file, _ := strings.Cut(os.Getenv("HFL_WINDOW"), " ")
	w.pid, _ = strconv.Atoi(pid)
	w.file = file
	return w
}()

// windowOpen reports whether the app's own window is still there.
func windowOpen() (open, own bool) {
	if ownWindow.pid <= 1 {
		return false, false
	}
	return syscall.Kill(ownWindow.pid, 0) == nil, true
}

func openWindow(url, dir string) {
	if ownWindow.file != "" {
		os.Unsetenv("HFL_WINDOW") // not for the programs started from here
		if err := os.WriteFile(ownWindow.file, []byte(url+"\n"), 0o600); err != nil {
			fatal("The window could not be opened.\n" + err.Error())
		}
		return
	}
	for _, app := range []string{"Google Chrome", "Microsoft Edge", "Brave Browser", "Chromium"} {
		for _, root := range macAppDirs() {
			b := filepath.Join(root, app+".app", "Contents", "MacOS", app)
			if _, err := os.Stat(b); err != nil {
				continue
			}
			c := exec.Command(b, "--app="+url, "--user-data-dir="+filepath.Join(dir, "window"), "--window-size=1240,820",
				"--no-first-run", "--no-default-browser-check", "--disable-sync",
				"--disable-background-timer-throttling", "--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows")
			if err := c.Start(); err == nil {
				go c.Wait()
				browser = c
				return
			}
		}
	}
	if err := shellOpen(url, "", ""); err != nil {
		fatal("No web browser could be opened.\n" + err.Error())
	}
}

// showWindow brings the open window to the front, and reports whether there
// was one. A second start would otherwise put another window on top of it.
func showWindow(url, dir string) bool {
	if ownWindow.file != "" {
		return false
	}
	r, err := http.Get(strings.Replace(url, "/?t=", "/hello?t=", 1))
	if err != nil {
		return false
	}
	r.Body.Close()
	if quiet, err := strconv.Atoi(r.Header.Get("X-HFL-Quiet")); err != nil || quiet >= quietTicks {
		return false
	}
	ps, _ := tool(5*time.Second, "/bin/ps", "-axww", "-o", "pid=,args=")
	pid := windowPID(ps, filepath.Join(dir, "window"))
	if pid == "" { // it is a page in the usual browser
		return false
	}
	out, err := tool(10*time.Second, "/usr/bin/osascript", "-l", "JavaScript", "-e", `function run(a) {
		ObjC.import("AppKit");
		const p = $.NSRunningApplication.runningApplicationWithProcessIdentifier(Number(a[0]));
		p.unhide; p.activateWithOptions($.NSApplicationActivateAllWindows | $.NSApplicationActivateIgnoringOtherApps);
		delay(0.5);
		return String($.NSRunningApplication.runningApplicationWithProcessIdentifier(Number(a[0])).active);
	}`, pid)
	if err != nil || out != "true" {
		log.Printf("the window did not come to the front: %q, %v", out, err)
		return false
	}
	return true
}

// closeWindow ends the browser copy that only the launcher uses. On a Mac it
// stays in the Dock after its window is closed.
func closeWindow() {
	if browser != nil {
		browser.Process.Signal(syscall.SIGTERM)
	}
}

func fileVersion(path string) string {
	v, _ := tool(5*time.Second, "/usr/bin/plutil", "-extract", "CFBundleShortVersionString", "raw", "-o", "-", filepath.Join(path, "Contents", "Info.plist"))
	return versionIn.FindString(v)
}

func onBattery() bool {
	out, _ := tool(5*time.Second, "/usr/bin/pmset", "-g", "batt")
	return strings.Contains(out, "'Battery Power'")
}

func osVersion() string {
	v, _ := tool(5*time.Second, "/usr/bin/sw_vers", "-productVersion")
	chip := "Intel"
	if arm, err := unix.SysctlUint32("hw.optional.arm64"); err == nil && arm == 1 {
		chip = "Apple silicon"
	}
	return "macOS " + v + ", " + chip + ", launcher built for " + runtime.GOARCH
}

func serialPorts() []GPSPort {
	dev, _ := filepath.Glob("/dev/cu.*")
	if len(dev) == 0 {
		return []GPSPort{}
	}
	tree, _ := tool(10*time.Second, "/usr/sbin/ioreg", "-r", "-c", "IOUSBHostDevice", "-l", "-w0")
	return macPorts(dev, usbNames(tree))
}

type ttyPort int

// openSerial opens a port for reading. macOS raises the RTS and DTR lines when
// it opens a port, and those can key a radio, so they are dropped at once.
func openSerial(port string, baud uint32) (serialPort, error) {
	fd, err := unix.Open("/dev/"+filepath.Base(port), unix.O_RDONLY|unix.O_NOCTTY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, unix.EBUSY) {
			return nil, errors.New("another program is using the GPS. Close it and try again")
		}
		return nil, errors.New("the GPS could not be opened. Unplug it, plug it back in, and try again")
	}
	unix.IoctlSetPointerInt(fd, unix.TIOCMBIC, unix.TIOCM_RTS|unix.TIOCM_DTR)
	fail := func() (serialPort, error) {
		unix.Close(fd)
		return nil, errors.New("the GPS could not be set up")
	}
	if unix.IoctlSetInt(fd, unix.TIOCEXCL, 0) != nil {
		return fail()
	}
	t, err := unix.IoctlGetTermios(fd, unix.TIOCGETA)
	if err != nil {
		return fail()
	}
	t.Iflag, t.Oflag, t.Lflag = unix.IGNPAR, 0, 0
	t.Cflag = unix.CS8 | unix.CREAD | unix.CLOCAL
	t.Ispeed, t.Ospeed = uint64(baud), uint64(baud)
	t.Cc[unix.VMIN], t.Cc[unix.VTIME] = 0, 1 // answer within a tenth of a second
	if unix.IoctlSetTermios(fd, unix.TIOCSETA, t) != nil || unix.SetNonblock(fd, false) != nil {
		return fail()
	}
	return ttyPort(fd), nil
}

func (p ttyPort) Read(b []byte) (int, error) {
	n, err := unix.Read(int(p), b)
	if errors.Is(err, unix.EINTR) || errors.Is(err, unix.EAGAIN) {
		return 0, nil
	}
	return max(n, 0), err
}

func (p ttyPort) Close() error { return unix.Close(int(p)) }
