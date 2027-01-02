package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The Linux wording has to keep up with the pages.
func TestLinuxPages(t *testing.T) {
	for name, list := range linuxPages {
		b, err := webFiles.ReadFile("web/" + name)
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range list {
			if !strings.Contains(string(b), x[0]) {
				t.Errorf("%s no longer has: %s", name, x[0])
			}
		}
	}
	comment := regexp.MustCompile(`(?m)^\s*//.*$| // .*$`)
	left := regexp.MustCompile(`(?i).{0,50}(windows\b|\bCOM ?(port|number|\d)|device manager|start button|start menu|winget|winlink express, choose).{0,40}`)
	files, _ := fs.Glob(webFiles, "web/*.*")
	for _, f := range files {
		if e := filepath.Ext(f); e != ".js" && e != ".html" {
			continue
		}
		b, _ := webFiles.ReadFile(f)
		out := comment.ReplaceAllString(linuxPage(filepath.Base(f), string(b)), "")
		for _, l := range left.FindAllString(out, -1) {
			if !strings.Contains(l, "made for Windows only") {
				t.Errorf("%s still says: %s", f, l)
			}
		}
	}
	for _, f := range []string{"forms.go", "updates.go"} {
		b, _ := os.ReadFile(f)
		if s := string(b); linuxSay(s) == s {
			t.Errorf("no message in %s is reworded any more", f)
		}
	}
}

func TestLinuxCommand(t *testing.T) {
	for in, want := range map[string][]string{
		`fldigi`:                         {"fldigi", "a b"},
		`tqsl %F`:                        {"tqsl", "a b"},
		`"/opt/My App/x" --file=%% %u z`: {"/opt/My App/x", "--file=%", "a b", "z"},
		`sh -c "echo \"hi\" \$X" %i`:     {"sh", "-c", `echo "hi" $X`, "a b"},
	} {
		if got := (menuEntry{exec: in}).command([]string{"a b"}); !reflect.DeepEqual(got, want) {
			t.Errorf("%s gave %q", in, got)
		}
	}
	for in, want := range map[string]string{
		"/usr/bin/Flrig --x": "flrig",
		"env A=b /x/wsjtx":   "wsjtx",
		"/usr/bin/flatpak run --branch=stable --command=sdrpp org.sdrpp.sdrpp": "sdrpp",
		"flatpak run org.x": "",
	} {
		if got := runsAs(strings.Fields(in)); got != want {
			t.Errorf("%s runs as %q", in, got)
		}
	}
}

func TestLinuxPrograms(t *testing.T) {
	dir := t.TempDir()
	put := func(name, text string, mode os.FileMode) {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(text), mode)
	}
	entry := func(name, exec, more string) string {
		return "[Desktop Entry]\nType=Application\nName=" + name + "\nName[de]=Anders\nExec=" + exec + "\n" + more + "\n[Desktop Action x]\nName=Other\nExec=other\n"
	}
	put("home/fldigi.desktop", entry("Fldigi", "/mine/fldigi", ""), 0o644)
	put("sys/fldigi.desktop", entry("Fldigi", "fldigi", ""), 0o644)
	put("sys/flrig.desktop", entry("Flrig", "flrig", "NoDisplay=true"), 0o644)
	put("sys/tqsl.desktop", entry("TrustedQSL", "tqsl %F", ""), 0o644)
	put("sys/cat.desktop", entry("WRL CAT Control", "x", ""), 0o644)
	put("sys/link.desktop", "[Desktop Entry]\nType=Link\nName=flamp\nURL=x\n", 0o644)
	put("bin/pat-winlink", "x", 0o755)
	put("bin/gpredict", "x", 0o644) // not a program
	put("down/WRLDesktop-v0.2.0-Linux.AppImage", "x", 0o644)
	put("down/wsjtx-3.0.0.AppImage", "x", 0o644)
	put("down/wsjtx-3.0.1.AppImage", "x", 0o644)
	apps := menuApps([]string{filepath.Join(dir, "home"), filepath.Join(dir, "sys"), filepath.Join(dir, "none")})
	for i := range apps {
		apps[i].rank = 2
	}
	more := plainFiles(apps, []string{filepath.Join(dir, "bin")})
	for i := range more {
		more[i].rank = 2
	}
	apps = append(append(apps, more...), appImages([]string{filepath.Join(dir, "down")})...)
	got := map[string]string{}
	for _, k := range linuxCatalogue {
		if p := k.find(apps, nil); p != "" {
			got[k.id], _ = filepath.Rel(dir, p)
		}
	}
	want := map[string]string{"fldigi": "home/fldigi.desktop", "tqsl": "sys/tqsl.desktop", "pat": "bin/pat-winlink", "wrl": "down/WRLDesktop-v0.2.0-Linux.AppImage", "wsjtx": "down/wsjtx-3.0.1.AppImage"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("found %v", got)
	}
	if x := linuxExe(filepath.Join(dir, "home/fldigi.desktop")); x != "fldigi" {
		t.Errorf("fldigi runs as %q", x)
	}

	seen := map[string]bool{}
	for _, k := range linuxCatalogue {
		if seen[k.id] || k.url == "" && !k.extra {
			t.Errorf("%s is listed wrongly", k.id)
		}
		seen[k.id] = true
	}
	admin, _ := os.ReadFile("linux/admin")
	for id, s := range linuxSources {
		if !seen[id] || s.silent {
			t.Errorf("%s has a source that does not fit", id)
		}
		if s.wingetID != "" && !regexp.MustCompile(`(?m)^  [^#]*\b`+s.wingetID+`\b.*\) ;;$`).Match(admin) {
			t.Errorf("linux/admin does not allow %s", s.wingetID)
		}
	}
	for id := range linuxFiles {
		if !seen[id] {
			t.Errorf("%s is not listed", id)
		}
	}
}

func TestLinuxPackages(t *testing.T) {
	for in, want := range map[string]string{"1:4.2.10+ds-1build1": "4.2.10", "2.7.0~rc3+repack-1": "2.7.0", "1:20240224-1ubuntu0.1": "20240224", "3.0.1": "3.0.1"} {
		if got := debVersion(in); got != want {
			t.Errorf("%s gave %s", in, got)
		}
	}
	all := parsePolicy("fldigi:\n  Installed: 4.2.03-1\n  Candidate: 4.2.10-1\n  Version table:\n     4.2.10-1 500\n        500 http://x y\nflrig:\n  Installed: (none)\n  Candidate: 2.0.05-1\nflmsg:\n  Installed: 4.0.23-1\n  Candidate: 4.0.23-2\nflamp:\n  Installed: 1-1\n  Candidate: 1-1\n")
	want := []wingetRow{{"fldigi", "fldigi", "4.2.03", "4.2.10"}, {"flmsg", "flmsg", "4.0.23-1", "4.0.23-2"}}
	if got := aptUpgrades(all); !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	fix := offerFixedFlrig([]aptPackage{{"flrig", brokenFlrig, brokenFlrig}, {"fldigi", brokenFlrig, brokenFlrig}})
	if got := aptUpgrades(fix); !reflect.DeepEqual(got, []wingetRow{{"flrig", "flrig", brokenFlrig, fixedFlrig}}) {
		t.Errorf("the repaired flrig: %v", got)
	}
	if got := offerFixedFlrig([]aptPackage{{"flrig", fixedFlrig, "2.0.05-1build2"}}); got[0].candidate != "2.0.05-1build2" {
		t.Errorf("Ubuntu's own repair is not taken: %v", got)
	}
	for _, f := range []string{"linux/admin", "linux/flrig.sh", "linux/build.sh"} {
		if b, _ := os.ReadFile(f); !strings.Contains(string(b), brokenFlrig) {
			t.Errorf("%s has another flrig version", f)
		}
	}
	for in, want := range map[string]string{"/wsjtx-3.0.1/wsjtx-3.0.1-linux-x86_64.deb": "3.0.1", "/wsjtx-3.0.0/wsjtx_3.0.0_amd64.deb": "3.0.0", "/x/wsjtx-3.1.0-rc1-linux-x86_64.deb": "", "/x/wsjtx-3.0.1-win64.exe": ""} {
		got := ""
		if m := linuxInstaller.FindStringSubmatch(in); m != nil {
			got = m[1]
		}
		if got != want {
			t.Errorf("%s gave %q", in, got)
		}
	}
}

func TestLinuxPorts(t *testing.T) {
	dir := t.TempDir()
	usb := filepath.Join(dir, "usb1", "1-2")
	os.MkdirAll(filepath.Join(usb, "1-2:1.0", "ttyUSB0"), 0o755)
	os.WriteFile(filepath.Join(usb, "product"), []byte("u-blox 7\n"), 0o644)
	os.MkdirAll(filepath.Join(dir, "tty", "ttyUSB0"), 0o755)
	os.Symlink(filepath.Join(usb, "1-2:1.0", "ttyUSB0"), filepath.Join(dir, "tty", "ttyUSB0", "device"))
	got := usbPorts(filepath.Join(dir, "tty"), []string{"/dev/ttyUSB0", "/dev/ttyACM1"})
	if want := []GPSPort{{"ttyUSB0", "u-blox 7"}, {"ttyACM1", "ttyACM1"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

// WebKit needs SIGUSR1 for itself. The window froze on Mint when it took it.
func TestLinuxWindowSignal(t *testing.T) {
	for f, want := range map[string]string{"linux/window.py": "signal.SIGUSR2, front", "os_linux.go": "syscall.SIGUSR2"} {
		b, err := os.ReadFile(f)
		if s := string(b); err != nil || !strings.Contains(s, want) || strings.Contains(s, "signal.SIGUSR1") || strings.Contains(s, "syscall.SIGUSR1") {
			t.Errorf("%s uses another signal to bring the window to the front", f)
		}
	}
}

// The script that runs as administrator must refuse everything else.
func TestLinuxAdmin(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("no shell here")
	}
	for _, a := range [][]string{{}, {"install"}, {"install", "bash"}, {"install", "fldigi", "x"}, {"install", "-o"}, {"ports", "root"}, {"ports"}, {"sh"}} {
		c := exec.Command("sh", append([]string{"linux/admin"}, a...)...)
		c.Env = []string{"PKEXEC_UID=0"}
		c.Run()
		if c.ProcessState == nil || c.ProcessState.ExitCode() != 2 {
			t.Errorf("%q was not refused: %v", a, c.ProcessState)
		}
	}
}

// flmsg uses Pat's usual address, so the launcher looks for Pat and not just for an answer.
func TestLinuxPat(t *testing.T) {
	serve := func(title string) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "<html><title>"+title+"</title>") }))
		t.Cleanup(s.Close)
		return s
	}
	form, pat := serve("flmsg form").URL+"/", serve("Pat - Mailbox").URL+"/"
	if got := findPat([]string{form, pat}); got != pat {
		t.Errorf("found Pat at %q", got)
	}
	if got := findPat([]string{form}); got != "" {
		t.Errorf("took another program for Pat: %q", got)
	}
	gone := httptest.NewServer(nil)
	free := gone.URL + "/"
	gone.Close()
	if got := freePage([]string{form, free}); got != free {
		t.Errorf("free address %q", got)
	}
}

// On Linux the launcher tells about a new version, and downloads nothing.
func TestLinuxNews(t *testing.T) {
	latest := "9.0.0"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/latest-linux.json" {
			t.Errorf("asked for %s", r.URL.Path)
		}
		io.WriteString(w, `{"version":"`+latest+`","file":"lets-play-radio_amd64.deb"}`)
	}))
	defer srv.Close()
	defer func(o string) { selfBase, selfUpdates, newsFile = o, true, "" }(selfBase)
	selfBase, selfUpdates, newsFile = srv.URL+"/", false, "latest-linux.json"
	s, _ := newTest(t)
	if err := s.self.check(); err != nil || s.self.view()["out"] != "9.0.0" || s.self.view()["ready"] != "" {
		t.Errorf("%v %v", err, s.self.view())
	}
	latest = version
	if s.self.check(); s.self.view()["out"] != "" {
		t.Errorf("told about the version that is running: %v", s.self.view())
	}
}

// The download, its notice and the website have to name the same version.
func TestLinuxRelease(t *testing.T) {
	read := func(f string) string { b, _ := os.ReadFile(f); return string(b) }
	v := strings.TrimSpace(read("linux/version"))
	var m manifest
	if err := json.Unmarshal([]byte(read("latest-linux.json")), &m); err != nil || m.Version != v || m.File != "lets-play-radio_amd64.deb" {
		t.Errorf("latest-linux.json: %v %+v, linux/version is %s", err, m, v)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256([]byte(read(m.File)))); got != m.SHA256 {
		t.Errorf("%s has the checksum %s", m.File, got)
	}
	if !strings.Contains(read("docs/index.html"), "Download version "+v+" for Linux") {
		t.Error("docs/index.html has another Linux version")
	}
}
