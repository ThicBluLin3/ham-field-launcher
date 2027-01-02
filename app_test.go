package main

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func newTest(t *testing.T) (*server, func(method, path, body string) (int, string)) {
	st, err := openStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := &server{store: st, token: "secret", host: "127.0.0.1:1", static: http.NotFoundHandler(), feeds: newFeeds(st.dir), scan: newScan(st.dir), parks: &parkBook{dir: filepath.Join(st.dir, "parks")}}
	s.up = newUpdater(st.dir, s.feeds, s.programs, s.autoUpdates)
	s.self = newSelfUpdater(st.dir, "", s.feeds, s.selfUpdates)
	h := s.handler()
	return s, func(method, path, body string) (int, string) {
		r := httptest.NewRequest(method, "http://127.0.0.1:1"+path, strings.NewReader(body))
		r.AddCookie(&http.Cookie{Name: "hfl", Value: "secret"})
		r.Header.Set("X-HFL", "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
}

func TestGuard(t *testing.T) {
	s, _ := newTest(t)
	try := func(method, url, cookie, header string) int {
		r := httptest.NewRequest(method, url, strings.NewReader("{}"))
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: "hfl", Value: cookie})
		}
		if header != "" {
			r.Header.Set("X-HFL", header)
		}
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		return w.Code
	}
	for _, c := range []struct {
		m, u, c, h string
		want       int
	}{
		{"GET", "http://127.0.0.1:1/api/state", "", "", 403},
		{"GET", "http://127.0.0.1:1/api/state", "wrong", "", 403},
		{"GET", "http://evil.example/api/state", "secret", "", 403},
		{"POST", "http://127.0.0.1:1/api/launch", "secret", "", 403},
		{"POST", "http://127.0.0.1:1/api/launch?t=secret", "", "1", 403},
		{"GET", "http://127.0.0.1:1/api/state", "secret", "", 200},
		{"POST", "http://127.0.0.1:1/api/ping", "secret", "1", 200},
	} {
		if got := try(c.m, c.u, c.c, c.h); got != c.want {
			t.Errorf("%s %s: got %d, want %d", c.m, c.u, got, c.want)
		}
	}
}

func TestDropSOTA(t *testing.T) {
	dir := t.TempDir()
	old := []string{"Summit reference and activation zone checked", "b", "c", "d", "e", "f", "g", "h", "Alert posted on SOTAwatch", "j"}
	mine := append(slices.Clone(old), "My own line")
	b, _ := json.Marshal(Config{Checklists: []Checklist{{Name: "POTA", Items: []string{"a"}}, {Name: "SOTA", Items: old}, {Name: "SOTA", Items: mine}}})
	os.WriteFile(filepath.Join(dir, "settings.json"), b, 0o644)
	os.WriteFile(filepath.Join(dir, "contacts.json"), []byte(`{"program":"SOTA","myRef":"W0C/FR-001","entries":[{"id":"1","call":"N0ABC","program":"SOTA"}]}`), 0o644)
	s, err := openStore(dir)
	if err != nil || len(s.Conf.Checklists) != 2 || len(s.Conf.Checklists[1].Items) != 11 || s.QSOs.Program != "" || s.QSOs.MyRef != "" || len(s.QSOs.Entries) != 1 {
		t.Errorf("%+v %+v %v", s.Conf.Checklists, s.QSOs, err)
	}
}

func TestContactsAndADIF(t *testing.T) {
	s, call := newTest(t)
	if code, b := call("POST", "/api/qso", `{"do":"save","entry":{"call":"w1aw","freq":"14.285","mode":"SSB"}}`); code != 400 || !strings.Contains(b, "callsign") {
		t.Fatalf("logged with no station call: %d %s", code, b)
	}
	call("POST", "/api/settings", `{"callsign":"k0tst","grid":"DM79mr","lat":39.7,"lon":-104.9}`)
	call("POST", "/api/qso", `{"do":"head","head":{"program":"POTA","myRef":"us-0005"}}`)
	call("POST", "/api/qso", `{"do":"save","entry":{"call":"w1aw","freq":"14.0755","mode":"FT4","sent":"-10","rcvd":"-05","theirRef":"us-1234","notes":"café"}}`)
	call("POST", "/api/qso", `{"do":"head","head":{"program":"SOTA","myRef":"W0C/FR-001"}}`)
	call("POST", "/api/qso", `{"do":"save","entry":{"call":"n0abc","freq":"146.52","mode":"FM","sent":"59","rcvd":"59"}}`)
	if code, _ := call("POST", "/api/qso", `{"do":"save","entry":{"call":"n0abc","freq":"13.5","mode":"FM"}}`); code != 400 {
		t.Error("accepted a frequency outside the bands")
	}
	_, a := call("GET", "/export/contacts.adi?ref=US-0005&day="+time.Now().UTC().Format("2006-01-02"), "")
	for _, want := range []string{"<STATION_CALLSIGN:5>K0TST", "<CALL:4>W1AW", "<BAND:3>20M", "<MODE:4>MFSK", "<SUBMODE:3>FT4", "<MY_SIG:4>POTA", "<MY_SIG_INFO:7>US-0005", "<SIG_INFO:7>US-1234", "<COMMENT:4>caf?"} {
		if !strings.Contains(a, want) {
			t.Errorf("POTA file lacks %s\n%s", want, a)
		}
	}
	if strings.Contains(a, "N0ABC") {
		t.Error("POTA file holds the SOTA contact")
	}
	_, b := call("GET", "/export/contacts.adi?ref=W0C%2FFR-001", "")
	if !strings.Contains(b, "<MY_SOTA_REF:10>W0C/FR-001") || !strings.Contains(b, "<BAND:2>2M") {
		t.Error(b)
	}
	// Saved to disk, and still there after a restart.
	again, err := openStore(s.store.dir)
	if err != nil || len(again.QSOs.Entries) != 2 {
		t.Fatalf("after restart: %v, %d contacts", err, len(again.QSOs.Entries))
	}
	// A power cut that ruins the file falls back to the copy before it.
	os.WriteFile(filepath.Join(s.store.dir, "contacts.json"), []byte("{\"entr"), 0o644)
	again, err = openStore(s.store.dir)
	if err != nil || len(again.QSOs.Entries) != 1 {
		t.Fatalf("after damage: %v, %d contacts", err, len(again.QSOs.Entries))
	}
}

func TestNetLog(t *testing.T) {
	s, call := newTest(t)
	call("POST", "/api/net", `{"do":"head","head":{"incident":"Flood <drill>","utc":true}}`)
	call("POST", "/api/net", `{"do":"save","entry":{"from":"k0abc","to":"net","text":"=1+1","time":"2026-12-25T10:00:00Z"}}`)
	_, b := call("POST", "/api/net", `{"do":"save","entry":{"from":"k0xyz","to":"net","text":"earlier","time":"2026-12-25T09:30:00Z"}}`)
	if strings.Index(b, "K0XYZ") > strings.Index(b, "K0ABC") {
		t.Error("entries are not in time order")
	}
	_, c := call("GET", "/export/ics309.csv", "")
	if !strings.Contains(c, "2026-12-25,09:30,K0XYZ") || !strings.Contains(c, "'=1+1") {
		t.Error(c)
	}
	_, h := call("GET", "/export/ics309.html", "")
	if !strings.Contains(h, "Flood &lt;drill&gt;") || !strings.Contains(h, "12/25 09:30") {
		t.Error(h)
	}
	_, b = call("POST", "/api/net", `{"do":"new"}`)
	old, _ := filepath.Glob(filepath.Join(s.store.dir, "old logs", "net log*.json"))
	if len(old) != 1 || strings.Contains(b, "K0ABC") {
		t.Errorf("new log: %v %s", old, b)
	}
}

func TestFindPrograms(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"flrig-1.4.7/flrig.exe", "flrig-2.0.08/flrig.exe", "flrig-2.0.08/uninstall.exe", "../RMS Express/RMS Express.exe"} {
		p := filepath.Join(root, "pf", f)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, nil, 0o644)
	}
	get := func(id string, sc ...string) string {
		var l []App
		for _, s := range sc {
			l = append(l, App{Name: s, Path: s + ".lnk"})
		}
		for _, k := range catalogue {
			if k.id == id {
				return k.find(l, []string{filepath.Join(root, "pf")})
			}
		}
		return "?"
	}
	for _, c := range []struct{ got, want string }{
		{get("flrig"), "flrig-2.0.08/flrig.exe"}, {get("winlink"), "RMS Express/RMS Express.exe"}, {get("fldigi"), ""},
		{get("fldigi", "Fldigi-4.2.09", "Fldigi-4.2.10", "flarq"), "Fldigi-4.2.10.lnk"}, {get("wrl", "World Radio League"), "World Radio League.lnk"}, {get("wrl", "WRLDesktop"), "WRLDesktop.lnk"},
		{get("varahf", "VARA", "VARA FM"), "VARA.lnk"}, {get("varafm", "VARA", "VARA FM"), "VARA FM.lnk"}, {get("wsjtx", "wsjtx"), "wsjtx.lnk"},
	} {
		if !strings.HasSuffix(filepath.ToSlash(c.got), c.want) || c.want == "" && c.got != "" {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
	if !junk.MatchString("Uninstall flrig") || !junk.MatchString("WRL CAT Control") || !junk.MatchString("wrl-cat-control.exe") {
		t.Error("junk shortcuts are not skipped")
	}
}

func TestFeedOffline(t *testing.T) {
	f := newFeeds(t.TempDir())
	good := func() (any, error) { return "sunny", nil }
	bad := func() (any, error) { return nil, &net.DNSError{Err: "no such host"} }
	if x := f.get("w", "a", 0, good); x.Error != "" || string(x.Data) != `"sunny"` {
		t.Fatalf("%+v", x)
	}
	if x := f.get("w", "a", 0, bad); x.Error != "no internet connection" || string(x.Data) != `"sunny"` {
		t.Errorf("offline should keep the saved copy: %+v", x)
	}
	if x := f.get("w", "b", time.Hour, bad); x.Data != nil {
		t.Errorf("showed another place's weather: %+v", x)
	}
	if plainError(statusError{"x", 503}) == "" || plainError(errors.New("e")) != "e" {
		t.Error("plainError")
	}
	if coord(39.739249) != "39.7392" || coord(-104.99035) != "-104.9904" || coord(40) != "40" {
		t.Error(coord(39.739249), coord(-104.99035), coord(40))
	}
}

func TestClock(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	go func() {
		b := make([]byte, 48)
		_, a, _ := pc.ReadFrom(b)
		r := make([]byte, 48)
		r[0], r[1] = 0x24, 2
		copy(r[24:32], b[40:48])
		now := time.Now().Add(2500 * time.Millisecond)
		for _, o := range []int{32, 40} {
			binary.BigEndian.PutUint32(r[o:], uint32(now.Unix()+ntpEpoch))
			binary.BigEndian.PutUint32(r[o+4:], uint32(int64(now.Nanosecond())<<32/1e9))
		}
		pc.WriteTo(r, a)
	}()
	d, err := clockOffset([]string{pc.LocalAddr().String()})
	if err != nil || d < 2400*time.Millisecond || d > 2600*time.Millisecond {
		t.Errorf("offset %v, %v; want 2.5s", d, err)
	}
}

func TestSpaceFormat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "scales") {
			w.Write([]byte(`{"-1":{"R":{"Scale":"0"}},"0":{"DateStamp":"2026-12-24","R":{"Scale":"1","Text":"minor","MinorProb":null},"S":{"Scale":"0"},"G":{"Scale":null}}}`))
			return
		}
		w.Write([]byte(`[{"time_tag":"2026-12-24T00:00:00","Kp":3.33,"a_running":18,"station_count":8},{"time_tag":"2026-12-24T03:00:00","Kp":4,"a_running":27,"station_count":8}]`))
	}))
	defer srv.Close()
	defer func(o string) { swpcBase = o }(swpcBase)
	swpcBase = srv.URL
	v, err := newFeeds(t.TempDir()).space()
	b, _ := json.Marshal(v)
	if err != nil || !strings.Contains(string(b), `"r":"1","s":"0","g":"?","kp":4`) {
		t.Errorf("%s %v", b, err)
	}
}

func TestSearchFiles(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{"Radio/tools/flmsg.exe", "Radio/tools/flmsg-setup.exe", "Apps/WRL Desktop/WRL-Desktop.exe", "Apps/wrl_cat_control/wrl-cat-control.exe", "Windows/fldigi.exe", "a/b/c/d/e/flamp.exe", "Radio/flrig-1.0/flrig.exe", "Radio/flrig-2.0/flrig.exe", "Radio/other.exe"} {
		p := filepath.Join(root, filepath.FromSlash(f))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, nil, 0o644)
	}
	s := newScan(t.TempDir())
	s.apps = searchFiles([]scanRoot{{root, 4}}, time.Now().Add(time.Minute))
	got := map[string]string{}
	for _, p := range listPrograms(nil, s.all()) {
		if p.Path != "" {
			got[p.ID] = filepath.ToSlash(strings.TrimPrefix(p.Path, root))
		}
	}
	want := map[string]string{"flmsg": "/Radio/tools/flmsg.exe", "wrl": "/Apps/WRL Desktop/WRL-Desktop.exe", "flrig": "/Radio/flrig-2.0/flrig.exe"}
	if len(got) != len(want) {
		t.Errorf("got %v", got)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q, want %q", k, got[k], v)
		}
	}
}

func TestWindowsLists(t *testing.T) {
	a := appList([][2]string{{"World Radio League", "WRL.Desktop_8wekyb!App"}, {"Uninstall X", "x"}, {"Site", "https://x"}})
	if len(a) != 1 || a[0].Path != `shell:AppsFolder\WRL.Desktop_8wekyb!App` {
		t.Errorf("%+v", a)
	}
	for in, want := range map[string]string{`"C:\A b\app.exe",0`: `C:\A b\app.exe`, `C:\A\app.exe,-1`: `C:\A\app.exe`, `C:\A\app.exe`: `C:\A\app.exe`, `C:\A\unins000.exe`: "", `C:\A\x.ico`: "", ``: ""} {
		if got := exeFromIcon(in); got != want {
			t.Errorf("%s: got %q", in, got)
		}
	}
}

func TestOpenOnlyListed(t *testing.T) {
	_, call := newTest(t)
	if code, _ := call("POST", "/api/launch", `{"path":"C:\\\\Windows\\\\x.exe"}`); code != 400 {
		t.Error("started a file that is not in the list")
	}
}

func TestVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"2.0.13", "2.0.08", true}, {"2.0.08", "2.0.8", false}, {"3.0.1", "3.0.1.0", false}, {"3.0.1.0", "3.0.1", false}, {"4.2.13", "4.2.9", true}, {"4.1", "4.2.1", false}, {"1.0", "", true}, {"5.0", "4.9.9", true}} {
		if newer(c.a, c.b) != c.want {
			t.Errorf("newer(%s, %s) is not %v", c.a, c.b, c.want)
		}
	}
	k := catalogue[0]
	if v := installedVersion(k, Program{Path: `/x/flrig-2.0.08/flrig.exe`}, [][2]string{{"flrig 2.0.10", ""}, {"fldigi", "9.0"}}); v != "2.0.10" {
		t.Error(v)
	}
}

func TestWinget(t *testing.T) {
	out := "\r   - \r   \\ \r" + `Name                      Id                     Version   Verfügbar Quelle
-----------------------------------------------------------------------------
WSJT-X 2.7.0              JoeTaylor.WSJT-X       2.7.0     3.0.2     winget
Größe Tool                Foo.Bar                < 1.0     1.2       winget
2 Aktualisierungen verfügbar.

Name  Id  Version Available
-----------------------------
Pinned Pin.Me 1 2
`
	r := parseWinget(strings.ReplaceAll(out, "\n", "\r\n"))
	if len(r) != 2 || r[0] != (wingetRow{"WSJT-X 2.7.0", "JoeTaylor.WSJT-X", "2.7.0", "3.0.2"}) || r[1].Version != "1.0" {
		t.Errorf("%+v", r)
	}
	if parseWinget("No installed package found.\r\n") != nil {
		t.Error("made rows out of nothing")
	}
}

const feedXML = `<rss xmlns:media="http://search.yahoo.com/mrss/"><channel>` +
	`<item><title><![CDATA[/flrig/flrig-2.1.0-rc1_setup.exe]]></title><link>BASE/bad</link></item>` +
	`<item><title><![CDATA[/flrig/flrig-2.0.9_setup.exe]]></title><link>BASE/old</link></item>` +
	`<item><title><![CDATA[/flrig/flrig-2.0.13_setup.exe]]></title><link>BASE/file</link><media:content filesize="5"><media:hash algo="md5">HASH</media:hash></media:content></item></channel></rss>`

// The names are the ones on SourceForge on 2026-12-29. flrig 2.1.00 was the
// first of the fldigi programs with separate 32-bit and 64-bit installers.
func TestSourceForgeNames(t *testing.T) {
	for _, c := range []struct{ version, file, names string }{
		{"2.1.00", "/flrig/flrig-2.1.00_setup_32.exe", "/flrig/flrig-2.1.00_setup_64.exe /flrig/flrig-2.1.00_setup_32.exe /flrig/flrig-2.1.00.tar.gz /flrig/flrig-2.1.00.dmg"},
		{"2.1.00", "/flrig/flrig-2.1.00_setup_32.exe", "/flrig/flrig-2.0.13_setup.exe /flrig/flrig-2.1.00_setup_32.exe /flrig/flrig-2.1.00_setup_64.exe"},
		{"2.1.00", "", "/flrig/flrig-2.0.13_setup.exe /flrig/flrig-2.1.00_setup_64.exe"},
		{"4.2.13", "/fldigi/fldigi-4.2.13_setup.exe", "/fldigi/fldigi-4.2.13_setup.exe /fldigi/fldigi-4.2.13.tar.gz"},
		{"3.0.1", "", "/wsjtx-3.0.1/wsjtx-3.0.1-win64.exe /wsjtx-3.0.0/wsjtx-3.0.0-win32.exe /wsjtx-3.1.0-rc1/wsjtx-3.1.0-rc1-win32.exe"},
	} {
		x := `<rss xmlns:media="http://search.yahoo.com/mrss/"><channel>`
		for _, n := range strings.Fields(c.names) {
			x += "<item><title>" + n + "</title><link>" + n + `</link><media:content filesize="5"><media:hash algo="md5">` + n + `</media:hash></media:content></item>`
		}
		r, err := parseSourceForge([]byte(x + "</channel></rss>"))
		if err != nil || r.version != c.version || r.file != c.file || r.md5 != c.file {
			t.Errorf("%s: %+v %v", c.names, r, err)
		}
	}
}

func TestUpdateCheckAndDownload(t *testing.T) {
	hash, body := "5d41402abc4b2a76b9719d911017c592", "hello"
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/rss") {
			w.Write([]byte(strings.NewReplacer("BASE", srv.URL, "HASH", hash).Replace(feedXML)))
		} else if r.URL.Path == "/file" {
			w.Write([]byte(body))
		}
	}))
	defer srv.Close()
	defer func(o string) { sfBase = o }(sfBase)
	sfBase = srv.URL
	running := false
	list := func() []Program {
		return []Program{{ID: "flrig", Name: "flrig", Path: "/x/flrig-2.0.08/flrig.exe", Found: true, Running: running}, {ID: "chirp", Name: "CHIRP", Path: "/x/chirp.exe", Found: true}}
	}
	auto := true
	u := newUpdater(t.TempDir(), newFeeds(t.TempDir()), list, func() bool { return auto })
	if !u.due(time.Now()) {
		t.Error("a first check is due at once")
	}
	u.check()
	it := u.st.Items[0]
	if it.State != "update" || it.Latest != "2.0.13" || it.Installed != "2.0.08" || !it.Can || u.st.Items[1].State != "unknown" {
		t.Fatalf("%+v", u.st)
	}
	now := time.Now()
	if u.due(now.Add(13*24*time.Hour)) || !u.due(now.Add(15*24*time.Hour)) {
		t.Error("the check is not every 14 days")
	}
	running = true
	u.installAll()
	if u.waiting == "" || u.st.Items[0].State != "update" {
		t.Error("updated while a program was running")
	}
	if u.install("flrig") == nil {
		t.Error("updated a running program")
	}
	running = false
	body = "hellO" // same size, wrong content
	u.installAll()
	if x := u.st.Items[0]; x.State != "update" || !strings.Contains(x.Problem, "checksum") || x.Tried != "2.0.13" {
		t.Errorf("%+v", x)
	}
	if m, _ := filepath.Glob(filepath.Join(u.dir, "*")); len(m) != 0 {
		t.Error("kept a bad download", m)
	}
	body = "hello"
	u.installAll()
	if u.st.Items[0].State != "update" {
		t.Error("automatic mode tried the same version twice")
	}
	if err := u.install("flrig"); err != nil || u.st.Items[0].State != "current" || len(u.st.Notes) == 0 {
		t.Errorf("%v %+v", err, u.st)
	}
	srv.Close()
	u.st.Checked = time.Time{}
	u.check()
	if len(u.st.Errors) == 0 || !u.st.Checked.IsZero() {
		t.Error("a failed check counted as done")
	}
}

func TestUpdateMode(t *testing.T) {
	s, call := newTest(t)
	if s.autoUpdates() {
		t.Error("automatic without being asked")
	}
	call("POST", "/api/updates/mode", `{"mode":"auto"}`)
	call("POST", "/api/settings", `{"callsign":"k0tst"}`)
	again, _ := openStore(s.store.dir)
	if !s.autoUpdates() || again.Conf.Settings.Updates != "auto" {
		t.Error("the choice was lost")
	}
}

func TestSpotPlaces(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pota":
			w.Write([]byte(`[{"activator":"JK2CNV/2","spotter":"JK2CNV","frequency":"7074","mode":"FT8","comments":"QRT","spotTime":"2026-12-25T07:00:00","latitude":35.1,"longitude":137.2},
				{"activator":"W8LR","spotter":"N6TV-#","frequency":"14285","mode":"SSB","comments":"","spotTime":"2026-12-25T07:00:00","latitude":0,"longitude":0}]`))
		}
	}))
	defer srv.Close()
	defer func(o string) { potaURL = o }(potaURL)
	potaURL = srv.URL + "/pota"
	f := newFeeds(t.TempDir())
	v, err := f.pota()
	p := v.([]Spot)
	if err != nil || !p[0].Self || !p[0].Off || p[0].Lat == nil || p[1].Self || p[1].Off || p[1].Lat != nil {
		t.Errorf("%+v %v", p, err)
	}
}

func TestSelfUpdate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the program")
	}
	prog, sum := "#!/bin/sh\necho 99.1.0\n", ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest.json":
			json.NewEncoder(w).Encode(manifest{Version: "99.1.0", File: "x.exe.gz", SHA256: sum})
		case "/x.exe.gz":
			z := gzip.NewWriter(w)
			z.Write([]byte(prog))
			z.Close()
		}
	}))
	defer srv.Close()
	defer func(o string) { selfBase = o }(selfBase)
	selfBase = srv.URL + "/"
	exe := filepath.Join(t.TempDir(), "app.exe")
	os.WriteFile(exe, []byte("old"), 0o755)
	s := newSelfUpdater(t.TempDir(), exe, newFeeds(t.TempDir()), nil)
	hash := func(p string) string { h := sha256.Sum256([]byte(p)); return hex.EncodeToString(h[:]) }

	sum = hash("something else")
	if s.check() == nil || s.ready != nil || s.pending() {
		t.Error("accepted a download with the wrong checksum")
	}
	good := prog
	prog = "#!/bin/sh\nexit 1\n"
	sum = hash(prog)
	if s.check() == nil || s.pending() {
		t.Error("accepted a program that does not start")
	}
	prog, sum = good, hash(good)
	if err := s.check(); err != nil || s.ready == nil || !s.pending() {
		t.Fatal(err)
	}
	if err := s.apply(); err != nil {
		t.Fatal(err)
	}
	now, _ := os.ReadFile(exe)
	old, _ := os.ReadFile(exe + ".old")
	if string(now) != good || string(old) != "old" || s.pending() {
		t.Errorf("after the update: %q, %q", now, old)
	}
	if s.apply() == nil {
		t.Error("installed the same update twice")
	}
}

func TestRadar(t *testing.T) {
	hits, up := 0, true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up {
			w.WriteHeader(503)
		} else if strings.HasSuffix(r.URL.Path, "n0q_0.json") {
			w.Write([]byte(`{"meta":{"vcp":null,"product":"N0Q","site":"USCOMP","valid":"2026-12-25T09:05:00Z","radar_quorum":"144/147"}}`))
		} else if r.URL.Path == "/c/tile.py/1.0.0/ridge::USCOMP-N0Q-202612250905/5/8/12.png" {
			hits++
			w.Write([]byte("\x89PNG tile"))
		} else {
			w.Write([]byte("<html>"))
		}
	}))
	defer srv.Close()
	defer func(o string) { radarBase = o }(radarBase)
	radarBase = srv.URL
	s, call := newTest(t)
	os.MkdirAll(filepath.Join(s.feeds.dir, "radar", "202612250500"), 0o755)
	if _, b := call("GET", "/api/radar/info", ""); !strings.Contains(b, "2026-12-25T09:05:00Z") {
		t.Error(b)
	}
	get := func(p string) int { c, _ := call("GET", "/api/radar/tile/"+p, ""); return c }
	if get("202612250905/5/8/12") != 200 || get("202612250905/5/8/12") != 200 || hits != 1 {
		t.Errorf("tile was loaded %d times", hits)
	}
	for _, p := range []string{"202612250903/5/8/12", "202612250905/9/8/12", "202612250905/5/32/12", "202612250905/5/-1/12", "x/5/8/12"} {
		if get(p) != 400 {
			t.Errorf("accepted %s", p)
		}
	}
	if get("202612250905/5/9/12") != 502 {
		t.Error("kept a page that is not a picture")
	}
	up = false
	if get("202612250905/5/8/12") != 200 {
		t.Error("the saved picture is not used offline")
	}
	if _, b := call("GET", "/api/radar/saved", ""); strings.TrimSpace(b) != `["202612250905"]` {
		t.Errorf("saved: %s", b)
	}
}

// Restarting for a new launcher version must not wait for a check of the other
// programs, but must not cut an installer short.
func TestRestartDuringUpdates(t *testing.T) {
	dir := t.TempDir()
	f := newFeeds(dir)
	restarted := make(chan bool, 1)
	s := &server{token: "t", host: "h", static: http.NotFoundHandler(), feeds: f, self: newSelfUpdater(dir, filepath.Join(dir, "x.exe"), f, func() bool { return false }), up: newUpdater(dir, f, nil, nil)}
	s.restart = func() { restarted <- true }
	press := func() string {
		r := httptest.NewRequest("POST", "http://h/api/self/restart", strings.NewReader("{}"))
		r.Header.Set("X-HFL", "1")
		r.AddCookie(&http.Cookie{Name: "hfl", Value: "t"})
		w := httptest.NewRecorder()
		s.handler().ServeHTTP(w, r)
		return w.Body.String()
	}
	s.up.installing.Lock()
	if got := press(); !strings.Contains(got, "being updated") {
		t.Errorf("during an install: %s", got)
	}
	s.up.installing.Unlock()
	s.up.work.Lock() // a check is running
	if got := press(); !strings.Contains(got, "no new version") {
		t.Errorf("during a check: %s", got)
	}
	if !s.up.installing.TryLock() {
		t.Error("a failed restart left installs blocked")
	}
	if len(restarted) != 0 {
		t.Error("restarted with nothing to install")
	}
}

// A launcher that was moved while open must say so, and keep the download.
func TestUpdateAfterMove(t *testing.T) {
	dir := t.TempDir()
	s := newSelfUpdater(dir, filepath.Join(dir, "gone.exe"), newFeeds(dir), nil)
	os.MkdirAll(s.dir, 0o755)
	if err := saveJSON(s.record(), manifest{Version: "99.0.0"}); err != nil {
		t.Fatal(err)
	}
	if err := s.apply(); err == nil || !strings.Contains(err.Error(), "moved") {
		t.Errorf("got %v", err)
	}
	if !s.pending() {
		t.Error("the download was thrown away")
	}
}

// ulsZip makes a file in the form the FCC publishes.
func ulsZip(t testing.TB, files map[string]string) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for n, s := range files {
		w, err := z.Create(n)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(s))
	}
	z.Close()
	return b.Bytes()
}

func TestCallsigns(t *testing.T) {
	soon, gone, long := time.Now().AddDate(3, 0, 0).Format("01/02/2006"), time.Now().AddDate(0, -3, 0).Format("01/02/2006"), "01/02/2009"
	hd := func(id, call, status, service, ends string) string {
		return "HD|" + id + "|||" + call + "|" + status + "|" + service + "|05/06/2020|" + ends + "|||||\r\n"
	}
	en := func(id, call, org, first, last, city string) string {
		return "EN|" + id + "|||" + call + "|L|L001|" + org + "|" + first + "||" + last + "||||a@b.c|1 Secret St|" + city + "|CO|802021234|||||\r\n"
	}
	ham := ulsZip(t, map[string]string{
		"HD.dat": hd("1", "K0TST", "E", "HA", gone) + hd("2", "K0TST", "A", "HV", soon) + hd("3", "W0OLD", "E", "HA", long) + hd("4", "W0CAN", "C", "HA", soon) + hd("5", "W0CLB", "A", "HA", soon) + hd("6", "W0EXP", "E", "HA", gone) + "HD|broken\r\nrest of it|x\r\n",
		"EN.dat": en("1", "K0TST", "Before, A", "A", "Before", "Pueblo") + en("2", "K0TST", "Op, Test", "Test", "Op", "Denver") + en("5", "W0CLB", "Radio Club", "", "", "Ca\xf1on City") + en("6", "W0EXP", "", "Old", "Timer", "Limon"),
		"AM.dat": "AM|2|||K0TST|E|A|10||||||||||\r\nAM|5|||W0CLB||D|10|K0TST|||||||||Op, Test\r\n",
	})
	var many, who strings.Builder
	for i := range 3000 {
		many.WriteString(hd(strconv.Itoa(100+i), fmt.Sprintf("WRX%c%03d", 'A'+i%26, i/26), "A", "ZA", soon))
		who.WriteString(en(strconv.Itoa(100+i), "", "", "First"+strconv.Itoa(i), "Last", "Town"))
	}
	gmrs := ulsZip(t, map[string]string{"HD.dat": many.String(), "EN.dat": who.String()})
	online, stamp, sent := true, "Sun, 20 Dec 2026 14:31:24 GMT", 0
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/uls/l_amat.zip":
			w.Header().Set("Last-Modified", stamp)
			if r.Header.Get("If-Modified-Since") == stamp {
				w.WriteHeader(304)
				return
			}
			sent++
			w.Write(ham)
		case r.URL.Path == "/uls/l_gmrs.zip":
			w.Write(gmrs)
		case !online:
			w.WriteHeader(503)
		case r.URL.Path == "/W1NEW/json":
			io.WriteString(w, `{"status":"VALID","type":"PERSON","current":{"callsign":"W1NEW","operClass":"GENERAL"},"trustee":{"callsign":"","name":""},"name":"NEW HAM","address":{"line1":"1 Secret St","line2":"NEWINGTON, CT 06111","attn":""},"otherInfo":{"grantDate":"12/01/2026","expiryDate":"12/01/2036","ulsUrl":"http://wireless2.fcc.gov/x"}}`)
		default:
			io.WriteString(w, `{"status":"INVALID"}`)
		}
	}))
	defer src.Close()
	fccBase, callookURL = src.URL+"/uls/", src.URL+"/"
	dir := t.TempDir()
	c := newCallbook(dir, newFeeds(dir))
	find := func(q string) callAnswer {
		t.Helper()
		a, err := c.lookup(q)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return a
	}
	if a := find("WRXA001"); a.Need != "gmrs" || a.Exact {
		t.Errorf("GMRS without a list: %+v", a)
	}
	if a := find("w1new"); !a.Exact || a.Found[0].Class != "General" || a.Found[0].State != "CT" || a.Found[0].Page != "https://wireless2.fcc.gov/x" || a.Source != "callook" {
		t.Errorf("callook: %+v", a)
	}
	wait := func() {
		for range 500 {
			c.mu.Lock()
			busy := c.busy
			c.mu.Unlock()
			if busy == "" {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	for _, k := range []string{"ham", "gmrs"} {
		if err := c.start(k); err != nil {
			t.Fatal(err)
		}
		wait()
	}
	if c.problem != "" || c.lists["ham"].Count != 3 || c.lists["gmrs"].Count != 3000 {
		t.Fatalf("lists: %s %+v", c.problem, c.lists)
	}
	online = false
	if l := find("k0tst/p").Found[0]; !l.Active || l.Name != "Test Op" || l.Class != "Extra" || l.City != "Denver" || l.Zip != "80202" || !strings.HasSuffix(l.Page, "=2") {
		t.Errorf("K0TST: %+v", l)
	}
	if l := find("W0CLB").Found[0]; l.Name != "Radio Club" || l.City != "Cañon City" || l.Trustee != "Op, Test K0TST" {
		t.Errorf("club: %+v", l)
	}
	if l := find("W0EXP").Found[0]; l.Active {
		t.Errorf("expired: %+v", l)
	}
	for _, q := range []string{"W0OLD", "W0CAN", "WRXA999", "VE3ABC"} {
		if a := find(q); len(a.Found) != 0 {
			t.Errorf("%s: %+v", q, a)
		}
	}
	for i := range 3000 { // every place in the file, first and last included
		q := fmt.Sprintf("WRX%c%03d", 'A'+i%26, i/26)
		if a := find(q); !a.Exact || a.Found[0].Name != "First"+strconv.Itoa(i)+" Last" {
			t.Fatalf("%s: %+v", q, a)
		}
	}
	if a := find("WRXB"); len(a.Found) != maxMatches || !a.More || a.Found[0].Call != "WRXB000" {
		t.Errorf("part of a call: %+v", a)
	}
	if _, err := c.lookup("../x"); err == nil {
		t.Error("nonsense was looked up")
	}
	if b, _ := os.ReadFile(c.path("ham")); bytes.Contains(b, []byte("Secret")) {
		t.Error("a street address was saved")
	}
	if left, _ := filepath.Glob(filepath.Join(c.dir, "*.zip")); left != nil {
		t.Error("the download was left behind")
	}
	if n := newCallbook(dir, newFeeds(dir)); n.lists["gmrs"].Count != 3000 {
		t.Error("the lists were forgotten")
	}

	// The weekly update.
	now, week := time.Duration(0), callsEvery+time.Hour // ages of the saved list
	try := func(what string, old time.Duration, on, battery, metered bool, want int) {
		t.Helper()
		sent, c.retry = 0, time.Time{}
		if l, ok := c.lists["ham"]; ok {
			l.Date = time.Now().Add(-old)
			c.lists["ham"] = l
		}
		c.step(time.Now(), on, battery, metered)
		wait()
		if sent != want {
			t.Errorf("%s: %d downloads, want %d", what, sent, want)
		}
	}
	delete(c.lists, "gmrs")
	try("same file", week, true, false, false, 0)
	if c.news == "" || c.problem != "" {
		t.Errorf("same file: news %q, problem %q", c.news, c.problem)
	}
	stamp = "Sun, 27 Dec 2026 14:31:24 GMT"
	ham = ulsZip(t, map[string]string{"HD.dat": hd("7", "W0NXT", "A", "HA", soon) + hd("2", "K0TST", "A", "HV", soon), "EN.dat": en("7", "W0NXT", "", "Next", "Week", "Aspen"), "AM.dat": ""})
	try("not a week yet", now, true, false, false, 0)
	try("switched off", week, false, false, false, 0)
	try("on battery", week, true, true, false, 0)
	try("metered", week, true, false, true, 0)
	if !strings.Contains(c.waiting, "metered") {
		t.Errorf("waiting: %q", c.waiting)
	}
	good := ham
	ham = good[:len(good)/2]
	try("damaged file", week, true, false, false, 1)
	if a := find("W0CLB"); !a.Exact || c.problem == "" {
		t.Errorf("a damaged file replaced the list: %+v, %q", a, c.problem)
	}
	c.step(time.Now(), true, false, false) // right after a failure
	wait()
	if sent != 1 {
		t.Error("tried again at once")
	}
	ham = ulsZip(t, map[string]string{"HD.dat": hd("7", "W0NXT", "A", "HA", soon), "EN.dat": "", "AM.dat": ""})
	try("shrunken file", week, true, false, false, 1)
	if a := find("W0CLB"); !a.Exact {
		t.Error("a far shorter file replaced the list")
	}
	ham = good
	try("new file", week, true, false, false, 1)
	if a := find("W0NXT"); !a.Exact || a.Found[0].City != "Aspen" || c.lists["ham"].Stamp != stamp || c.problem != "" {
		t.Errorf("new list: %+v, %q", a, c.problem)
	}
	if a := find("W0CLB"); a.Exact {
		t.Error("the old list is still in use")
	}
	delete(c.lists, "ham")
	try("never downloaded", week, true, false, false, 0)
	os.WriteFile(filepath.Join(c.dir, "ham.zip"), nil, 0o644)
	os.WriteFile(c.path("ham")+".new", nil, 0o644)
	newCallbook(dir, newFeeds(dir))
	if f, _ := filepath.Glob(filepath.Join(c.dir, "ham*")); len(f) != 1 {
		t.Errorf("left on disk: %v", f)
	}
}

// Install puts a program on the PC only from a source that can be checked.
func TestInstallNew(t *testing.T) {
	dir, body := t.TempDir(), []byte("installer")
	sum := md5.Sum(body)
	good := true
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/rss") {
			fmt.Fprintf(w, `<rss xmlns:media="http://search.yahoo.com/mrss/"><channel><item><title>/flrig/flrig-2.0.13_setup.exe</title><link>http://%s/get/flrig.exe</link><media:content filesize="%d"><media:hash algo="md5">%x</media:hash></media:content></item></channel></rss>`, r.Host, len(body), sum)
		} else if good {
			w.Write(body)
		} else {
			io.WriteString(w, "tampered!")
		}
	}))
	defer src.Close()
	defer func(s string) { sfBase = s }(sfBase)
	sfBase = src.URL
	have := []Program{{ID: "fldigi", Found: true}}
	u := newUpdater(dir, newFeeds(dir), func() []Program { return have }, nil)
	for id, want := range map[string]string{"flrig": "", "fldigi": "already", "chirp": "cannot install", "nonsense": "cannot install"} {
		err := u.installNew(id)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s: %v", id, err)
		}
	}
	good = false
	if err := u.installNew("flrig"); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Errorf("tampered: %v", err)
	}
	u.work.Lock()
	if err := u.installNew("flrig"); err == nil || !strings.Contains(err.Error(), "Try again") {
		t.Errorf("while busy: %v", err)
	}
}

// Version 0.6.0 could add a club's file. What it added stays.
func TestAfterClubFiles(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"channels":[{"name":"Mine","freq":"146.52"},{"name":"Club repeater","freq":"147.030 +","club":"abcdef01"}],
"checklists":[{"name":"Club list","items":["a"],"done":[true],"club":"abcdef01"}],"myClub":{"id":"x"},
"clubs":[{"id":"abcdef01","name":"Test Club","by":"K0TST","setups":[{"radio":"ft891","box":"","set":[["MENU","1"]],"note":"n"}]},{"id":"abcdef02","name":"No radios","setups":null}]}`), 0o600)
	for range 2 { // once as it was, and once as saved again
		s, err := openStore(dir)
		if err != nil {
			t.Fatal(err)
		}
		c := s.Conf
		if len(c.Channels) != 2 || c.Channels[1].Name != "Club repeater" || len(c.Checklists) != 1 || !c.Checklists[0].Done[0] {
			t.Errorf("entries: %+v %+v", c.Channels, c.Checklists)
		}
		if len(c.RadioTips) != 1 || c.RadioTips[0].Name != "Test Club" || c.RadioTips[0].Setups[0].Set[0][1] != "1" {
			t.Errorf("tips: %+v", c.RadioTips)
		}
		if err := s.saveConf(); err != nil {
			t.Fatal(err)
		}
	}
}

// fldigi can open flamp by itself while a kit starts. A second copy is no help.
func TestKitLooksAgain(t *testing.T) {
	s, call := newTest(t)
	gap, look := kitGap, openedMeanwhile
	defer func() { kitGap, openedMeanwhile = gap, look }()
	kitGap = 0
	openedMeanwhile = func(_ *server, id string) bool { return id == "flamp" }
	for _, id := range []string{"fldigi", "flamp"} {
		f := filepath.Join(t.TempDir(), id+".exe")
		os.WriteFile(f, nil, 0o755)
		s.store.Conf.Programs = append(s.store.Conf.Programs, ProgramEdit{ID: id, Path: f, Kits: []string{"TEST"}})
	}
	_, b := call("POST", "/api/launch", `{"kit":"TEST"}`)
	if !strings.Contains(b, `"started":["fldigi"]`) || !strings.Contains(b, `"already":["flamp"]`) {
		t.Error(b)
	}
}
