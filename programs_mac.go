package main

import (
	"bytes"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The Mac version's own list of programs, and what it reads from the system's
// tools. Nothing here is specific to a build, so it is tested everywhere.

// Where a Mac keeps its programs. Other folders are left alone, because
// looking in Documents, Desktop or Downloads makes macOS ask for permission.
func macAppDirs() []string {
	out := []string{"/Applications"}
	if h, err := os.UserHomeDir(); err == nil {
		out = append(out, filepath.Join(h, "Applications"))
	}
	return out
}

var macCatalogue = []known{
	{id: "flrig", name: "flrig", desc: "Rig control", group: "Fldigi suite", shortcut: `^flrig\b`, url: "https://sourceforge.net/projects/fldigi/files/flrig/", kits: []string{"RACES", "POTA"}},
	{id: "fldigi", name: "fldigi", desc: "Digital modes: PSK, RTTY, Olivia, MFSK", group: "Fldigi suite", shortcut: `^fldigi\b`, url: "https://sourceforge.net/projects/fldigi/files/fldigi/", kits: []string{"RACES", "POTA"}},
	{id: "flmsg", name: "flmsg", desc: "ICS and radiogram message forms", group: "Fldigi suite", shortcut: `^flmsg\b`, url: "https://sourceforge.net/projects/fldigi/files/flmsg/", kits: []string{"RACES"}},
	{id: "flamp", name: "flamp", desc: "Sends files to many stations at once", group: "Fldigi suite", shortcut: `^flamp\b`, url: "https://sourceforge.net/projects/fldigi/files/flamp/", kits: []string{"RACES"}},
	{id: "flwrap", name: "flwrap", desc: "Wraps files with a checksum", group: "Fldigi suite", shortcut: `^flwrap\b`, url: "https://sourceforge.net/projects/fldigi/files/flwrap/"},
	{id: "flnet", name: "flnet", desc: "Net control check-in list", group: "Fldigi suite", shortcut: `^flnet\b`, url: "https://sourceforge.net/projects/fldigi/files/flnet/"},
	{id: "fllog", name: "fllog", desc: "Logbook shared with fldigi", group: "Fldigi suite", shortcut: `^fllog\b`, url: "https://sourceforge.net/projects/fldigi/files/fllog/"},
	{id: "flarq", name: "flarq", desc: "Error-free file transfer", group: "Fldigi suite", shortcut: `^flarq\b`, url: "https://sourceforge.net/projects/fldigi/files/fldigi/"},

	{id: "wrl", name: "World Radio League Desktop", desc: "Logbook, works offline and syncs later", group: "Logging", shortcut: `^(wrl|world ?radio ?league)`, url: "https://app.worldradioleague.com/integration", kits: []string{"POTA"}},
	{id: "tqsl", name: "TQSL", desc: "Signs and uploads your log to Logbook of the World", group: "Logging", shortcut: `^(tqsl|trusted ?qsl)\b`, url: "https://www.arrl.org/tqsl-download"},
	{id: "gridtracker", name: "GridTracker 2", desc: "Live map of FT8 and JS8 stations", group: "Logging", shortcut: `^gridtracker`, url: "https://gridtracker.org/"},

	{id: "wsjtx", name: "WSJT-X", desc: "FT8, FT4 and other weak-signal modes", group: "Messaging and digital", shortcut: `^wsjt-?x\b`, url: "https://wsjt.sourceforge.io/wsjtx.html"},
	{id: "chirp", name: "CHIRP", desc: "Programs handheld and mobile radios", group: "Radio setup", shortcut: `^chirp\b`, url: "https://chirpmyradio.com/projects/chirp/wiki/Download"},

	// Shown only when they are on this Mac.
	{id: "potacat", name: "POTACAT", desc: "POTA spots that tune your radio", group: "Logging", shortcut: `^potacat\b`, extra: true},
	{id: "hamrs", name: "HAMRS", desc: "Portable logging for POTA", group: "Logging", shortcut: `^hamrs\b`, extra: true},
	{id: "rumlog", name: "RUMlogNG", desc: "Logbook and rig control", group: "Logging", shortcut: `^rumlog`, extra: true},
	{id: "macloggerdx", name: "MacLoggerDX", desc: "Logbook and rig control", group: "Logging", shortcut: `^macloggerdx`, extra: true},
	{id: "skookumlogger", name: "SkookumLogger", desc: "Contest logging", group: "Logging", shortcut: `^skookumlogger`, extra: true},
	{id: "js8call", name: "JS8Call", desc: "Weak-signal keyboard messaging", group: "Messaging and digital", shortcut: `^js8`, extra: true},
	{id: "jtdx", name: "JTDX", desc: "FT8 and FT4", group: "Messaging and digital", shortcut: `^jtdx`, extra: true},
	{id: "sdrpp", name: "SDR++", desc: "Software radio receiver", group: "Receivers", shortcut: `^sdr ?(\+\+|pp)`, extra: true},
	{id: "gqrx", name: "Gqrx", desc: "Software radio receiver", group: "Receivers", shortcut: `^gqrx`, extra: true},
	{id: "gpredict", name: "Gpredict", desc: "Tracks satellites and the space station", group: "Receivers", shortcut: `^gpredict\b`, extra: true},
}

// The launcher compares versions, and the user installs them by hand.
var macSources = map[string]source{
	"flrig":       {sf: "fldigi", sfPath: "/flrig"},
	"fldigi":      {sf: "fldigi", sfPath: "/fldigi"},
	"flmsg":       {sf: "fldigi", sfPath: "/flmsg"},
	"flamp":       {sf: "fldigi", sfPath: "/flamp"},
	"flwrap":      {sf: "fldigi", sfPath: "/flwrap"},
	"flnet":       {sf: "fldigi", sfPath: "/flnet"},
	"fllog":       {sf: "fldigi", sfPath: "/fllog"},
	"gridtracker": {gitlab: "gridtracker.org/gridtracker2"},
}

// Mac disk images in the fldigi project's feed. flarq has its own version
// numbers in fldigi's folder, so names are spelled out. Some end in a note
// about the Mac they were built on, such as _LI.
var macInstaller = regexp.MustCompile(`/(?:flrig|fldigi|flmsg|flamp|flwrap|flnet|fllog)-(\d+(?:\.\d+)+)(?:_[A-Z]+)?\.dmg$`)

// macApps lists the programs in some folders, and in the folders one below.
func macApps(dirs []string) []App {
	var out []App
	var look func(dir string, deeper bool)
	look = func(dir string, deeper bool) {
		all, _ := os.ReadDir(dir)
		for _, d := range all {
			p, name := filepath.Join(dir, d.Name()), d.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			if strings.EqualFold(filepath.Ext(name), ".app") {
				out = append(out, App{Name: name[:len(name)-4], Path: p, Source: "Applications folder"})
			} else if deeper && d.IsDir() {
				look(p, false)
			}
		}
	}
	for _, d := range dirs {
		look(d, true)
	}
	return out
}

// appsIn takes the programs out of a list of running files, as lower-case
// paths such as /applications/fldigi-4.2.13.app.
func appsIn(ps string) map[string]bool {
	out := map[string]bool{}
	for _, l := range strings.Split(strings.ToLower(ps), "\n") {
		if i := strings.Index(l, ".app/contents/"); i > 0 {
			out[strings.TrimSpace(l[:i+4])] = true
		}
	}
	return out
}

var (
	usbProduct = regexp.MustCompile(`"USB Product Name" = "([^"]*)"`)
	usbCallout = regexp.MustCompile(`"IOCalloutDevice" = "/dev/([^"]*)"`)
)

// usbNames reads the system's tree of USB devices, where a serial port comes
// under the device it belongs to, and gives each port its device's name.
func usbNames(tree string) map[string]string {
	out, product := map[string]string{}, ""
	for _, l := range strings.Split(tree, "\n") {
		if m := usbProduct.FindStringSubmatch(l); m != nil {
			product = strings.TrimSpace(m[1])
		} else if m := usbCallout.FindStringSubmatch(l); m != nil && product != "" {
			out[m[1]] = product
		}
	}
	return out
}

// macPorts makes the list to choose a GPS from out of the names in /dev.
func macPorts(dev []string, names map[string]string) []GPSPort {
	out := []GPSPort{}
	for _, p := range dev {
		p = filepath.Base(p)
		short, ok := strings.CutPrefix(p, "cu.")
		if !ok || short == "Bluetooth-Incoming-Port" || short == "BLTH" || short == "debug-console" || short == "wlan-debug" {
			continue
		}
		n := names[p]
		if n == "" {
			n = short
		}
		out = append(out, GPSPort{Port: p, Name: n})
	}
	return out
}

// splitArgs breaks options at spaces, except inside double quotes.
func splitArgs(s string) []string {
	var out []string
	var b strings.Builder
	quoted, any := false, false
	for _, c := range s {
		switch {
		case c == '"':
			quoted, any = !quoted, true
		case c == ' ' && !quoted:
			if any {
				out = append(out, b.String())
			}
			b.Reset()
			any = false
		default:
			b.WriteRune(c)
			any = true
		}
	}
	if any {
		out = append(out, b.String())
	}
	return out
}

// windowPID finds the browser copy that shows the launcher's own window.
func windowPID(ps, profile string) string {
	for _, l := range strings.Split(ps, "\n") {
		pid, args, _ := strings.Cut(strings.TrimSpace(l), " ")
		if strings.Contains(args, "--app=http://127.0.0.1:") && strings.Contains(args, "--user-data-dir="+profile+" ") && !strings.Contains(args, "--type=") {
			return pid
		}
	}
	return ""
}

// ownCopy puts a copy of the whole app in dir, unless the same one is there
// already, and gives the program inside it. It copies everything, because the
// program's signature also covers the files beside it. A copy that is still
// running keeps its old program, because the new one is swapped in and not
// written over it.
func ownCopy(dir, app, program string) (string, error) {
	to := filepath.Join(dir, "app")
	exe := filepath.Join(to, "Contents", "MacOS", program)
	want, err := appFiles(app)
	if err != nil {
		return "", err
	}
	if _, ok := want[filepath.Join("Contents", "MacOS", program)]; !ok {
		return "", errors.New("the app has no program in it")
	}
	if have, err := appFiles(to); err == nil && maps.EqualFunc(have, want, bytes.Equal) {
		return exe, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	next, err := os.MkdirTemp(dir, "next-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(next)
	for name, b := range want {
		f := filepath.Join(next, "app", name)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return "", err
		}
		mode := os.FileMode(0o644)
		if filepath.Dir(name) == filepath.Join("Contents", "MacOS") {
			mode = 0o755
		}
		if err := os.WriteFile(f, b, mode); err != nil {
			return "", err
		}
	}
	if err := os.Rename(to, filepath.Join(next, "old")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	os.Remove(filepath.Join(dir, "LetsPlayRadio")) // from the first test versions
	return exe, os.Rename(filepath.Join(next, "app"), to)
}

// appFiles reads every file of an app, by its path inside the app.
func appFiles(app string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(app, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !d.Type().IsRegular() {
			return errors.New("unexpected file in the app: " + d.Name())
		}
		name, err := filepath.Rel(app, p)
		if err == nil {
			files[name], err = os.ReadFile(p)
		}
		return err
	})
	return files, err
}
