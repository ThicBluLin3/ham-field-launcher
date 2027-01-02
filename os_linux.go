//go:build app

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// The Linux version. It is built with "-tags app". Without the tag, a build on
// Linux gets the stand-ins in os_other.go, which the tests use.

const libDir = "/usr/lib/lets-play-radio/" // see linux/build.sh

func init() {
	catalogue, sources, sfInstaller = linuxCatalogue, linuxSources, linuxInstaller
	pageText, say, exeOf = linuxPage, linuxSay, linuxExe
	systemVersion = latestPackage
	selfUpdates, newsFile = false, "latest-linux.json" // new versions come as a package
	portAccess, allowPorts = serialAccess, func() error { return admin("ports") }
	if _, err := os.Stat("/usr/bin/apt-get"); err != nil { // not a Debian kind of Linux
		for id, s := range sources {
			s.wingetID = ""
			sources[id] = s
		}
	}
}

// tool runs one of the system's command line tools, and answers in English.
func tool(limit time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Env = append(os.Environ(), "LC_ALL=C")
	b, err := c.Output()
	return strings.TrimSpace(string(b)), err
}

func home(p string) string {
	h, _ := os.UserHomeDir()
	return filepath.Join(h, p)
}

func menuDirs() []string {
	out := []string{home(".local/share/applications"), home(".local/share/flatpak/exports/share/applications")}
	data := os.Getenv("XDG_DATA_DIRS")
	if data == "" {
		data = "/usr/local/share:/usr/share"
	}
	for _, d := range strings.Split(data, ":") {
		out = append(out, filepath.Join(d, "applications"))
	}
	return append(out, "/usr/share/applications", "/var/lib/flatpak/exports/share/applications", "/var/lib/snapd/desktop/applications")
}

func registryApps() []App {
	apps := menuApps(menuDirs())
	return append(apps, plainFiles(apps, []string{"/usr/local/bin", "/usr/bin", home(".local/bin"), home("bin")})...)
}

func storeApps() []App {
	dirs := []string{home("Applications"), home("AppImages"), home(".local/bin"), home("bin"), home("Desktop"), home("Downloads"), "/opt"}
	more, _ := filepath.Glob("/opt/*")
	return appImages(append(dirs, more...))
}

func shortcutDirs() []string            { return nil }
func programRoots() []string            { return nil }
func searchRoots() []scanRoot           { return nil }
func registryVersions() [][2]string     { return nil }
func runInstaller(string, string) error { return errors.New("use the program's own page") }
func runningFile() string               { return "" }
func detach() bool                      { return false }

// runningExes lists the running programs by file name. A script is listed by
// the name the system shows for it, and an AppImage by its whole path.
func runningExes() map[string]bool {
	out := map[string]bool{}
	all, _ := filepath.Glob("/proc/[0-9]*")
	for _, p := range all {
		if b, err := os.ReadFile(p + "/comm"); err == nil {
			out[strings.ToLower(strings.TrimSpace(string(b)))] = true
		}
		exe, err := os.Readlink(p + "/exe")
		if err != nil {
			continue
		}
		out[strings.ToLower(filepath.Base(strings.TrimSuffix(exe, " (deleted)")))] = true
		if strings.HasPrefix(exe, "/tmp/") {
			b, _ := os.ReadFile(p + "/environ")
			for _, v := range strings.Split(string(b), "\x00") {
				if f, ok := strings.CutPrefix(v, "APPIMAGE="); ok {
					out[strings.ToLower(f)] = true
				}
			}
		}
	}
	return out
}

// fileVersion asks which package a file belongs to, and for its version.
func fileVersion(path string) string {
	who, err := tool(10*time.Second, "dpkg-query", "-S", path)
	if err != nil {
		return ""
	}
	pkg, _, _ := strings.Cut(who, ":")
	pkg, _, _ = strings.Cut(pkg, ",")
	v, _ := tool(5*time.Second, "dpkg-query", "-W", "-f", "${Version}", pkg)
	return debVersion(v)
}

func wingetUpgrades() ([]wingetRow, error) {
	all, err := aptPackages()
	return aptUpgrades(all), err
}

func aptPackages() ([]aptPackage, error) {
	args := []string{"policy"}
	for _, s := range sources {
		if s.wingetID != "" {
			args = append(args, s.wingetID)
		}
	}
	if len(args) == 1 {
		return nil, nil
	}
	out, err := tool(30*time.Second, "apt-cache", args...)
	all := parsePolicy(out)
	if _, err := os.Stat(libDir + "flrig.deb"); err == nil {
		all = offerFixedFlrig(all)
	}
	return all, err
}

// latestPackage is the version the system would install.
func latestPackage(pkg string) string {
	out, _ := tool(30*time.Second, "apt-cache", "policy", pkg)
	for _, p := range parsePolicy(out) {
		return debVersion(p.candidate)
	}
	return ""
}

func wingetInstall(how, pkg string) error { return admin(how, pkg) }

// admin runs the one script that may change the system. The system asks the
// user for a password first. The script only does a few fixed things.
func admin(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	b, err := exec.CommandContext(ctx, "pkexec", append([]string{libDir + "admin"}, args...)...).CombinedOutput()
	if err == nil {
		return nil
	}
	log.Printf("admin %v: %v\n%s", args, err, b)
	var x *exec.ExitError
	if !errors.As(err, &x) {
		return errors.New("the system could not ask for your password")
	}
	switch x.ExitCode() {
	case 126:
		return errors.New("the password window was closed")
	case 127:
		return errors.New("the system did not allow it. Your user may not be an administrator of this PC")
	case 3:
		return errors.New("it is not in this system's software catalog. Use its own page")
	case 4:
		return errors.New("another program is installing software. Wait for it to finish, then try again")
	}
	return errors.New("the system's installer reported a problem. Check the internet connection and try again. Get help shows the details")
}

// serialAccess tells whether this user may use USB serial ports: "" when all
// is well, "ask" when not, and "restart" when it was allowed after logging in.
func serialAccess() string {
	if os.Getuid() == 0 {
		return ""
	}
	for _, p := range portFiles() {
		if unix.Access(p, unix.R_OK|unix.W_OK) == nil {
			return ""
		}
	}
	g, err := user.LookupGroup("dialout")
	if err != nil {
		return "" // another kind of Linux, with its own rules
	}
	id, _ := strconv.Atoi(g.Gid)
	if now, err := os.Getgroups(); err == nil && slices.Contains(now, id) {
		return ""
	}
	if u, err := user.Current(); err == nil {
		if l, err := u.GroupIds(); err == nil && slices.Contains(l, g.Gid) {
			return "restart"
		}
	}
	return "ask"
}

// start runs a program that goes on when the launcher ends. It reports a
// program that fails in its first moments.
func start(cmd []string, dir string, env ...string) error {
	if len(cmd) == 0 {
		return errors.New("its menu entry names no program")
	}
	c := exec.Command(cmd[0], cmd[1:]...)
	c.Dir, c.Env = dir, append(os.Environ(), env...)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if c.Dir == "" {
		c.Dir = home("")
	}
	if err := c.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist) {
			return errors.New("its program file is missing")
		}
		return err
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			if v, _ := tool(5*time.Second, "dpkg-query", "-W", "-f", "${Version}", "flrig"); filepath.Base(cmd[0]) == "flrig" && v == brokenFlrig {
				return errors.New("this system's own flrig has a fault and crashes. Open the Updates page, choose Check now, and update flrig")
			}
			return fmt.Errorf("it closed right away (%v)", err)
		}
	case <-time.After(700 * time.Millisecond):
	}
	return nil
}

// shellOpen opens a program, file, folder or address the way a double-click does.
func shellOpen(path, args, dir string) error {
	opts := splitArgs(args)
	if strings.Contains(path, "://") || strings.HasPrefix(path, "mailto:") {
		return start([]string{"xdg-open", path}, "")
	}
	if strings.HasSuffix(path, ".desktop") {
		e, ok := readMenuEntry(path)
		if !ok {
			return errors.New("its menu entry cannot be read")
		}
		cmd := e.command(opts)
		if e.terminal {
			cmd = append([]string{"x-terminal-emulator", "-e"}, cmd...)
		}
		if dir == "" {
			dir = e.dir
		}
		return start(cmd, dir)
	}
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	var env []string
	if strings.EqualFold(filepath.Ext(path), ".AppImage") {
		if st.Mode()&0o100 == 0 { // browsers save it without the right to run
			if err := os.Chmod(path, st.Mode().Perm()|0o100); err != nil {
				return err
			}
			st, _ = os.Stat(path)
		}
		if fuse, _ := filepath.Glob("/usr/lib/*/libfuse.so.2"); len(fuse) == 0 {
			env = append(env, "APPIMAGE_EXTRACT_AND_RUN=1")
		}
	}
	if !st.Mode().IsRegular() || st.Mode()&0o111 == 0 {
		return start([]string{"xdg-open", path}, "")
	}
	if b := filepath.Base(path); len(opts) == 0 && (b == "pat" || b == "pat-winlink") {
		return startPat(path)
	}
	return start(append([]string{path}, opts...), dir, env...)
}

// Pat's usual address is localhost:8080, but flmsg takes that one for its forms.
var patPages = []string{"http://localhost:8090/", "http://localhost:8091/", "http://localhost:8092/", "http://localhost:8080/"}

// startPat runs Pat, which shows its pages in the browser, and opens them.
func startPat(path string) error {
	page := ""
	if runningExes()[filepath.Base(path)] {
		page = findPat(patPages)
	}
	if page == "" {
		if page = freePage(patPages); page == "" {
			return errors.New("other programs are using the addresses that Pat can have. Restart the PC, then try again")
		}
		cmd := []string{path}
		if c := stationCall(); c != "" {
			cmd = append(cmd, "--mycall", c)
		}
		if err := start(append(cmd, "http", "--addr", strings.TrimSuffix(strings.TrimPrefix(page, "http://"), "/")), ""); err != nil {
			if stationCall() == "" {
				return errors.New("it needs your callsign. Enter it on the Setup page, then start Pat again")
			}
			return err
		}
		up := false
		for i := 0; i < 20 && !up; i++ {
			time.Sleep(250 * time.Millisecond)
			up = findPat([]string{page}) != ""
		}
		if !up {
			return errors.New("its page did not open. Close Pat if it is running, then try again")
		}
	}
	if err := start([]string{"xdg-open", page}, ""); err != nil {
		log.Printf("Pat's page: %v", err)
		return errors.New("it is running, but no web browser opened. Go to " + page + " in your browser")
	}
	return nil
}

// showFile selects a file in the file manager, or else opens its folder.
func showFile(path string) error {
	u := strings.ReplaceAll((&url.URL{Scheme: "file", Path: path}).String(), "'", "%27")
	if _, err := tool(5*time.Second, "gdbus", "call", "--session", "--dest", "org.freedesktop.FileManager1", "--object-path", "/org/freedesktop/FileManager1",
		"--method", "org.freedesktop.FileManager1.ShowItems", "['"+u+"']", ""); err == nil {
		return nil
	}
	return start([]string{"xdg-open", filepath.Dir(path)}, "")
}

func documentsDir() string {
	if p, err := tool(3*time.Second, "xdg-user-dir", "DOCUMENTS"); err == nil && filepath.IsAbs(p) && p != home("") {
		return p
	}
	return home("Documents")
}

func pickFile() (string, error) {
	p, err := tool(10*time.Minute, "zenity", "--file-selection", "--title=Choose a program", "--filename=/usr/share/applications/")
	var x *exec.ExitError
	if errors.As(err, &x) && x.ExitCode() == 1 { // cancelled
		return "", nil
	}
	return p, err
}

func messageBox(title, text string) {
	tool(10*time.Minute, "zenity", "--error", "--no-markup", "--title="+title, "--text="+text)
}

// The window is a small program of its own, linux/window.py. Without it, or
// when it does not work here, the page is shown in a browser.
var (
	window     *exec.Cmd
	windowGone atomic.Bool
)

func windowFile(dir string) string { return filepath.Join(dir, "window.pid") }

func openWindow(page, dir string) {
	c := exec.Command("/usr/bin/python3", "-I", libDir+"window.py", filepath.Join(dir, "window"))
	c.Env = append(os.Environ(), "HFL_URL="+page)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	c.Stderr = log.Writer()
	if err := c.Start(); err == nil {
		done := make(chan error, 1)
		go func() { done <- c.Wait(); windowGone.Store(true) }()
		select {
		case err := <-done:
			if err == nil { // closed already
				window = c
				return
			}
			log.Printf("the launcher's own window did not open: %v", err)
			windowGone.Store(false)
		case <-time.After(3 * time.Second):
			window = c
			os.WriteFile(windowFile(dir), []byte(strconv.Itoa(c.Process.Pid)), 0o600)
			return
		}
	}
	for _, b := range []string{"google-chrome", "chromium", "chromium-browser", "microsoft-edge", "brave-browser"} {
		p, err := exec.LookPath(b)
		if err != nil {
			continue
		}
		profile := filepath.Join(dir, "browser")
		if real, _ := filepath.EvalSymlinks(p); strings.HasPrefix(p, "/snap/") || real == "/usr/bin/snap" {
			profile = home("snap/chromium/common/lets-play-radio") // a Snap can't write in hidden folders
		}
		if start([]string{p, "--app=" + page, "--user-data-dir=" + profile, "--class=lets-play-radio", "--window-size=1240,820", "--no-first-run", "--no-default-browser-check",
			"--disable-background-timer-throttling", "--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows"}, "") == nil {
			return
		}
	}
	if err := shellOpen(page, "", ""); err != nil {
		fatal("No web browser could be opened.\n" + err.Error())
	}
}

func windowOpen() (open, own bool) { return !windowGone.Load(), window != nil }

// showWindow brings the open window to the front for a second start.
func showWindow(_, dir string) bool {
	b, err := os.ReadFile(windowFile(dir))
	pid, _ := strconv.Atoi(string(b))
	if err != nil || pid <= 1 {
		return false
	}
	if c, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid)); strings.Contains(string(c), libDir+"window.py") {
		return syscall.Kill(pid, syscall.SIGUSR2) == nil
	}
	return false
}

func closeWindow() {
	if window != nil && !windowGone.Load() {
		window.Process.Signal(syscall.SIGTERM)
	}
	os.Remove(windowFile(dataDir()))
}

func onBattery() bool {
	all, _ := filepath.Glob("/sys/class/power_supply/*")
	mains, on := false, false
	for _, p := range all {
		kind, _ := os.ReadFile(p + "/type")
		if k := strings.TrimSpace(string(kind)); k == "Mains" || k == "USB" {
			b, _ := os.ReadFile(p + "/online")
			mains, on = true, on || strings.TrimSpace(string(b)) == "1"
		}
	}
	return mains && !on
}

func meteredNetwork() bool {
	v, _ := tool(3*time.Second, "busctl", "get-property", "org.freedesktop.NetworkManager", "/org/freedesktop/NetworkManager", "org.freedesktop.NetworkManager", "Metered")
	return v == "u 1" || v == "u 3" // yes, or a guess of yes
}

func osVersion() string {
	name := "Linux"
	b, _ := os.ReadFile("/etc/os-release")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			name = strings.Trim(v, `"`)
		}
	}
	return name + ", " + orText(os.Getenv("XDG_CURRENT_DESKTOP"), "unknown desktop") + " on " + orText(os.Getenv("XDG_SESSION_TYPE"), "unknown screen") + ", launcher built for " + runtime.GOARCH
}

func portFiles() []string {
	a, _ := filepath.Glob("/dev/ttyUSB*")
	b, _ := filepath.Glob("/dev/ttyACM*")
	return append(a, b...)
}

func serialPorts() []GPSPort { return usbPorts("/sys/class/tty", portFiles()) }

type ttyPort int

var bauds = map[uint32]uint32{4800: unix.B4800, 9600: unix.B9600, 38400: unix.B38400, 115200: unix.B115200}

// openSerial opens a port for reading. Linux raises the RTS and DTR lines when
// it opens a port, and those can key a radio, so they are dropped at once.
func openSerial(port string, baud uint32) (serialPort, error) {
	fd, err := unix.Open("/dev/"+filepath.Base(port), unix.O_RDONLY|unix.O_NOCTTY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, unix.EBUSY) {
			return nil, errors.New("another program is using the GPS. Close it and try again")
		}
		if errors.Is(err, unix.EACCES) {
			return nil, errors.New("this PC does not let you use USB ports yet. The Radio setup page has a button that allows it")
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
	t, err := unix.IoctlGetTermios(fd, unix.TCGETS)
	if err != nil {
		return fail()
	}
	speed := bauds[baud]
	t.Iflag, t.Oflag, t.Lflag = unix.IGNPAR, 0, 0
	t.Cflag = unix.CS8 | unix.CREAD | unix.CLOCAL | speed
	t.Ispeed, t.Ospeed = speed, speed
	t.Cc[unix.VMIN], t.Cc[unix.VTIME] = 0, 1 // answer within a tenth of a second
	if unix.IoctlSetTermios(fd, unix.TCSETS, t) != nil || unix.SetNonblock(fd, false) != nil {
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
