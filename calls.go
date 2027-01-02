package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Callsign lookup. The FCC publishes every license as weekly files, which are
// boiled down here to one sorted text file for each service and searched
// without internet. callook.info answers for amateur calls when there is no
// saved list.
var (
	fccBase    = "https://data.fcc.gov/download/pub/uls/complete/"
	callookURL = "https://callook.info/"
)

type callKind struct {
	file     string   // on the FCC's server
	services []string // radio service codes
	name     string
}

var callKinds = map[string]callKind{
	"ham":  {"l_amat.zip", []string{"HA", "HV"}, "Amateur"},
	"gmrs": {"l_gmrs.zip", []string{"ZA"}, "GMRS"},
}

// License is one license as the window shows it. Street addresses are left out.
type License struct {
	Call    string `json:"call"`
	Service string `json:"service"`
	Name    string `json:"name"`
	Class   string `json:"class,omitempty"`
	City    string `json:"city"`
	State   string `json:"state"`
	Zip     string `json:"zip"`
	Active  bool   `json:"active"`
	Granted string `json:"granted"` // 2026-12-25
	Expires string `json:"expires"`
	Trustee string `json:"trustee,omitempty"`
	Page    string `json:"page"` // the FCC's own record
}

type callList struct {
	Date  time.Time `json:"date"` // of the FCC's file
	Count int       `json:"count"`
	Stamp string    `json:"stamp"` // the server's own date for the file
}

type callbook struct {
	dir   string
	feeds *feeds

	mu      sync.Mutex
	lists   map[string]callList
	busy    string // kind being downloaded
	stage   string
	problem string
	news    string // what the last download came to, when there was nothing new
	waiting string // why the weekly update is holding off
	retry   time.Time
	cancel  context.CancelFunc
}

// The FCC writes new files each Sunday.
const callsEvery = 7 * 24 * time.Hour

var errNoNews = errors.New("the FCC has no newer list yet")

func newCallbook(dir string, f *feeds) *callbook {
	c := &callbook{dir: filepath.Join(dir, "calls"), feeds: f, lists: map[string]callList{}}
	loadJSON(filepath.Join(c.dir, "lists.json"), &c.lists)
	for k := range c.lists {
		if _, err := os.Stat(c.path(k)); err != nil {
			delete(c.lists, k)
		}
	}
	for _, p := range []string{"*.zip", "*.new"} { // from a download cut off by closing the launcher
		left, _ := filepath.Glob(filepath.Join(c.dir, p))
		for _, f := range left {
			os.Remove(f)
		}
	}
	return c
}

// loop keeps the lists that were downloaded once up to date, while the
// launcher is open.
func (c *callbook) loop(on func() bool) {
	time.Sleep(2 * time.Minute)
	for {
		c.step(time.Now(), on(), onBattery(), meteredNetwork())
		time.Sleep(10 * time.Minute)
	}
}

// step starts the download of one list that is a week old. The files are too
// large for a phone's data plan or a battery, so those wait.
func (c *callbook) step(now time.Time, on, battery, metered bool) {
	c.mu.Lock()
	due := ""
	for _, k := range []string{"ham", "gmrs"} {
		l, ok := c.lists[k]
		if age := now.Sub(l.Date); ok && due == "" && (age >= callsEvery || age < 0) {
			due = k
		}
	}
	c.waiting = ""
	if due == "" || !on || c.busy != "" {
		c.mu.Unlock()
		return
	}
	switch {
	case metered:
		c.waiting = "The weekly update is waiting for a connection that Windows does not mark as metered."
	case battery:
		c.waiting = say("The weekly update is waiting for the PC to be plugged in.")
	}
	hold := c.waiting != "" || now.Before(c.retry)
	c.mu.Unlock()
	if !hold {
		c.start(due)
	}
}

func (c *callbook) path(kind string) string { return filepath.Join(c.dir, kind+".txt") }

func (c *callbook) view() any {
	c.mu.Lock()
	defer c.mu.Unlock()
	l := map[string]callList{}
	for k, v := range c.lists {
		l[k] = v
	}
	return map[string]any{"lists": l, "busy": c.busy, "stage": c.stage, "problem": c.problem, "news": c.news, "waiting": c.waiting}
}

func (c *callbook) setStage(s string) { c.mu.Lock(); c.stage = s; c.mu.Unlock() }

// start downloads a list in the background.
func (c *callbook) start(kind string) error {
	if _, ok := callKinds[kind]; !ok {
		return errors.New("unknown list")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.busy != "" {
		return errors.New("a list is already being downloaded")
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.busy, c.stage, c.problem, c.news, c.waiting, c.cancel = kind, "Connecting to the FCC", "", "", "", cancel
	stamp := c.lists[kind].Stamp
	go func() {
		l, err := c.load(ctx, kind, stamp)
		stopped := ctx.Err() != nil
		cancel()
		c.mu.Lock()
		defer c.mu.Unlock()
		c.busy, c.stage, c.cancel = "", "", nil
		if err != nil {
			c.retry = time.Now().Add(6 * time.Hour)
			if err == errNoNews {
				c.news = callKinds[kind].name + ": " + err.Error()
			} else if !stopped {
				log.Printf("callsign list %s: %v", kind, err)
				c.problem = plainError(err)
			}
			return
		}
		c.lists[kind] = l
		if err := saveJSON(filepath.Join(c.dir, "lists.json"), c.lists); err != nil {
			c.problem = err.Error()
		}
	}()
	return nil
}

func (c *callbook) stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		c.cancel()
	}
}

// load fetches a list and puts it in place of the one before it, which stays
// in use until the new one is complete.
func (c *callbook) load(ctx context.Context, kind, stamp string) (callList, error) {
	var none callList
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return none, err
	}
	zipPath, next := filepath.Join(c.dir, kind+".zip"), c.path(kind)+".new"
	defer os.Remove(zipPath)
	defer os.Remove(next)
	stamp, err := c.download(ctx, fccBase+callKinds[kind].file, zipPath, stamp)
	if err != nil {
		return none, err
	}
	c.setStage("Sorting the list")
	l, err := buildCalls(ctx, zipPath, next, callKinds[kind].services)
	if err != nil {
		return none, err
	}
	// A far shorter list means a bad file at the FCC, not thousands of lost licenses.
	c.mu.Lock()
	before := c.lists[kind].Count
	c.mu.Unlock()
	if l.Count*2 < before {
		return none, errors.New("the new list was much shorter than the saved one, so the saved one was kept")
	}
	l.Stamp = stamp
	return l, os.Rename(next, c.path(kind))
}

// download saves url, unless it is still the file that have is the date of.
// It returns the server's date for the file.
func (c *callbook) download(ctx context.Context, url, to, have string) (string, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	// The file is large, so there is no limit on the whole, only on silence.
	quiet := time.AfterFunc(time.Minute, func() { cancel(errors.New("the FCC's server stopped answering")) })
	defer quiet.Stop()
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "HamFieldLauncher/"+version)
	if have != "" {
		req.Header.Set("If-Modified-Since", have)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", context.Cause(ctx)
		}
		return "", err
	}
	defer r.Body.Close()
	stamp := r.Header.Get("Last-Modified")
	if r.StatusCode == http.StatusNotModified || have != "" && stamp == have {
		return "", errNoNews
	}
	if r.StatusCode != 200 {
		return "", statusError{req.URL.Host, r.StatusCode}
	}
	f, err := os.Create(to)
	if err != nil {
		return "", err
	}
	defer f.Close()
	buf := make([]byte, 256<<10)
	var got int64
	for {
		n, err := r.Body.Read(buf)
		if n > 0 {
			quiet.Reset(time.Minute)
			if _, err := f.Write(buf[:n]); err != nil {
				return "", err
			}
			got += int64(n)
			s := fmt.Sprintf("Downloaded %d MB", got>>20)
			if r.ContentLength > 0 {
				s += fmt.Sprintf(" of %d MB", r.ContentLength>>20)
			}
			c.setStage(s)
		}
		if err == io.EOF {
			return stamp, f.Close()
		}
		if err != nil {
			if ctx.Err() != nil {
				return "", context.Cause(ctx)
			}
			return "", errors.New("the download was cut off. Try again")
		}
	}
}

// callRow is kept small: there are about a million, on PCs with little memory.
type callRow struct {
	id             uint32 // the FCC's license key
	call           [10]byte
	granted, ends  uint32 // 20261225
	active         bool
	class          byte
	textAt, textTo uint32
}

// buildCalls reads the FCC's zip and writes one line for each callsign, in
// order. Licenses that ended more than two years ago are left out.
func buildCalls(ctx context.Context, from, to string, services []string) (callList, error) {
	var out callList
	z, err := zip.OpenReader(from)
	if err != nil {
		return out, errors.New("the FCC's file could not be read. Try again")
	}
	defer z.Close()
	var rows []callRow
	at := map[uint32]int32{}
	cutoff := dateNum(time.Now().AddDate(-2, 0, 0).Format("01/02/2006"))

	// Header records: callsign, status and dates.
	err = eachRecord(ctx, z, "HD", 9, func(v [][]byte) {
		status := string(v[5])
		ends := dateNum(string(v[8]))
		if !slices.Contains(services, string(v[6])) || status != "A" && status != "E" || ends < cutoff || len(v[4]) == 0 || len(v[4]) > 10 {
			return
		}
		id, err := strconv.ParseUint(string(v[1]), 10, 32)
		if err != nil {
			return
		}
		r := callRow{id: uint32(id), granted: dateNum(string(v[7])), ends: ends, active: status == "A"}
		copy(r.call[:], bytes.ToUpper(v[4]))
		at[r.id] = int32(len(rows))
		rows = append(rows, r)
	})
	if err != nil {
		return out, err
	}
	find := func(v [][]byte) *callRow {
		id, _ := strconv.ParseUint(string(v[1]), 10, 32)
		if i, ok := at[uint32(id)]; ok {
			return &rows[i]
		}
		return nil
	}

	// Entity records: who holds it, and where.
	var text []byte
	err = eachRecord(ctx, z, "EN", 19, func(v [][]byte) {
		r := find(v)
		if r == nil || string(v[5]) != "L" { // L is the licensee
			return
		}
		name := plainText(v[7])
		if len(v[10]) > 0 {
			name = strings.Join(strings.Fields(plainText(v[8])+" "+plainText(v[9])+" "+plainText(v[10])+" "+plainText(v[11])), " ")
		}
		r.textAt = uint32(len(text))
		text = append(text, name+"\t"+plainText(v[16])+"\t"+plainText(v[17])+"\t"+plainText(v[18][:min(5, len(v[18]))])...)
		r.textTo = uint32(len(text))
	})
	if err != nil {
		return out, err
	}

	// Amateur records: class, and the person answering for a club.
	trustees := map[uint32]string{}
	if slices.Contains(services, "HA") {
		err = eachRecord(ctx, z, "AM", 6, func(v [][]byte) {
			r := find(v)
			if r == nil {
				return
			}
			if len(v[5]) > 0 {
				r.class = v[5][0]
			}
			if len(v) > 17 && len(v[17]) > 0 {
				trustees[r.id] = strings.TrimSpace(plainText(v[17]) + " " + plainText(v[8]))
			}
		})
		if err != nil {
			return out, err
		}
	}

	// The license in force comes first where a callsign was used twice.
	slices.SortFunc(rows, func(a, b callRow) int {
		if n := bytes.Compare(a.call[:], b.call[:]); n != 0 {
			return n
		}
		if a.active != b.active {
			if a.active {
				return -1
			}
			return 1
		}
		return int(b.ends) - int(a.ends)
	})
	f, err := os.Create(to)
	if err != nil {
		return out, err
	}
	defer f.Close()
	w := bufio.NewWriterSize(f, 1<<20)
	for i, r := range rows {
		if i > 0 && rows[i-1].call == r.call {
			continue
		}
		t := string(text[r.textAt:r.textTo])
		if t == "" {
			t = "\t\t\t"
		}
		state := "E"
		if r.active {
			state = "A"
		}
		class := ""
		if r.class != 0 {
			class = string(rune(r.class))
		}
		fmt.Fprintf(w, "%s\t%s\t%d\t%d\t%s\t%s\t%s\t%d\n", bytes.TrimRight(r.call[:], "\x00"), state, r.granted, r.ends, class, t, trustees[r.id], r.id)
		out.Count++
	}
	if out.Count == 0 {
		return out, errors.New("the FCC's file held no licenses in the expected form")
	}
	if err := w.Flush(); err != nil {
		return out, err
	}
	for _, e := range z.File {
		if strings.EqualFold(e.Name, "HD.dat") {
			out.Date = e.Modified
		}
	}
	if out.Date.Year() < 2000 || out.Date.After(time.Now()) {
		out.Date = time.Now()
	}
	return out, f.Close()
}

// eachRecord calls f for every record of one type that has at least least
// fields. A record broken over lines is skipped, as only its first part starts
// with the type.
func eachRecord(ctx context.Context, z *zip.ReadCloser, kind string, least int, f func([][]byte)) error {
	i := slices.IndexFunc(z.File, func(e *zip.File) bool { return strings.EqualFold(e.Name, kind+".dat") })
	if i < 0 {
		return errors.New("the FCC's file has changed form, so this list cannot be updated")
	}
	r, err := z.File[i].Open()
	if err != nil {
		return err
	}
	defer r.Close()
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 64<<10), 1<<20)
	var v [][]byte
	for n := 0; s.Scan(); n++ {
		if n%10000 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		v = v[:0]
		for rest, more := bytes.TrimRight(s.Bytes(), "\r"), true; more; {
			var one []byte
			one, rest, more = bytes.Cut(rest, []byte("|"))
			v = append(v, bytes.TrimSpace(one))
		}
		if len(v) >= least && string(v[0]) == kind {
			f(v)
		}
	}
	if s.Err() != nil {
		return errors.New("the FCC's file is damaged. Try again")
	}
	return nil
}

// plainText makes a field safe for a line of tab-separated text.
func plainText(b []byte) string {
	if !utf8.Valid(b) { // Latin-1
		r := make([]rune, len(b))
		for i, c := range b {
			r[i] = rune(c)
		}
		b = []byte(string(r))
	}
	return strings.Join(strings.Fields(string(b)), " ")
}

func dateNum(s string) uint32 { // 12/25/2026
	t, err := time.Parse("01/02/2006", s)
	if err != nil {
		return 0
	}
	return uint32(t.Year()*10000 + int(t.Month())*100 + t.Day())
}

var hamClasses = map[string]string{"E": "Extra", "A": "Advanced", "G": "General", "T": "Technician", "P": "Technician Plus", "N": "Novice"}

func parseLicense(line, kind string) (License, bool) {
	v := strings.Split(line, "\t")
	if len(v) != 11 {
		return License{}, false
	}
	day := func(s string) string {
		if len(s) != 8 {
			return ""
		}
		return s[:4] + "-" + s[4:6] + "-" + s[6:]
	}
	l := License{Call: v[0], Service: callKinds[kind].name, Granted: day(v[2]), Expires: day(v[3]), Class: hamClasses[v[4]], Name: v[5], City: v[6], State: v[7], Zip: v[8], Trustee: v[9],
		Page: "https://wireless2.fcc.gov/UlsApp/UlsSearch/license.jsp?licKey=" + v[10]}
	l.Active = v[1] == "A" && l.Expires >= time.Now().Format("2006-01-02")
	return l, true
}

const maxMatches = 25

// search finds the callsigns that start with q in a saved list, by halving:
// the file is in order, so a few reads are enough.
func (c *callbook) search(kind, q string) ([]License, error) {
	f, err := os.Open(c.path(kind))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	// lineAt reads the first whole line that starts at or after off.
	lineAt := func(off int64) string {
		if off > 0 {
			off--
		}
		r := bufio.NewReaderSize(io.NewSectionReader(f, off, st.Size()-off), 1024)
		if off > 0 {
			r.ReadString('\n')
		}
		s, _ := r.ReadString('\n')
		return s
	}
	lo, hi := int64(0), st.Size()
	for lo < hi {
		mid := (lo + hi) / 2
		if s := lineAt(mid); s != "" && s[:min(len(s), len(q))] < q {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo > 0 {
		lo--
	}
	r := bufio.NewReader(io.NewSectionReader(f, lo, st.Size()-lo))
	if lo > 0 {
		r.ReadString('\n')
	}
	var out []License
	for len(out) <= maxMatches {
		s, err := r.ReadString('\n')
		if !strings.HasPrefix(s, q) {
			break
		}
		if l, ok := parseLicense(strings.TrimRight(s, "\n"), kind); ok {
			out = append(out, l)
		}
		if err != nil {
			break
		}
	}
	return out, nil
}

var (
	callForm = regexp.MustCompile(`^[A-Z0-9]{3,10}$`)
	gmrsForm = regexp.MustCompile(`^[A-Z]{3}[0-9]{4}$|^[A-Z]{4}[0-9]{3}$`)
	usForm   = regexp.MustCompile(`^(A[A-L]|[KNW][A-Z]?)[0-9][A-Z]{1,3}$`)
)

type callAnswer struct {
	Query  string    `json:"q"`
	Exact  bool      `json:"exact"`
	Found  []License `json:"found"`
	More   bool      `json:"more"`
	Source string    `json:"source"` // list, callook
	Kind   string    `json:"kind"`   // what the callsign looks like: ham, gmrs, abroad, part
	Need   string    `json:"need"`   // the list that would answer this
	Error  string    `json:"error"`
}

// lookup answers from the saved lists first, then asks callook.info.
func (c *callbook) lookup(q string) (callAnswer, error) {
	q = clean(q)
	// The callsign is the longest part of W1AW/4 or VE3/W1AW.
	q = slices.MaxFunc(strings.Split(q, "/"), func(a, b string) int { return len(a) - len(b) })
	a := callAnswer{Query: q, Found: []License{}}
	if !callForm.MatchString(q) {
		return a, errors.New("type a callsign, or at least its first three characters")
	}
	switch {
	case usForm.MatchString(q):
		a.Kind = "ham"
	case gmrsForm.MatchString(q):
		a.Kind = "gmrs"
	case regexp.MustCompile(`^([AKNW]|[A-Z0-9]*[0-9]$)`).MatchString(q):
		a.Kind = "part"
	default:
		a.Kind = "abroad"
	}
	c.mu.Lock()
	have := map[string]bool{}
	for k := range c.lists {
		have[k] = true
	}
	c.mu.Unlock()
	for _, k := range []string{"ham", "gmrs"} {
		if !have[k] {
			continue
		}
		l, err := c.search(k, q)
		if err != nil {
			log.Printf("callsign list %s: %v", k, err)
			have[k] = false
			continue
		}
		a.Found = append(a.Found, l...)
	}
	a.Source = "list"
	if i := slices.IndexFunc(a.Found, func(l License) bool { return l.Call == q }); i >= 0 {
		a.Found, a.Exact = a.Found[i:i+1], true
		return a, nil
	}
	if len(a.Found) > maxMatches {
		a.Found, a.More = a.Found[:maxMatches], true
	}
	if a.Kind == "ham" { // maybe newer than the list, or there is no list
		l, err := c.callook(q)
		if err == nil && l != nil {
			a.Found, a.Exact, a.More, a.Source = []License{*l}, true, false, "callook"
			return a, nil
		}
		if err != nil {
			a.Error = plainError(err)
		} else {
			return a, nil // callook.info knows there is none
		}
	}
	if (a.Kind == "ham" || a.Kind == "gmrs") && !have[a.Kind] {
		a.Need = a.Kind
	}
	return a, nil
}

func (c *callbook) callook(call string) (*License, error) {
	var v struct {
		Status  string
		Name    string
		Current struct{ OperClass string }
		Trustee struct{ Callsign, Name string }
		Address struct{ Line2 string }
		Other   struct{ GrantDate, ExpiryDate, UlsURL string } `json:"otherInfo"`
	}
	b, err := c.feeds.fetch(callookURL + call + "/json")
	if err != nil {
		return nil, err
	}
	if json.Unmarshal(b, &v) != nil {
		return nil, errors.New("callook.info sent something unexpected")
	}
	switch v.Status {
	case "VALID":
	case "INVALID":
		return nil, nil
	default: // UPDATING, each morning
		return nil, errors.New("callook.info is updating its list. Try again in a few minutes")
	}
	l := &License{Call: call, Service: "Amateur", Name: v.Name, Active: true, Page: v.Other.UlsURL, Trustee: strings.TrimSpace(v.Trustee.Name + " " + v.Trustee.Callsign)}
	if s := strings.ToLower(v.Current.OperClass); s != "" {
		l.Class = strings.ToUpper(s[:1]) + s[1:]
	}
	l.City = v.Address.Line2
	if m := regexp.MustCompile(`^(.*), ([A-Z]{2}) (\d{5})`).FindStringSubmatch(v.Address.Line2); m != nil {
		l.City, l.State, l.Zip = m[1], m[2], m[3]
	}
	day := func(s string) string {
		if t, err := time.Parse("01/02/2006", s); err == nil {
			return t.Format("2006-01-02")
		}
		return ""
	}
	l.Granted, l.Expires = day(v.Other.GrantDate), day(v.Other.ExpiryDate)
	if l.Expires != "" && l.Expires < time.Now().Format("2006-01-02") {
		l.Active = false
	}
	if !strings.HasPrefix(l.Page, "https://") {
		l.Page = strings.Replace(l.Page, "http://", "https://", 1)
	}
	return l, nil
}
