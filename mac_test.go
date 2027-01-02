package main

import (
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// The Mac wording has to keep up with the pages.
func TestMacPages(t *testing.T) {
	for name, list := range macPages {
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
	left := regexp.MustCompile(`(?i).{0,50}(windows\b|\bCOM ?(port|number|\d)|device manager|start button|start menu|\bpc'|winget|winlink express, choose).{0,40}`)
	files, _ := fs.Glob(webFiles, "web/*.*")
	for _, f := range files {
		if e := filepath.Ext(f); e != ".js" && e != ".html" {
			continue
		}
		b, _ := webFiles.ReadFile(f)
		out := comment.ReplaceAllString(macPage(filepath.Base(f), string(b)), "")
		for _, l := range left.FindAllString(out, -1) {
			if !strings.Contains(l, "made for Windows only") {
				t.Errorf("%s still says: %s", f, l)
			}
		}
	}
	b, _ := webFiles.ReadFile("web/rigs.js")
	if s := macPage("rigs.js", string(b)); !strings.Contains(s, "PC KEYING") || strings.Contains(s, "\x00") {
		t.Error("a radio's own menu name was changed")
	}

	defer func(f func(string, string) string) { pageText = f }(pageText)
	static, _ := fs.Sub(webFiles, "web")
	for _, mac := range []bool{false, true} {
		if pageText = nil; mac {
			pageText = macPage
		}
		for path, want := range map[string]string{"/": "text/html; charset=utf-8", "/app.js": "text/javascript; charset=utf-8", "/app.css": "text/css; charset=utf-8", "/none.js": "text/plain; charset=utf-8"} {
			w := httptest.NewRecorder()
			pages(static).ServeHTTP(w, httptest.NewRequest("GET", path, nil))
			if got := w.Header().Get("Content-Type"); got != want && (mac || runtime.GOOS != "darwin") { // a Mac has its own list of types
				t.Errorf("mac %v, %s came as %s", mac, path, got)
			}
			if path == "/app.js" && strings.Contains(w.Body.String(), "Everything on this Mac") != mac {
				t.Errorf("mac %v: wrong wording", mac)
			}
		}
	}
}

func TestMacPrograms(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"fldigi-4.2.09.app", "fldigi-4.2.13.app", "flarq-4.3.9.app", "wsjtx.app", "WRLDesktop.app", "Ham/flrig-2.1.00.app", "Ham/deep/flmsg.app", "wsjtx.app/Contents/flamp.app", ".hidden.app"} {
		os.MkdirAll(filepath.Join(dir, p, "Contents"), 0o755)
	}
	apps := macApps([]string{dir, filepath.Join(dir, "none")})
	got := map[string]string{}
	for _, k := range macCatalogue {
		if p := k.find(apps, nil); p != "" {
			got[k.id], _ = filepath.Rel(dir, p)
		}
	}
	want := map[string]string{"fldigi": "fldigi-4.2.13.app", "flarq": "flarq-4.3.9.app", "wsjtx": "wsjtx.app", "wrl": "WRLDesktop.app", "flrig": filepath.Join("Ham", "flrig-2.1.00.app")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("found %v", got)
	}
	if v := installedVersion(macCatalogue[1], Program{Path: filepath.Join(dir, "fldigi-4.2.13.app")}, nil); v != "4.2.13" {
		t.Errorf("version %q", v)
	}
	run := appsIn("/sbin/launchd\n/Applications/fldigi-4.2.13.app/Contents/MacOS/fldigi\n/Applications/A B.app/Contents/Frameworks/x.app/Contents/MacOS/y\n")
	if !reflect.DeepEqual(run, map[string]bool{"/applications/fldigi-4.2.13.app": true, "/applications/a b.app": true}) {
		t.Errorf("running %v", run)
	}
	seen := map[string]bool{}
	for _, k := range macCatalogue {
		if seen[k.id] || k.url == "" && !k.extra || sources[k.id].silent && macSources[k.id].installs() {
			t.Errorf("%s is listed wrongly", k.id)
		}
		seen[k.id] = true
	}
	for id := range macSources {
		if !seen[id] {
			t.Errorf("%s has a source but is not listed", id)
		}
	}
}

func TestMacInstallerNames(t *testing.T) {
	for in, want := range map[string]string{"/fldigi/fldigi-4.2.13.dmg": "4.2.13", "/flnet/flnet-7.5.0_LI.dmg": "7.5.0", "/flamp/flamp-2.2.14_VN.dmg": "2.2.14", "/fldigi/flarq-4.3.9.dmg": "", "/flrig/flrig-2.1.00_setup_64.exe": "", "/flrig/flrig-2.1.0-rc1.dmg": ""} {
		got := ""
		if m := macInstaller.FindStringSubmatch(in); m != nil {
			got = m[1]
		}
		if got != want {
			t.Errorf("%s gave %q", in, got)
		}
	}
}

func TestMacPorts(t *testing.T) {
	tree := `+-o USB2 Hub@01100000  <class IOUSBHostDevice>
    "USB Product Name" = "USB2 Hub"
  +-o u-blox 7 - GPS/GNSS Receiver@01120000
      "USB Product Name" = "u-blox 7 - GPS/GNSS Receiver"
        "IODialinDevice" = "/dev/tty.usbmodem1101"
        "IOCalloutDevice" = "/dev/cu.usbmodem1101"
  +-o CP2102@01130000
      "USB Product Name" = "CP2102 USB to UART Bridge Controller"
        "IOCalloutDevice" = "/dev/cu.usbserial-0001"`
	got := macPorts([]string{"/dev/cu.Bluetooth-Incoming-Port", "/dev/cu.BLTH", "/dev/cu.usbmodem1101", "/dev/cu.usbserial-0001", "/dev/cu.other"}, usbNames(tree))
	want := []GPSPort{{"cu.usbmodem1101", "u-blox 7 - GPS/GNSS Receiver"}, {"cu.usbserial-0001", "CP2102 USB to UART Bridge Controller"}, {"cu.other", "other"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestMacWords(t *testing.T) {
	if got := splitArgs(` -a "b c"  --d="e f" ""`); !reflect.DeepEqual(got, []string{"-a", "b c", "--d=e f", ""}) {
		t.Errorf("%q", got)
	}
	if got := macSay("that program is no longer on this PC"); got != "that program is no longer on this Mac" {
		t.Error(got)
	}
	b, _ := os.ReadFile("forms.go")
	if !strings.Contains(string(b), "Choose one in Windows Settings, Default apps, or use") {
		t.Error("the mail message changed, so its Mac wording does not apply")
	}
}

func TestMacWindow(t *testing.T) {
	dir := "/Users/a/Library/Application Support/HamFieldLauncher/window"
	ps := "  90 /Applications/Google Chrome.app/Contents/MacOS/Google Chrome\n" +
		" 101 /Applications/Google Chrome.app/Contents/Frameworks/Helper --type=renderer --app=http://127.0.0.1:47311/ --user-data-dir=" + dir + " --x\n" +
		" 100 /Applications/Google Chrome.app/Contents/MacOS/Google Chrome --app=http://127.0.0.1:47311/?t=x --user-data-dir=" + dir + " --window-size=1240,820\n"
	if got := windowPID(ps, dir); got != "100" {
		t.Errorf("got %q", got)
	}
	if got := windowPID(ps, dir+"2"); got != "" {
		t.Errorf("got %q for another folder", got)
	}
}

func TestMacOwnCopy(t *testing.T) {
	dir, app := filepath.Join(t.TempDir(), "a", "program"), filepath.Join(t.TempDir(), "My App.app")
	exe, info := filepath.Join(app, "Contents", "MacOS", "x"), filepath.Join(app, "Contents", "Info.plist")
	os.MkdirAll(filepath.Dir(exe), 0o755)
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "LetsPlayRadio"), []byte("an older kind of copy"), 0o755)
	var old os.FileInfo
	for i, text := range []string{"one", "one", "two", "two"} {
		os.WriteFile(exe, []byte(text), 0o755)
		os.WriteFile(info, []byte{byte(i / 3)}, 0o644) // the last round changes only this file
		p, err := ownCopy(dir, app, "x")
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(p)
		st, _ := os.Stat(p)
		side, _ := os.ReadFile(filepath.Join(filepath.Dir(p), "..", "Info.plist"))
		if string(b) != text || st.Mode().Perm() != 0o755 || len(side) != 1 || side[0] != byte(i/3) {
			t.Errorf("%d: %q, %v, %v", i, b, st.Mode(), side)
		}
		if i > 0 && os.SameFile(old, st) != (i == 1) {
			t.Errorf("%d: the app was swapped at the wrong time", i)
		}
		old = st
	}
	if l, _ := os.ReadDir(dir); len(l) != 1 {
		t.Errorf("left %d files", len(l))
	}
	if _, err := ownCopy(dir, app, "none"); err == nil {
		t.Error("an app without its program gave no error")
	}
}
