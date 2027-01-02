package main

import (
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The Linux version's own list of programs, and what it reads from menu files
// and system tools. Nothing here is specific to a build, so it is tested
// everywhere. (A file named *_linux.go would only be built on Linux.)

const sfFldigi = "https://sourceforge.net/projects/fldigi/files/"

// exe is only set where the menu entry does not say what will be running.
var linuxCatalogue = []known{
	{id: "flrig", name: "flrig", desc: "Rig control", group: "Fldigi suite", shortcut: `^flrig\b`, url: sfFldigi + "flrig/", kits: []string{"RACES", "POTA"}},
	{id: "fldigi", name: "fldigi", desc: "Digital modes: PSK, RTTY, Olivia, MFSK", group: "Fldigi suite", shortcut: `^fldigi\b`, url: sfFldigi + "fldigi/", kits: []string{"RACES", "POTA"}},
	{id: "flmsg", name: "flmsg", desc: "ICS and radiogram message forms", group: "Fldigi suite", shortcut: `^flmsg\b`, url: sfFldigi + "flmsg/", kits: []string{"RACES"}},
	{id: "flamp", name: "flamp", desc: "Sends files to many stations at once", group: "Fldigi suite", shortcut: `^flamp\b`, url: sfFldigi + "flamp/", kits: []string{"RACES"}},
	{id: "flwrap", name: "flwrap", desc: "Wraps files with a checksum", group: "Fldigi suite", shortcut: `^flwrap\b`, url: sfFldigi + "flwrap/"},

	{id: "wrl", name: "World Radio League Desktop", desc: "Logbook, works offline and syncs later", group: "Logging", shortcut: `^(wrl[-_ ]?desktop|wrl$|world[-_ ]?radio[-_ ]?league)`, url: "https://app.worldradioleague.com/integration", kits: []string{"POTA"}},
	{id: "tqsl", name: "TQSL", desc: "Signs and uploads your log to Logbook of the World", group: "Logging", shortcut: `^(tqsl|trusted ?qsl)\b`, url: "https://www.arrl.org/tqsl-download"},
	{id: "gridtracker", name: "GridTracker 2", desc: "Live map of FT8 and JS8 stations", group: "Logging", shortcut: `^gridtracker`, url: "https://gridtracker.org/index.php/downloads/install-from-repo"},

	{id: "pat", name: "Pat", desc: "Winlink radio email. It opens in your web browser", group: "Messaging and digital", shortcut: `^pat( winlink)?$`, url: "https://getpat.io/", kits: []string{"RACES"}},
	{id: "wsjtx", name: "WSJT-X", desc: "FT8, FT4 and other weak-signal modes", group: "Messaging and digital", shortcut: `^wsjt-?x\b`, url: "https://wsjt.sourceforge.io/wsjtx.html"},
	{id: "js8call", name: "JS8Call", desc: "Weak-signal keyboard messaging", group: "Messaging and digital", shortcut: `^js8 ?call`, url: "https://js8call.com/"},

	{id: "chirp", name: "CHIRP", desc: "Programs handheld and mobile radios", group: "Radio setup", shortcut: `^chirp\b`, url: "https://chirpmyradio.com/projects/chirp/wiki/ChirpOnLinux"},
	{id: "gpredict", name: "Gpredict", desc: "Tracks satellites and the space station", group: "Receivers", shortcut: `^gpredict\b`, url: "https://oz9aec.dk/gpredict/"},

	// Shown only when they are on this PC.
	{id: "flarq", name: "flarq", desc: "Error-free file transfer", group: "Fldigi suite", shortcut: `^flarq\b`, extra: true},
	{id: "flnet", name: "flnet", desc: "Net control check-in list", group: "Fldigi suite", shortcut: `^flnet\b`, extra: true},
	{id: "fllog", name: "fllog", desc: "Logbook shared with fldigi", group: "Fldigi suite", shortcut: `^fllog\b`, extra: true},
	{id: "potacat", name: "POTACAT", desc: "POTA spots that tune your radio", group: "Logging", shortcut: `^potacat\b`, extra: true},
	{id: "hamrs", name: "HAMRS", desc: "Portable logging for POTA", group: "Logging", shortcut: `^hamrs\b`, extra: true},
	{id: "cqrlog", name: "CQRLOG", desc: "Logbook and rig control", group: "Logging", shortcut: `^cqrlog\b`, extra: true},
	{id: "klog", name: "KLog", desc: "Logbook", group: "Logging", shortcut: `^klog\b`, extra: true},
	{id: "qlog", name: "QLog", desc: "Logbook", group: "Logging", shortcut: `^qlog\b`, extra: true},
	{id: "jtdx", name: "JTDX", desc: "FT8 and FT4", group: "Messaging and digital", shortcut: `^jtdx`, extra: true},
	{id: "mshv", name: "MSHV", desc: "FT8 and meteor scatter", group: "Messaging and digital", shortcut: `^mshv`, extra: true},
	{id: "qsstv", name: "QSSTV", desc: "Slow-scan TV pictures", group: "Messaging and digital", shortcut: `^qsstv`, extra: true},
	{id: "direwolf", name: "Dire Wolf", desc: "Packet and APRS modem", group: "Messaging and digital", shortcut: `^dire ?wolf`, exe: "direwolf", extra: true},
	{id: "graywolf", name: "Graywolf", desc: "APRS station, digipeater and iGate", group: "Messaging and digital", shortcut: `^graywolf$`, extra: true},
	{id: "xastir", name: "Xastir", desc: "APRS map and messages", group: "Messaging and digital", shortcut: `^xastir`, extra: true},
	{id: "sdrpp", name: "SDR++", desc: "Software radio receiver", group: "Receivers", shortcut: `^sdr ?(\+\+|pp)`, extra: true},
	{id: "gqrx", name: "Gqrx", desc: "Software radio receiver", group: "Receivers", shortcut: `^gqrx`, extra: true},
}

// linuxFiles are programs that may have no menu entry, by the names of their
// program files.
var linuxFiles = map[string][]string{
	"pat":      {"pat-winlink", "pat"}, // Debian and Ubuntu use the first name
	"gpredict": {"gpredict"},
	"xastir":   {"xastir"},
	"wsjtx":    {"wsjtx"},
	"chirp":    {"chirp", "chirpw"},
}

// The package names are the same on Debian, Ubuntu and Mint. WSJT-X is left to
// its makers, because Ubuntu 24.04 and 26.04 both carry a release candidate.
var linuxSources = map[string]source{
	"flrig":       {wingetID: "flrig"},
	"fldigi":      {wingetID: "fldigi"},
	"flmsg":       {wingetID: "flmsg"},
	"flamp":       {wingetID: "flamp"},
	"flwrap":      {wingetID: "flwrap"},
	"tqsl":        {wingetID: "trustedqsl"},
	"pat":         {wingetID: "pat"},
	"js8call":     {wingetID: "js8call"},
	"chirp":       {wingetID: "chirp"},
	"gpredict":    {wingetID: "gpredict"},
	"wsjtx":       {sf: "wsjt", sfPath: "/"},
	"gridtracker": {gitlab: "gridtracker.org/gridtracker2"},
}

var linuxInstaller = regexp.MustCompile(`/wsjtx[-_](\d+(?:\.\d+)+)[-_](?:linux-x86_64|amd64)\.deb$`)

// menuEntry is what the launcher uses of a .desktop file.
type menuEntry struct {
	name, exec, dir  string
	terminal, hidden bool
}

func readMenuEntry(path string) (menuEntry, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return menuEntry{}, false
	}
	return parseMenuEntry(string(b))
}

func parseMenuEntry(s string) (menuEntry, bool) {
	var e menuEntry
	ours, program := false, false
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			ours = l == "[Desktop Entry]"
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ours || !ok || strings.HasPrefix(l, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.TrimSpace(k) {
		case "Type":
			program = v == "Application"
		case "Name":
			e.name = v
		case "Exec":
			e.exec = strings.ReplaceAll(v, `\\`, `\`)
		case "Path":
			e.dir = v
		case "Terminal":
			e.terminal = v == "true"
		case "NoDisplay", "Hidden":
			e.hidden = e.hidden || v == "true"
		}
	}
	return e, program && e.name != "" && e.exec != ""
}

// command turns an Exec line into a program and its options. files go where
// the line has a place for them, or else at the end.
func (e menuEntry) command(files []string) []string {
	var out []string
	var b strings.Builder
	quoted, escaped, any, placed := false, false, false, false
	end := func() {
		w := b.String()
		b.Reset()
		if !any {
			return
		}
		any = false
		switch w {
		case "%f", "%F", "%u", "%U":
			out, placed = append(out, files...), true
			return
		case "%i", "%c", "%k", "%d", "%D", "%n", "%N", "%v", "%m":
			return
		}
		out = append(out, strings.ReplaceAll(w, "%%", "%"))
	}
	for _, c := range e.exec {
		switch {
		case escaped:
			b.WriteRune(c)
			escaped = false
		case c == '\\' && quoted:
			escaped = true
		case c == '"':
			quoted, any = !quoted, true
		case (c == ' ' || c == '\t') && !quoted:
			end()
		default:
			b.WriteRune(c)
			any = true
		}
	}
	end()
	if !placed {
		out = append(out, files...)
	}
	return out
}

// runsAs is the file name of the program that a command starts.
func runsAs(cmd []string) string {
	for i, w := range cmd {
		base := filepath.Base(w)
		if i == 0 && base == "env" || strings.Contains(w, "=") && !strings.HasPrefix(w, "-") {
			continue
		}
		if base == "flatpak" {
			for _, o := range cmd[i:] {
				if v, ok := strings.CutPrefix(o, "--command="); ok {
					return strings.ToLower(filepath.Base(v))
				}
			}
			return ""
		}
		return strings.ToLower(base)
	}
	return ""
}

// linuxExe tells what will be running once a path is opened.
func linuxExe(path string) string {
	if strings.HasSuffix(path, ".desktop") {
		e, _ := readMenuEntry(path)
		return runsAs(e.command(nil))
	}
	return strings.ToLower(filepath.Base(path))
}

// menuApps lists the programs in the folders that hold menu entries. An entry
// in an earlier folder replaces one with the same file name in a later one.
func menuApps(dirs []string) []App {
	var out []App
	seen := map[string]bool{}
	for _, d := range dirs {
		all, _ := filepath.Glob(filepath.Join(d, "*.desktop"))
		for _, p := range all {
			if seen[filepath.Base(p)] {
				continue
			}
			seen[filepath.Base(p)] = true
			if e, ok := readMenuEntry(p); ok && !e.hidden && filepath.Base(p) != "lets-play-radio.desktop" {
				out = append(out, App{Name: e.name, Path: p, Source: "Applications menu"})
			}
		}
	}
	return out
}

// plainFiles finds the programs that are installed without a menu entry.
func plainFiles(apps []App, dirs []string) []App {
	var out []App
	for _, k := range linuxCatalogue {
		if slices.ContainsFunc(apps, func(a App) bool { return k.matches(a.Name) }) {
			continue
		}
	files:
		for _, f := range linuxFiles[k.id] {
			for _, d := range dirs {
				p := filepath.Join(d, f)
				if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() && st.Mode()&0o111 != 0 {
					out = append(out, App{Name: k.name, Path: p, Source: "Program file"})
					break files
				}
			}
		}
	}
	return out
}

// appImages lists programs that come as one file, in the places people keep them.
func appImages(dirs []string) []App {
	var out []App
	for _, d := range dirs {
		all, _ := os.ReadDir(d)
		for _, f := range all {
			if n := f.Name(); strings.EqualFold(filepath.Ext(n), ".AppImage") && !f.IsDir() {
				out = append(out, App{Name: n[:len(n)-9], Path: filepath.Join(d, n), Source: "AppImage", rank: 3})
			}
		}
	}
	return out
}

// debVersion takes the program's own version out of a package's version, such
// as 4.2.10 out of 1:4.2.10+ds-1build1.
func debVersion(v string) string {
	if _, rest, ok := strings.Cut(v, ":"); ok {
		v = rest
	}
	if i := strings.IndexAny(v, "-+~"); i >= 0 {
		v = v[:i]
	}
	return v
}

type aptPackage struct{ name, installed, candidate string }

// parsePolicy reads the answer of: apt-cache policy name name
func parsePolicy(s string) []aptPackage {
	var out []aptPackage
	for _, l := range strings.Split(s, "\n") {
		if l != "" && l[0] != ' ' && strings.HasSuffix(l, ":") {
			out = append(out, aptPackage{name: strings.TrimSuffix(l, ":")})
			continue
		}
		k, v, _ := strings.Cut(strings.TrimSpace(l), ": ")
		if len(out) == 0 || v == "(none)" {
			continue
		}
		switch p := &out[len(out)-1]; k {
		case "Installed":
			p.installed = v
		case "Candidate":
			p.candidate = v
		}
	}
	return out
}

// The flrig of Ubuntu 26.04 and Linux Mint 27 crashes at the start. The
// launcher's package brings a repaired build of it, made by linux/flrig.sh,
// and linux/admin installs that one for as long as Ubuntu offers the broken one.
const (
	brokenFlrig = "2.0.05-1build1"
	fixedFlrig  = "2.0.05-1build1+lpr1"
)

func offerFixedFlrig(all []aptPackage) []aptPackage {
	for i := range all {
		if p := &all[i]; p.name == "flrig" && p.candidate == brokenFlrig {
			p.candidate = fixedFlrig
		}
	}
	return all
}

// aptUpgrades lists the ham programs for which the system has a newer package.
func aptUpgrades(all []aptPackage) []wingetRow {
	var out []wingetRow
	for _, p := range all {
		if p.installed == "" || p.candidate == "" || p.installed == p.candidate {
			continue
		}
		have, next := debVersion(p.installed), debVersion(p.candidate)
		if have == next { // only the packaging changed
			have, next = p.installed, p.candidate
		}
		for _, k := range linuxCatalogue {
			if linuxSources[k.id].wingetID == p.name {
				out = append(out, wingetRow{Name: k.name, ID: p.name, Version: have, Available: next})
			}
		}
	}
	return out
}

// findPat gives the first of the addresses where Pat shows its page, or "".
func findPat(pages []string) string {
	c := &http.Client{Timeout: time.Second}
	for _, p := range pages {
		r, err := c.Get(p)
		if err != nil {
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		r.Body.Close()
		if strings.Contains(string(b), "<title>Pat") {
			return p
		}
	}
	return ""
}

// freePage gives the first of the addresses that no program uses, or "".
func freePage(pages []string) string {
	for _, p := range pages {
		if l, err := net.Listen("tcp", strings.TrimSuffix(strings.TrimPrefix(p, "http://"), "/")); err == nil {
			l.Close()
			return p
		}
	}
	return ""
}

// usbPorts makes the list to choose a GPS from. The name of the device is in
// the USB device's folder, a few levels above the port's.
func usbPorts(sys string, names []string) []GPSPort {
	out := []GPSPort{}
	for _, n := range names {
		n = filepath.Base(n)
		name := n
		if d, err := filepath.EvalSymlinks(filepath.Join(sys, n, "device")); err == nil {
			for range 4 {
				if b, err := os.ReadFile(filepath.Join(d, "product")); err == nil && strings.TrimSpace(string(b)) != "" {
					name = strings.TrimSpace(string(b))
					break
				}
				d = filepath.Dir(d)
			}
		}
		out = append(out, GPSPort{Port: n, Name: name})
	}
	return out
}
