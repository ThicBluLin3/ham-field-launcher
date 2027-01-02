package main

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
)

const checkEvery = 14 * 24 * time.Hour

var (
	sfBase     = "https://sourceforge.net"
	gitlabBase = "https://gitlab.com"
	githubBase = "https://api.github.com"
)

// source says where a program publishes its versions.
type source struct {
	sf       string // SourceForge project
	sfPath   string // folder in that project
	silent   bool   // its SourceForge installer can be run without questions
	gitlab   string
	github   string
	wingetID string
}

var sources = map[string]source{
	"flrig":       {sf: "fldigi", sfPath: "/flrig", silent: true},
	"fldigi":      {sf: "fldigi", sfPath: "/fldigi", silent: true},
	"flmsg":       {sf: "fldigi", sfPath: "/flmsg", silent: true},
	"flamp":       {sf: "fldigi", sfPath: "/flamp", silent: true},
	"flwrap":      {sf: "fldigi", sfPath: "/flwrap", silent: true},
	"flnet":       {sf: "fldigi", sfPath: "/flnet", silent: true},
	"fllog":       {sf: "fldigi", sfPath: "/fllog", silent: true},
	"wsjtx":       {sf: "wsjt", sfPath: "/", wingetID: "JoeTaylor.WSJT-X"},
	"winlink":     {wingetID: "Winlink.WinlinkExpress"},
	"gridtracker": {gitlab: "gridtracker.org/gridtracker2"},
	"tqsl":        {wingetID: "AmericanRadioRelayLeague.TrustedQSL"},
	"potacat":     {github: "Waffleslop/POTACAT"},
	"graywolf":    {github: "chrissnell/graywolf"},
	"js8call":     {github: "JS8Call-improved/JS8Call-improved"},
}

type UpdateItem struct {
	ID        string `json:"id"` // program id, or "winget:" and the package id
	Name      string `json:"name"`
	Installed string `json:"installed"`
	Latest    string `json:"latest"`
	State     string `json:"state"` // update, current, unknown
	Page      string `json:"page"`
	Ham       bool   `json:"ham"`
	Can       bool   `json:"can"` // the launcher can install it
	Winget    string `json:"winget,omitempty"`
	File      string `json:"file,omitempty"`
	MD5       string `json:"md5,omitempty"`
	Size      int64  `json:"size,omitempty"`
	Tried     string `json:"tried,omitempty"` // version that automatic mode already tried
	Problem   string `json:"problem,omitempty"`
}

type UpdateNote struct {
	Time time.Time `json:"time"`
	Text string    `json:"text"`
}

type updateState struct {
	Checked time.Time    `json:"checked"` // last check that reached every source
	Items   []UpdateItem `json:"items"`
	Errors  []string     `json:"errors"`
	Notes   []UpdateNote `json:"notes"`
}

type updater struct {
	mu         sync.Mutex
	work       sync.Mutex // one check or install at a time
	installing sync.Mutex // held while an installer runs, which must not be cut short
	st         updateState
	busy       string
	waiting    string    // why automatic mode is holding off
	retry      time.Time // after a check that failed
	path       string
	dir        string
	feeds      *feeds
	list       func() []Program
	auto       func() bool
}

func newUpdater(dir string, f *feeds, list func() []Program, auto func() bool) *updater {
	u := &updater{path: filepath.Join(dir, "updates.json"), dir: filepath.Join(dir, "downloads"), feeds: f, list: list, auto: auto}
	loadJSON(u.path, &u.st)
	return u
}

func (u *updater) due(now time.Time) bool {
	age := now.Sub(u.st.Checked)
	return (age >= checkEvery || age < 0) && now.After(u.retry)
}

// loop checks every two weeks while the launcher is open. When it was closed
// on the day, the check runs soon after the next start.
func (u *updater) loop() {
	time.Sleep(45 * time.Second) // let the search of the PC finish
	for {
		u.step()
		time.Sleep(10 * time.Minute)
	}
}

func (u *updater) step() {
	u.mu.Lock()
	due := u.due(time.Now())
	u.mu.Unlock()
	if due {
		u.check()
	}
	if u.auto() {
		u.installAll()
	}
}

func (u *updater) setBusy(s string) { u.mu.Lock(); u.busy = s; u.mu.Unlock() }

func (u *updater) view() any {
	u.mu.Lock()
	defer u.mu.Unlock()
	next := u.st.Checked.Add(checkEvery)
	b, _ := json.Marshal(map[string]any{"checked": u.st.Checked, "next": next, "items": orEmpty(u.st.Items), "errors": orEmpty(u.st.Errors), "notes": orEmpty(u.st.Notes), "busy": u.busy, "waiting": u.waiting})
	return json.RawMessage(b)
}

func (u *updater) check() {
	u.work.Lock()
	defer u.work.Unlock()
	u.setBusy("Checking for updates")
	defer u.setBusy("")

	var items []UpdateItem
	var errs []string
	fail := func(what string, err error) {
		log.Printf("update check, %s: %v", what, err)
		errs = append(errs, what+": "+say(plainError(err)))
	}
	wg, err := wingetUpgrades()
	if err != nil {
		fail("Windows' package list", err)
	}
	usedWinget := map[string]bool{}
	reg := registryVersions()
	for _, p := range u.list() {
		if !p.Found || p.Custom || p.ID == "flarq" { // flarq comes with fldigi
			continue
		}
		k := catalogue[slices.IndexFunc(catalogue, func(k known) bool { return k.id == p.ID })]
		src := sources[p.ID]
		it := UpdateItem{ID: p.ID, Name: p.Name, Page: p.URL, Ham: true, State: "unknown", Installed: installedVersion(k, p, reg)}
		if i := slices.IndexFunc(wg, func(w wingetRow) bool {
			return src.wingetID != "" && strings.EqualFold(w.ID, src.wingetID) || k.matches(w.Name)
		}); i >= 0 {
			w := wg[i]
			usedWinget[w.ID] = true
			it.Latest, it.State, it.Winget, it.Can = w.Available, "update", w.ID, !strings.Contains(w.ID, "…")
			if it.Installed == "" {
				it.Installed = w.Version
			}
		} else if rel, ok, err := u.latest(src); err != nil {
			fail(p.Name, err)
		} else if ok {
			it.Latest = rel.version
			switch {
			case it.Installed == "":
			case newer(rel.version, it.Installed):
				it.State = "update"
				if src.silent && rel.file != "" && rel.md5 != "" {
					it.Can, it.File, it.MD5, it.Size = true, rel.file, rel.md5, rel.size
				}
			default:
				it.State = "current"
			}
		}
		items = append(items, it)
	}
	for _, w := range wg {
		if !usedWinget[w.ID] {
			items = append(items, UpdateItem{ID: "winget:" + w.ID, Name: w.Name, Installed: w.Version, Latest: w.Available, State: "update", Winget: w.ID, Can: !strings.Contains(w.ID, "…")})
		}
	}

	u.mu.Lock()
	defer u.mu.Unlock()
	for i := range items { // remember what was tried before
		for _, o := range u.st.Items {
			if o.ID == items[i].ID && o.Latest == items[i].Latest {
				items[i].Tried, items[i].Problem = o.Tried, o.Problem
			} else if o.ID == items[i].ID && items[i].Latest == "" {
				items[i].Latest = o.Latest // this source could not be reached now
			}
		}
	}
	u.st.Items, u.st.Errors = items, errs
	if len(errs) == 0 {
		u.st.Checked = time.Now()
	} else {
		u.retry = time.Now().Add(3 * time.Hour)
		if slices.ContainsFunc(errs, func(e string) bool { return strings.Contains(e, "no internet") }) {
			u.retry = time.Now().Add(20 * time.Minute)
		}
	}
	u.save()
}

func (u *updater) save() {
	if err := saveJSON(u.path, u.st); err != nil {
		log.Print(err)
	}
}

func (u *updater) note(s string) {
	log.Print(s)
	u.mu.Lock()
	u.st.Notes = append([]UpdateNote{{time.Now(), s}}, u.st.Notes...)
	if len(u.st.Notes) > 20 {
		u.st.Notes = u.st.Notes[:20]
	}
	u.save()
	u.mu.Unlock()
}

type release struct {
	version, file, md5 string
	size               int64
}

// systemVersion is the version of a package the system has to offer. Only the
// Linux version can ask for it.
var systemVersion func(pkg string) string

func (u *updater) latest(s source) (release, bool, error) {
	switch {
	case s.sf != "":
		b, err := u.feeds.fetch(sfBase + "/projects/" + s.sf + "/rss?limit=100&path=" + url.QueryEscape(s.sfPath))
		if err != nil {
			return release{}, false, err
		}
		r, err := parseSourceForge(b)
		return r, err == nil, err
	case systemVersion != nil && s.wingetID != "":
		v := systemVersion(s.wingetID)
		return release{version: v}, v != "", nil
	case s.gitlab != "":
		var tags []struct{ Name string }
		if err := u.feeds.fetchJSON(gitlabBase+"/api/v4/projects/"+url.PathEscape(s.gitlab)+"/repository/tags?per_page=50", &tags); err != nil {
			return release{}, false, err
		}
		var r release
		for _, t := range tags {
			if v := strings.TrimPrefix(t.Name, "v"); plainVersion.MatchString(v) && newer(v, r.version) {
				r.version = v
			}
		}
		return r, r.version != "", nil
	case s.github != "":
		var rel struct {
			Tag string `json:"tag_name"`
		}
		if err := u.feeds.fetchJSON(githubBase+"/repos/"+s.github+"/releases/latest", &rel); err != nil {
			return release{}, false, err
		}
		v := strings.TrimPrefix(rel.Tag, "v")
		return release{version: v}, plainVersion.MatchString(v), nil
	}
	return release{}, false, nil
}

var (
	plainVersion = regexp.MustCompile(`^\d+(\.\d+)+$`)
	sfInstaller  = regexp.MustCompile(`/[A-Za-z]+-(\d+(?:\.\d+)+)(?:_setup|_setup_(?:32|64)|-win(?:32|64))\.exe$`)
	versionIn    = regexp.MustCompile(`\d+(\.\d+)+|\b20\d{6}\b`) // CHIRP uses a date
)

// parseSourceForge finds the newest released Windows installer in a project's
// feed. Release candidates do not match the name pattern. Where a version has
// separate 32-bit and 64-bit installers it takes the 32-bit one, which runs on
// every PC. A version with only a 64-bit one is reported without a file.
func parseSourceForge(b []byte) (release, error) {
	var x struct {
		Items []struct {
			Title string `xml:"title"`
			Link  string `xml:"link"`
			Media struct {
				Size int64 `xml:"filesize,attr"`
				Hash []struct {
					Algo  string `xml:"algo,attr"`
					Value string `xml:",chardata"`
				} `xml:"hash"`
			} `xml:"content"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(b, &x); err != nil {
		return release{}, errors.New("the file list was not in the expected form")
	}
	var r release
	for _, i := range x.Items {
		m := sfInstaller.FindStringSubmatch(strings.TrimSpace(i.Title))
		if m == nil || newer(r.version, m[1]) || r.file != "" && !newer(m[1], r.version) {
			continue
		}
		r = release{version: m[1]}
		if strings.HasSuffix(m[0], "64.exe") {
			continue
		}
		r.file, r.size = strings.TrimSpace(i.Link), i.Media.Size
		for _, h := range i.Media.Hash {
			if h.Algo == "md5" {
				r.md5 = strings.ToLower(strings.TrimSpace(h.Value))
			}
		}
	}
	if r.version == "" {
		return r, errors.New("no Windows installer was listed")
	}
	return r, nil
}

// newer compares versions number by number, so 2.0.13 beats 2.0.08, and
// 3.0.1.0 equals 3.0.1.
func newer(a, b string) bool {
	num := func(s string) []string {
		d := digits.FindAllString(s, -1)
		for len(d) > 0 && strings.Trim(d[len(d)-1], "0") == "" {
			d = d[:len(d)-1]
		}
		return d
	}
	return versionLess(strings.Join(num(b), "."), strings.Join(num(a), "."))
}

func (k known) matches(name string) bool {
	return regexp.MustCompile("(?i)"+k.shortcut).MatchString(name) && !junk.MatchString(name)
}

// installedVersion takes the newest version Windows has on record, then what
// the program's name or folder says, then what is written in the file itself.
func installedVersion(k known, p Program, reg [][2]string) string {
	best := ""
	consider := func(v string) {
		if v = versionIn.FindString(v); v != "" && newer(v, best) {
			best = v
		}
	}
	for _, r := range reg {
		if k.matches(r[0]) {
			consider(r[1])
			if r[1] == "" {
				consider(r[0])
			}
		}
	}
	if best == "" || !p.Chosen {
		if !strings.HasPrefix(p.Path, storePrefix) {
			consider(filepath.Base(p.Path))
			consider(filepath.Base(filepath.Dir(p.Path)))
		}
	}
	if best == "" {
		consider(fileVersion(p.Path))
	}
	return best
}

type wingetRow struct{ Name, ID, Version, Available string }

var ruler = regexp.MustCompile(`^-{8,}\s*$`)

// parseWinget reads the table that winget prints. Headings are translated, so
// columns are found by where each heading starts above the dashed line. Only
// the first table counts; later ones hold packages that need special handling.
func parseWinget(out string) []wingetRow {
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		if i := strings.LastIndex(l, "\r"); i >= 0 {
			l = l[i+1:] // drop the progress spinner
		}
		lines = append(lines, l)
	}
	for i, l := range lines {
		if i == 0 || !ruler.MatchString(l) {
			continue
		}
		var cols []int
		head := []rune(lines[i-1])
		for j, r := range head {
			if r != ' ' && (j == 0 || head[j-1] == ' ') {
				cols = append(cols, j)
			}
		}
		if len(cols) < 4 {
			return nil
		}
		var rows []wingetRow
		for _, l := range lines[i+1:] {
			r := []rune(l)
			if len(r) <= cols[3] {
				break
			}
			cell := func(n int) string {
				end := len(r)
				if n+1 < len(cols) && cols[n+1] < end {
					end = cols[n+1]
				}
				return strings.TrimSpace(string(r[cols[n]:end]))
			}
			w := wingetRow{cell(0), cell(1), strings.TrimLeft(cell(2), "< "), cell(3)}
			if w.ID == "" || strings.Contains(w.ID, " ") || !strings.ContainsAny(w.Available, "0123456789") {
				break
			}
			rows = append(rows, w)
		}
		return rows
	}
	return nil
}

// installAll is automatic mode. It only touches ham programs, tries each new
// version once, and stays out of the way while the station is in use.
func (u *updater) installAll() {
	u.mu.Lock()
	var todo []string
	for _, i := range u.st.Items {
		if i.Ham && i.Can && i.State == "update" && i.Tried != i.Latest {
			todo = append(todo, i.ID)
		}
	}
	u.waiting = ""
	u.mu.Unlock()
	for _, id := range todo {
		why := ""
		if onBattery() {
			why = "Updates will install when the PC is plugged in."
		} else if slices.ContainsFunc(u.list(), func(p Program) bool { return p.Running }) {
			why = "Updates will install when your radio programs are closed."
		}
		if why != "" {
			u.mu.Lock()
			u.waiting = why
			u.mu.Unlock()
			return
		}
		if !u.auto() {
			return // switched to manual meanwhile
		}
		u.install(id)
	}
}

// installs reports whether the launcher can install the program by itself.
func (s source) installs() bool { return s.silent || s.wingetID != "" }

// installNew puts a program on the PC that is not there yet, because the user
// pressed Install.
func (u *updater) installNew(id string) error {
	n := slices.IndexFunc(catalogue, func(k known) bool { return k.id == id })
	src := sources[id]
	if n < 0 || !src.installs() {
		return errors.New("the launcher cannot install that program. Use its download page")
	}
	name := catalogue[n].name
	if !u.work.TryLock() {
		return errors.New("another program is being checked or installed. Try again in a minute")
	}
	defer u.work.Unlock()
	if !u.installing.TryLock() {
		return errors.New("the launcher is restarting")
	}
	defer u.installing.Unlock()
	for _, p := range u.list() {
		if p.ID == id && p.Found {
			return errors.New(name + " is already on this PC")
		}
	}
	u.setBusy("Installing " + name)
	defer u.setBusy("")
	var err error
	if src.wingetID != "" {
		err = wingetInstall("install", src.wingetID)
	} else {
		var rel release
		if rel, _, err = u.latest(src); err == nil {
			if rel.file == "" || rel.md5 == "" {
				return errors.New(name + " has no installer that can be checked. Use its download page")
			}
			var file string
			if file, err = u.download(UpdateItem{ID: id, Name: name, File: rel.file, MD5: rel.md5, Size: rel.size}); err == nil {
				err = runInstaller(file, "/S")
				os.Remove(file)
			}
		}
	}
	if err != nil {
		return errors.New(name + " was not installed: " + plainError(err))
	}
	u.note(name + " was installed.")
	return nil
}

func (u *updater) install(id string) error {
	u.work.Lock()
	defer u.work.Unlock()
	if !u.installing.TryLock() {
		return errors.New("the launcher is restarting")
	}
	defer u.installing.Unlock()
	u.mu.Lock()
	n := slices.IndexFunc(u.st.Items, func(i UpdateItem) bool { return i.ID == id })
	var it UpdateItem
	if n >= 0 {
		it = u.st.Items[n]
	}
	u.mu.Unlock()
	if n < 0 || !it.Can || it.State != "update" {
		return errors.New("there is no update to install for that program")
	}
	if it.Ham {
		for _, p := range u.list() {
			if p.ID == it.ID && p.Running {
				return errors.New("close " + p.Name + " first, then update it")
			}
		}
	}
	u.setBusy("Updating " + it.Name + " to " + it.Latest)
	defer u.setBusy("")
	var err error
	if it.Winget != "" {
		err = wingetInstall("upgrade", it.Winget)
	} else {
		var file string
		if file, err = u.download(it); err == nil {
			err = runInstaller(file, "/S")
			os.Remove(file)
		}
	}
	// An offline moment is not a failed try, so automatic mode may try again.
	offline := err != nil && plainError(err) == "no internet connection"
	u.mu.Lock()
	for i := range u.st.Items {
		if x := &u.st.Items[i]; x.ID == id {
			if !offline {
				x.Tried = x.Latest
			}
			x.Problem = ""
			if err != nil {
				x.Problem = plainError(err)
			} else {
				x.State, x.Installed, x.Can = "current", x.Latest, false
			}
		}
	}
	u.save()
	u.mu.Unlock()
	if err != nil {
		if !offline {
			u.note(it.Name + " " + it.Latest + " was not installed: " + plainError(err) + ".")
		}
		return errors.New(it.Name + " was not updated: " + plainError(err))
	}
	u.note(it.Name + " was updated from " + orText(it.Installed, "an older version") + " to " + it.Latest + ".")
	return nil
}

func orText(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// download saves an installer, and keeps it only when its size and checksum
// are the ones the project's own feed lists.
func (u *updater) download(it UpdateItem) (string, error) {
	if !strings.HasPrefix(it.File, sfBase+"/") {
		return "", errors.New("the download address was not the expected one")
	}
	if err := os.MkdirAll(u.dir, 0o755); err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", it.File, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "HamFieldLauncher/"+version)
	c := &http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 10 || strings.HasPrefix(sfBase, "https:") && r.URL.Scheme != "https" {
			return errors.New("the download was sent to an unsafe address")
		}
		return nil
	}}
	r, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return "", statusError{req.URL.Host, r.StatusCode}
	}
	path := filepath.Join(u.dir, fmt.Sprintf("%s-%s_setup.exe", it.ID, it.Latest))
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	h := md5.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r.Body, 500<<20))
	if err2 := f.Close(); err == nil {
		err = err2
	}
	if err == nil && (it.Size > 0 && n != it.Size || hex.EncodeToString(h.Sum(nil)) != it.MD5) {
		err = errors.New("the download did not match the project's checksum, so it was thrown away")
	}
	if err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}
