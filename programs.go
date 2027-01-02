package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// known is a program the launcher looks for by itself.
type known struct {
	id, name, desc, group string
	shortcut              string         // pattern for the Start menu name
	globs                 []string       // under each Program Files style folder
	exe                   string         // process name, to tell if it is running
	files                 *regexp.Regexp // file names, when they vary
	url                   string         // where to get it
	kits                  []string
	extra                 bool // shown only when it is on this PC
}

// isExe reports whether a lower-case file name is this program.
func (k known) isExe(file string) bool {
	if k.exe != "" {
		return file == k.exe
	}
	return k.files != nil && k.files.MatchString(file)
}

// Order matters: a kit starts its programs in this order, and rig control has
// to be up before the programs that talk to it.
var catalogue = []known{
	{id: "flrig", name: "flrig", desc: "Rig control", group: "Fldigi suite", shortcut: `^flrig\b`, globs: []string{`flrig*\flrig.exe`}, exe: "flrig.exe", url: "https://sourceforge.net/projects/fldigi/files/flrig/", kits: []string{"RACES", "POTA"}},
	{id: "fldigi", name: "fldigi", desc: "Digital modes: PSK, RTTY, Olivia, MFSK", group: "Fldigi suite", shortcut: `^fldigi\b`, globs: []string{`fldigi*\fldigi.exe`}, exe: "fldigi.exe", url: "https://sourceforge.net/projects/fldigi/files/fldigi/", kits: []string{"RACES", "POTA"}},
	{id: "flmsg", name: "flmsg", desc: "ICS and radiogram message forms", group: "Fldigi suite", shortcut: `^flmsg\b`, globs: []string{`flmsg*\flmsg.exe`}, exe: "flmsg.exe", url: "https://sourceforge.net/projects/fldigi/files/flmsg/", kits: []string{"RACES"}},
	{id: "flamp", name: "flamp", desc: "Sends files to many stations at once", group: "Fldigi suite", shortcut: `^flamp\b`, globs: []string{`flamp*\flamp.exe`}, exe: "flamp.exe", url: "https://sourceforge.net/projects/fldigi/files/flamp/", kits: []string{"RACES"}},
	{id: "flwrap", name: "flwrap", desc: "Wraps files with a checksum", group: "Fldigi suite", shortcut: `^flwrap\b`, globs: []string{`flwrap*\flwrap.exe`}, exe: "flwrap.exe", url: "https://sourceforge.net/projects/fldigi/files/flwrap/"},
	{id: "flnet", name: "flnet", desc: "Net control check-in list", group: "Fldigi suite", shortcut: `^flnet\b`, globs: []string{`flnet*\flnet.exe`}, exe: "flnet.exe", url: "https://sourceforge.net/projects/fldigi/files/flnet/"},
	{id: "fllog", name: "fllog", desc: "Logbook shared with fldigi", group: "Fldigi suite", shortcut: `^fllog\b`, globs: []string{`fllog*\fllog.exe`}, exe: "fllog.exe", url: "https://sourceforge.net/projects/fldigi/files/fllog/"},
	{id: "flarq", name: "flarq", desc: "Error-free file transfer", group: "Fldigi suite", shortcut: `^flarq\b`, globs: []string{`fldigi*\flarq.exe`}, exe: "flarq.exe", url: "https://sourceforge.net/projects/fldigi/files/fldigi/"},

	{id: "wrl", name: "World Radio League Desktop", desc: "Logbook, works offline and syncs later", group: "Logging", shortcut: `^(wrl ?(desktop)?|world radio league)\b`, globs: []string{`WRL*\WRL*.exe`, `World Radio League*\World Radio League*.exe`}, files: regexp.MustCompile(`^(wrl|world[ _-]?radio[ _-]?league)[^/]*\.exe$`), url: "https://app.worldradioleague.com/integration", kits: []string{"POTA", "SOTA"}},
	{id: "potacat", name: "POTACAT", desc: "POTA spots that tune your radio. Needs 64-bit Windows", group: "Logging", shortcut: `^potacat\b`, globs: []string{`POTACAT\POTACAT.exe`}, files: regexp.MustCompile(`^potacat(-portable-[\d.]+)?\.exe$`), url: "https://github.com/Waffleslop/POTACAT/releases/latest"},
	{id: "tqsl", name: "TQSL", desc: "Signs and uploads your log to Logbook of the World", group: "Logging", shortcut: `^(tqsl|trusted ?qsl)\b`, globs: []string{`TrustedQSL\tqsl.exe`}, exe: "tqsl.exe", url: "https://www.arrl.org/tqsl-download"},
	{id: "gridtracker", name: "GridTracker 2", desc: "Live map of FT8 and JS8 stations", group: "Logging", shortcut: `^gridtracker`, globs: []string{`GridTracker2\GridTracker2.exe`}, exe: "gridtracker2.exe", url: "https://gridtracker.org/"},

	{id: "winlink", name: "Winlink Express", desc: "Radio email for emergency traffic", group: "Messaging and digital", shortcut: `^(winlink express|rms express)\b`, globs: []string{`..\RMS Express\RMS Express.exe`}, exe: "rms express.exe", url: "https://winlink.org/WinlinkExpress", kits: []string{"RACES"}},
	{id: "varahf", name: "VARA HF", desc: "HF modem for Winlink and VarAC", group: "Messaging and digital", shortcut: `^vara( hf)?$`, globs: []string{`..\VARA\VARA.exe`}, exe: "vara.exe", url: "https://rosmodem.wordpress.com/"},
	{id: "varafm", name: "VARA FM", desc: "VHF and UHF modem for Winlink", group: "Messaging and digital", shortcut: `^vara ?fm$`, globs: []string{`..\VARA FM\VARAFM.exe`}, exe: "varafm.exe", url: "https://rosmodem.wordpress.com/"},
	{id: "varac", name: "VarAC", desc: "Keyboard chat over VARA", group: "Messaging and digital", shortcut: `^varac\b`, globs: []string{`..\VarAC\VarAC.exe`}, exe: "varac.exe", url: "https://www.varac-hamradio.com/"},
	{id: "wsjtx", name: "WSJT-X", desc: "FT8, FT4 and other weak-signal modes", group: "Messaging and digital", shortcut: `^wsjt-?x\b`, globs: []string{`wsjtx*\bin\wsjtx.exe`, `..\WSJT*\wsjtx*\bin\wsjtx.exe`}, exe: "wsjtx.exe", url: "https://wsjt.sourceforge.io/wsjtx.html"},
	{id: "js8call", name: "JS8Call", desc: "Weak-signal keyboard messaging", group: "Messaging and digital", shortcut: `^js8call\b`, globs: []string{`js8call*\bin\js8call.exe`}, exe: "js8call.exe", url: "https://js8call.com/"},

	{id: "graywolf", name: "Graywolf", desc: "APRS station, digipeater and iGate. Needs 64-bit Windows", group: "Messaging and digital", shortcut: `^graywolf$`, exe: "graywolf.exe", url: "https://github.com/chrissnell/graywolf/releases/latest"},

	{id: "chirp", name: "CHIRP", desc: "Programs handheld and mobile radios", group: "Radio setup", shortcut: `^chirp\b`, globs: []string{`CHIRP*\chirp*.exe`}, files: regexp.MustCompile(`^chirp(wx?)?\.exe$`), url: "https://chirpmyradio.com/projects/chirp/wiki/Download"},

	{id: "gpredict", name: "Gpredict", desc: "Tracks satellites and the space station. Its Windows version is from 2019", group: "Receivers", shortcut: `^gpredict\b`, globs: []string{`gpredict*\gpredict.exe`}, exe: "gpredict.exe", url: "https://sourceforge.net/projects/gpredict/files/Gpredict/2.3.37/"},

	// Shown only when they are on this PC.
	{id: "hamrs", name: "HAMRS", desc: "Portable logging for POTA", group: "Logging", shortcut: `^hamrs\b`, exe: "hamrs.exe", extra: true},
	{id: "hrd", name: "Ham Radio Deluxe", desc: "Rig control and logbook", group: "Logging", shortcut: `^(ham radio deluxe|hrd (rig|logbook))`, exe: "hamradiodeluxe.exe", extra: true},
	{id: "log4om", name: "Log4OM", desc: "Logbook", group: "Logging", shortcut: `^log4om`, exe: "log4om2.exe", extra: true},
	{id: "aclog", name: "N3FJP Amateur Contact Log", desc: "Logbook", group: "Logging", shortcut: `^(n3fjp|amateur contact log|ac ?log)\b`, exe: "aclog.exe", extra: true},
	{id: "n1mm", name: "N1MM Logger+", desc: "Contest and Field Day logging", group: "Logging", shortcut: `^n1mm`, exe: "n1mmlogger.net.exe", extra: true},
	{id: "jtalert", name: "JTAlert", desc: "Alerts for WSJT-X", group: "Logging", shortcut: `^jtalert`, exe: "jtalertv2.exe", extra: true},
	{id: "jtdx", name: "JTDX", desc: "FT8 and FT4", group: "Messaging and digital", shortcut: `^jtdx`, exe: "jtdx.exe", extra: true},
	{id: "mshv", name: "MSHV", desc: "FT8 and meteor scatter", group: "Messaging and digital", shortcut: `^mshv`, exe: "mshv.exe", extra: true},
	{id: "mmsstv", name: "MMSSTV", desc: "Slow-scan TV pictures", group: "Messaging and digital", shortcut: `^mmsstv`, exe: "mmsstv.exe", extra: true},
	{id: "mmtty", name: "MMTTY", desc: "RTTY", group: "Messaging and digital", shortcut: `^mmtty`, exe: "mmtty.exe", extra: true},
	{id: "soundmodem", name: "UZ7HO SoundModem", desc: "Packet radio sound modem", group: "Messaging and digital", shortcut: `^(uz7ho )?sound ?modem`, exe: "soundmodem.exe", extra: true},
	{id: "direwolf", name: "Dire Wolf", desc: "Packet and APRS modem", group: "Messaging and digital", shortcut: `^dire ?wolf`, exe: "direwolf.exe", extra: true},
	{id: "pinpoint", name: "PinPoint APRS", desc: "APRS map and messages", group: "Messaging and digital", shortcut: `^pinpoint aprs`, exe: "pinpointaprs.exe", extra: true},
	{id: "aprsis32", name: "APRSIS32", desc: "APRS map and messages", group: "Messaging and digital", shortcut: `^aprsis32`, exe: "aprsis32.exe", extra: true},
	{id: "echolink", name: "EchoLink", desc: "Repeaters over the internet", group: "Messaging and digital", shortcut: `^echolink`, exe: "echolink.exe", extra: true},
	{id: "sdrsharp", name: "SDR#", desc: "Software radio receiver", group: "Receivers", shortcut: `^(sdr#|sdrsharp)`, exe: "sdrsharp.exe", extra: true},
	{id: "sdrpp", name: "SDR++", desc: "Software radio receiver", group: "Receivers", shortcut: `^sdr ?(\+\+|pp)`, exe: "sdrpp.exe", extra: true},
	{id: "sdrconsole", name: "SDR Console", desc: "Software radio receiver", group: "Receivers", shortcut: `^sdr[- ]?console`, exe: "sdr console.exe", extra: true},
	{id: "sdruno", name: "SDRuno", desc: "Receiver for SDRplay", group: "Receivers", shortcut: `^sdruno`, exe: "sdruno.exe", extra: true},
	{id: "hdsdr", name: "HDSDR", desc: "Software radio receiver", group: "Receivers", shortcut: `^hdsdr`, exe: "hdsdr.exe", extra: true},
	{id: "omnirig", name: "Omni-Rig", desc: "Rig control shared by several programs", group: "Radio setup", shortcut: `^omni-?rig`, exe: "omnirig.exe", extra: true},
	{id: "bkttimesync", name: "BktTimeSync", desc: "Sets the PC clock from GPS or the internet", group: "Radio setup", shortcut: `^bkttimesync`, exe: "bkttimesync.exe", extra: true},
	{id: "nettime", name: "NetTime", desc: "Keeps the PC clock right", group: "Radio setup", shortcut: `^nettime`, exe: "nettime.exe", extra: true},
}

var junk = regexp.MustCompile(`(?i)uninstall|remove|help|manual|readme|release notes|web ?site|license|user.?guide|documentation|cat[ _-]?control`)

type Shortcut struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type Program struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Group   string   `json:"group"`
	URL     string   `json:"url"`
	Path    string   `json:"path"`
	Args    string   `json:"args"`
	Dir     string   `json:"dir"`
	Kits    []string `json:"kits"`
	Hidden  bool     `json:"hidden"`
	Custom  bool     `json:"custom"`
	Chosen  bool     `json:"chosen"` // the user picked the path
	Found   bool     `json:"found"`
	Running bool     `json:"running"`
	Install bool     `json:"install"` // the launcher can install it
	exe     string
}

// scanShortcuts lists programs in the Start menu and on the desktop.
func scanShortcuts() []Shortcut {
	var out []Shortcut
	seen := map[string]bool{}
	for _, root := range shortcutDirs() {
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			if d.IsDir() || (ext != ".lnk" && ext != ".appref-ms") {
				return nil
			}
			name := strings.TrimSuffix(d.Name(), filepath.Ext(p))
			if k := strings.ToLower(name); !junk.MatchString(name) && !seen[k] {
				seen[k] = true
				out = append(out, Shortcut{name, p})
			}
			return nil
		})
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// find picks how to start a program: a name Windows lists it under first, then
// a program file in the usual places, then one found elsewhere on the drives.
func (k known) find(apps []App, roots []string) string {
	re := regexp.MustCompile("(?i)" + k.shortcut)
	for rank := 0; rank <= 3; rank++ {
		var hits []App
		for _, a := range apps {
			if a.rank == rank && re.MatchString(a.Name) {
				hits = append(hits, a)
			}
		}
		if rank == 3 {
			for _, r := range roots {
				for _, g := range k.globs {
					m, _ := filepath.Glob(filepath.Join(r, filepath.FromSlash(strings.ReplaceAll(g, `\`, "/"))))
					for _, p := range m {
						if !junk.MatchString(filepath.Base(p)) {
							hits = append(hits, App{Name: p, Path: p})
						}
					}
				}
			}
		}
		if len(hits) > 0 {
			// Several versions side by side: take the newest.
			sort.SliceStable(hits, func(i, j int) bool { return versionLess(hits[i].Name, hits[j].Name) })
			return hits[len(hits)-1].Path
		}
	}
	return ""
}

var digits = regexp.MustCompile(`\d+`)

func versionLess(a, b string) bool {
	x, y := digits.FindAllString(a, -1), digits.FindAllString(b, -1)
	for i := 0; i < len(x) && i < len(y); i++ {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m < n
		}
	}
	return len(x) < len(y)
}

func listPrograms(edits []ProgramEdit, apps []App) []Program {
	roots, running := programRoots(), runningExes()
	byID := map[string]ProgramEdit{}
	for _, e := range edits {
		byID[e.ID] = e
	}
	var out []Program
	for _, k := range catalogue {
		p := Program{ID: k.id, Name: k.name, Desc: k.desc, Group: k.group, URL: k.url, Kits: k.kits, Install: sources[k.id].installs(), exe: k.exe}
		if e, ok := byID[k.id]; ok {
			p.Path, p.Args, p.Dir, p.Kits, p.Hidden = e.Path, e.Args, e.Dir, e.Kits, e.Hidden
			p.Chosen = e.Path != ""
		}
		if p.Path == "" {
			p.Path = k.find(apps, roots)
		}
		if k.extra && p.Path == "" {
			continue
		}
		out = append(out, p)
	}
	for _, e := range edits {
		if e.Custom {
			out = append(out, Program{ID: e.ID, Name: e.Name, Group: "My programs", Path: e.Path, Args: e.Args, Dir: e.Dir, Kits: e.Kits, Hidden: e.Hidden, Custom: true, Chosen: true})
		}
	}
	for i := range out {
		p := &out[i]
		if p.Kits == nil {
			p.Kits = []string{}
		}
		if p.Path != "" {
			p.Found = canOpen(p.Path)
		}
		if p.exe == "" {
			p.exe = exeOf(p.Path)
		}
		p.Running = p.exe != "" && running[p.exe] || running[strings.ToLower(p.Path)] // a Mac lists whole paths
	}
	return out
}

// exeOf tells what will be running once a path is opened, where that is known.
var exeOf = func(path string) string {
	if strings.EqualFold(filepath.Ext(path), ".exe") {
		return strings.ToLower(filepath.Base(path))
	}
	return ""
}

func canOpen(path string) bool {
	if strings.HasPrefix(path, storePrefix) {
		return true // Windows keeps these out of reach of a file check
	}
	_, err := os.Stat(path)
	return err == nil
}
