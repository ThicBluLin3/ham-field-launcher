package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

type server struct {
	store   *Store
	token   string
	host    string
	static  http.Handler
	feeds   *feeds
	scan    *pcScan
	up      *updater
	self    *selfUpdater
	calls   *callbook
	parks   *parkBook
	restart func()
}

// portAccess says whether the user may use USB serial ports, and allowPorts
// asks the system to allow it. Only the Linux version needs them.
var (
	portAccess  = func() string { return "" }
	allowPorts  = func() error { return nil }
	stationCall = func() string { return "" }
)

func (s *server) selfUpdates() bool {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	return !s.store.Conf.Settings.KeepOld
}

func (s *server) programs() []Program {
	s.store.mu.Lock()
	e := slices.Clone(s.store.Conf.Programs)
	s.store.mu.Unlock()
	return listPrograms(e, s.scan.all())
}

func (s *server) autoUpdates() bool {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	return s.store.Conf.Settings.Updates == "auto"
}

func (s *server) weeklyCalls() bool {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	return !s.store.Conf.Settings.KeepCalls
}

func (s *server) handler() http.Handler {
	m := http.NewServeMux()
	m.Handle("GET /", s.static)
	m.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-HFL-Quiet", strconv.Itoa(int(idleTicks.Load())))
		w.Write([]byte("ham-field-launcher " + version))
	})
	// The window says when it closes. Another one still open checks in again soon.
	m.HandleFunc("POST /api/bye", s.free(func(r *http.Request) (any, error) { idleTicks.Store(quietTicks); return nil, nil }))

	m.HandleFunc("GET /api/state", s.api(func(r *http.Request) (any, error) {
		return map[string]any{"version": version, "dataDir": s.store.dir, "settings": s.store.Conf.Settings,
			"channels": orEmpty(s.store.Conf.Channels), "checklists": s.store.Conf.Checklists, "net": s.store.Net, "qso": s.store.QSOs,
			"radioTips": s.store.Conf.RadioTips, "forms": s.store.Forms}, nil
	}))
	m.HandleFunc("GET /api/programs", s.api(func(r *http.Request) (any, error) { return listPrograms(s.store.Conf.Programs, s.scan.all()), nil }))
	m.HandleFunc("GET /api/apps", s.free(func(r *http.Request) (any, error) {
		s.scan.mu.Lock()
		done := s.scan.done
		s.scan.mu.Unlock()
		apps := s.scan.all()
		slices.SortFunc(apps, func(a, b App) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
		return map[string]any{"done": done, "apps": orEmpty(apps)}, nil
	}))
	m.HandleFunc("POST /api/scan", s.free(func(r *http.Request) (any, error) { s.scan.run(); return nil, nil }))
	m.HandleFunc("POST /api/program", s.api(s.saveProgram))
	m.HandleFunc("POST /api/program/delete", s.api(s.deleteProgram))
	m.HandleFunc("POST /api/settings", s.api(func(r *http.Request) (any, error) {
		var v Settings
		if err := body(r, &v); err != nil {
			return nil, err
		}
		if (v.Lat == nil) != (v.Lon == nil) || v.Lat != nil && (*v.Lat < -90 || *v.Lat > 90 || *v.Lon < -180 || *v.Lon > 180) {
			return nil, errors.New("that location is not valid")
		}
		v.Callsign = clean(v.Callsign)
		v.Updates = s.store.Conf.Settings.Updates // has its own switch
		v.KeepOld = s.store.Conf.Settings.KeepOld
		v.KeepCalls = s.store.Conf.Settings.KeepCalls
		v.Guide = s.store.Conf.Settings.Guide
		v.GPS = s.store.Conf.Settings.GPS
		s.store.Conf.Settings = v
		return v, s.store.saveConf()
	}))
	m.HandleFunc("POST /api/guide", s.api(func(r *http.Request) (any, error) {
		var v Guide
		if err := body(r, &v); err != nil {
			return nil, err
		}
		s.store.Conf.Settings.Guide = v
		return s.store.Conf.Settings, s.store.saveConf()
	}))
	m.HandleFunc("POST /api/channels", s.api(func(r *http.Request) (any, error) {
		var v []Channel
		if err := body(r, &v); err != nil {
			return nil, err
		}
		s.store.Conf.Channels = v
		return v, s.store.saveConf()
	}))
	m.HandleFunc("POST /api/radiotips/remove", s.api(func(r *http.Request) (any, error) {
		var v struct{ ID string }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		c := &s.store.Conf
		c.RadioTips = slices.DeleteFunc(slices.Clone(c.RadioTips), func(t RadioTips) bool { return t.ID == v.ID })
		return c.RadioTips, s.store.saveConf()
	}))
	m.HandleFunc("POST /api/checklists", s.api(func(r *http.Request) (any, error) {
		var v []Checklist
		if err := body(r, &v); err != nil {
			return nil, err
		}
		for i := range v {
			if len(v[i].Done) != len(v[i].Items) {
				v[i].Done = make([]bool, len(v[i].Items))
			}
		}
		s.store.Conf.Checklists = v
		return v, s.store.saveConf()
	}))
	s.offlineRoutes(m)
	s.formRoutes(m)
	m.HandleFunc("POST /api/net", s.api(s.netLog))
	m.HandleFunc("POST /api/qso", s.api(s.qsoLog))

	// These wait on the network, a program or the user, so they do not hold
	// the lock on saved data.
	m.HandleFunc("POST /api/launch", s.free(s.launch))
	m.HandleFunc("POST /api/browse", s.free(func(r *http.Request) (any, error) { return pickFile() }))
	m.HandleFunc("POST /api/open", s.free(func(r *http.Request) (any, error) {
		var v struct{ URL string }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		u, err := url.Parse(v.URL)
		if err != nil || u.Scheme != "https" || u.Host == "" {
			return nil, errors.New("only https links can be opened")
		}
		return nil, shellOpen(u.String(), "", "")
	}))
	m.HandleFunc("POST /api/openfolder", s.free(func(r *http.Request) (any, error) { return nil, shellOpen(s.store.dir, "", "") }))
	m.HandleFunc("GET /api/weather", s.free(func(r *http.Request) (any, error) {
		s.store.mu.Lock()
		c := s.store.Conf.Settings
		s.store.mu.Unlock()
		if c.Lat == nil || c.Lon == nil {
			return Feed{Error: "no location"}, nil
		}
		la, lo := *c.Lat, *c.Lon
		return s.feeds.get("weather", coord(la)+","+coord(lo), 5*time.Minute, func() (any, error) { return s.feeds.weather(la, lo) }), nil
	}))
	feed := func(name string, age time.Duration, load func() (any, error)) http.HandlerFunc {
		return s.free(func(r *http.Request) (any, error) { return s.feeds.get(name, "", age, load), nil })
	}
	m.HandleFunc("GET /api/bands", feed("bands", time.Hour, s.feeds.bands)) // hamqsl.com asks for hourly at most
	m.HandleFunc("GET /api/space", feed("space", 10*time.Minute, s.feeds.space))
	m.HandleFunc("GET /api/radar/info", feed("radar", 2*time.Minute, s.feeds.radarInfo))
	m.HandleFunc("GET /api/radar/saved", s.free(func(r *http.Request) (any, error) { return s.feeds.radarSaved(), nil }))
	m.HandleFunc("GET /api/radar/tile/{at}/{z}/{x}/{y}", s.feeds.radarTile)
	m.HandleFunc("GET /api/spots/pota", feed("pota", time.Minute, s.feeds.pota))
	m.HandleFunc("GET /api/calls", s.free(func(r *http.Request) (any, error) { return s.calls.view(), nil }))
	m.HandleFunc("GET /api/calls/find", s.free(func(r *http.Request) (any, error) { return s.calls.lookup(r.URL.Query().Get("q")) }))
	m.HandleFunc("POST /api/calls/get", s.free(func(r *http.Request) (any, error) {
		var v struct{ Kind string }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		if err := s.calls.start(v.Kind); err != nil {
			return nil, err
		}
		return s.calls.view(), nil
	}))
	m.HandleFunc("POST /api/calls/weekly", s.api(func(r *http.Request) (any, error) {
		var v struct{ On bool }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		s.store.Conf.Settings.KeepCalls = !v.On
		return s.store.Conf.Settings, s.store.saveConf()
	}))
	m.HandleFunc("POST /api/calls/stop", s.free(func(r *http.Request) (any, error) { s.calls.stop(); return s.calls.view(), nil }))
	m.HandleFunc("GET /api/clock", s.free(func(r *http.Request) (any, error) {
		d, err := clockOffset(ntpHosts)
		if err == nil {
			return map[string]any{"slowBySeconds": d.Seconds(), "source": "internet"}, nil
		}
		s.store.mu.Lock()
		gps := s.store.Conf.Settings.GPS
		s.store.mu.Unlock()
		if gps.Port != "" {
			if fix, err := readGPS(gps, 15*time.Second); err == nil {
				return map[string]any{"slowBySeconds": fix.SlowBySeconds, "source": "gps"}, nil
			}
		}
		return nil, errors.New("no time server could be reached")
	}))
	m.HandleFunc("GET /api/ports", s.free(func(r *http.Request) (any, error) { return portAccess(), nil }))
	m.HandleFunc("POST /api/ports", s.free(func(r *http.Request) (any, error) { err := allowPorts(); return portAccess(), err }))
	m.HandleFunc("GET /api/gps", s.free(func(r *http.Request) (any, error) { return serialPorts(), nil }))
	m.HandleFunc("POST /api/gps", s.free(func(r *http.Request) (any, error) {
		var v GPSPort
		if err := body(r, &v); err != nil {
			return nil, err
		}
		fix, err := readGPS(v, 25*time.Second)
		if err != nil && err != errNoFix {
			return nil, err
		}
		s.store.mu.Lock()
		defer s.store.mu.Unlock()
		s.store.Conf.Settings.GPS = v // it is a GPS, with or without a fix
		if err2 := s.store.saveConf(); err == nil {
			err = err2
		}
		return map[string]any{"fix": fix, "gps": v}, err
	}))
	m.HandleFunc("POST /api/gps/forget", s.api(func(r *http.Request) (any, error) {
		s.store.Conf.Settings.GPS = GPSPort{}
		return s.store.Conf.Settings, s.store.saveConf()
	}))
	m.HandleFunc("GET /api/help", s.free(func(r *http.Request) (any, error) { return s.helpReport(), nil }))
	m.HandleFunc("GET /api/updates", s.free(func(r *http.Request) (any, error) { return s.up.view(), nil }))
	m.HandleFunc("POST /api/updates/check", s.free(func(r *http.Request) (any, error) { s.up.check(); return s.up.view(), nil }))
	m.HandleFunc("POST /api/updates/install", s.free(func(r *http.Request) (any, error) {
		var v struct{ ID string }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		if err := s.up.install(v.ID); err != nil {
			return nil, err
		}
		go s.scan.run() // a new version can sit in a new folder
		return s.up.view(), nil
	}))
	m.HandleFunc("POST /api/programs/install", s.free(func(r *http.Request) (any, error) {
		var v struct{ ID string }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		if err := s.up.installNew(v.ID); err != nil {
			return nil, err
		}
		s.scan.run()
		return s.programs(), nil
	}))
	m.HandleFunc("GET /api/self", s.free(func(r *http.Request) (any, error) { return s.self.view(), nil }))
	m.HandleFunc("POST /api/self/check", s.free(func(r *http.Request) (any, error) {
		s.self.check()
		return s.self.view(), nil
	}))
	m.HandleFunc("POST /api/self/keep", s.api(func(r *http.Request) (any, error) {
		var v struct{ On bool }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		s.store.Conf.Settings.KeepOld = !v.On
		return s.store.Conf.Settings, s.store.saveConf()
	}))
	m.HandleFunc("POST /api/self/restart", s.free(func(r *http.Request) (any, error) {
		// A check of the other programs can be dropped, but an installer cannot.
		if !s.up.installing.TryLock() {
			return nil, errors.New("another program is being updated. Try again when that is done")
		}
		if err := s.self.apply(); err != nil {
			s.up.installing.Unlock()
			return nil, err
		}
		time.AfterFunc(300*time.Millisecond, s.restart) // after this answer is sent
		return nil, nil
	}))
	m.HandleFunc("POST /api/updates/mode", s.api(func(r *http.Request) (any, error) {
		var v struct{ Mode string }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		if v.Mode != "auto" && v.Mode != "manual" {
			return nil, errors.New("unknown choice")
		}
		s.store.Conf.Settings.Updates = v.Mode
		if err := s.store.saveConf(); err != nil {
			return nil, err
		}
		if v.Mode == "auto" {
			go s.up.installAll()
		}
		return s.store.Conf.Settings, nil
	}))
	m.HandleFunc("POST /api/ping", s.free(func(r *http.Request) (any, error) { return nil, nil }))

	m.HandleFunc("GET /export/ics309.csv", s.export("text/csv; charset=utf-8", "ICS-309.csv", func() []byte { return ics309CSV(s.store.Net, s.store.Conf.Settings) }))
	m.HandleFunc("GET /export/ics309.html", s.export("text/html; charset=utf-8", "", func() []byte { return ics309HTML(s.store.Net, s.store.Conf.Settings) }))
	m.HandleFunc("GET /export/contacts.adi", func(w http.ResponseWriter, r *http.Request) {
		day, ref := r.URL.Query().Get("day"), r.URL.Query().Get("ref")
		s.store.mu.Lock()
		defer s.store.mu.Unlock()
		q := pickQSOs(s.store.QSOs.Entries, ref, day)
		call := s.store.Conf.Settings.Callsign
		if len(q) > 0 && q[0].MyCall != "" {
			call = q[0].MyCall
		}
		attach(w, "application/octet-stream", safeName(call+"@"+ref+" "+day)+".adi")
		w.Write(adif(q))
	})
	return s.guard(m)
}

// guard keeps other web pages and other programs' pages out: the address must
// be ours, and the browser must hold the secret this run handed to its window.
func (s *server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		if r.Host != s.host {
			http.Error(w, "wrong address", http.StatusForbidden)
			return
		}
		same := func(v string) bool { return subtle.ConstantTimeCompare([]byte(v), []byte(s.token)) == 1 }
		if q := r.URL.Query().Get("t"); r.Method == "GET" && q != "" && same(q) {
			http.SetCookie(w, &http.Cookie{Name: "hfl", Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			if r.URL.Path == "/" {
				// Drop the secret from the address. A page rather than a
				// redirect, so the strict cookie is sent on the next request.
				h.Set("Content-Type", "text/html; charset=utf-8")
				w.Write([]byte(`<!doctype html><title>Let's Play Radio</title><meta http-equiv="refresh" content="0;url=/">`))
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		c, err := r.Cookie("hfl")
		if err != nil || !same(c.Value) {
			http.Error(w, "Start Let's Play Radio from its icon.", http.StatusForbidden)
			return
		}
		if r.Method != "GET" && r.Header.Get("X-HFL") != "1" {
			http.Error(w, "refused", http.StatusForbidden)
			return
		}
		idleTicks.Store(0)
		next.ServeHTTP(w, r)
	})
}

func (s *server) free(f func(*http.Request) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		v, err := f(r)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			log.Printf("%s: %v", r.URL.Path, err)
			w.WriteHeader(http.StatusBadRequest)
			v = map[string]string{"error": say(err.Error())}
		}
		json.NewEncoder(w).Encode(v)
	}
}

func (s *server) api(f func(*http.Request) (any, error)) http.HandlerFunc {
	return s.free(func(r *http.Request) (any, error) {
		s.store.mu.Lock()
		defer s.store.mu.Unlock()
		v, err := f(r)
		if err != nil {
			return nil, err
		}
		// Encode under the lock, because v can point into the store.
		b, err := json.Marshal(v)
		return json.RawMessage(b), err
	})
}

func (s *server) export(kind, name string, f func() []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.store.mu.Lock()
		defer s.store.mu.Unlock()
		if name != "" {
			attach(w, kind, name)
		} else {
			w.Header().Set("Content-Type", kind)
		}
		w.Write(f())
	}
}

func attach(w http.ResponseWriter, kind, name string) {
	w.Header().Set("Content-Type", kind)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
}

func body(r *http.Request, v any) error {
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v); err != nil {
		return errors.New("the window sent something the launcher did not understand")
	}
	return nil
}

func orEmpty[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func clean(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

func (s *server) saveProgram(r *http.Request) (any, error) {
	var e ProgramEdit
	if err := body(r, &e); err != nil {
		return nil, err
	}
	e.Path = strings.Trim(strings.TrimSpace(e.Path), `"`)
	if e.Custom {
		if e.Name = strings.TrimSpace(e.Name); e.Name == "" || e.Path == "" {
			return nil, errors.New("a program needs a name and a file")
		}
		if e.ID == "" {
			e.ID = "my-" + newID()
		}
	} else if !slices.ContainsFunc(catalogue, func(k known) bool { return k.id == e.ID }) {
		return nil, errors.New("unknown program")
	}
	p := &s.store.Conf.Programs
	if i := slices.IndexFunc(*p, func(x ProgramEdit) bool { return x.ID == e.ID }); i >= 0 {
		(*p)[i] = e
	} else {
		*p = append(*p, e)
	}
	if err := s.store.saveConf(); err != nil {
		return nil, err
	}
	return listPrograms(*p, s.scan.all()), nil
}

func (s *server) deleteProgram(r *http.Request) (any, error) {
	var v struct{ ID string }
	if err := body(r, &v); err != nil {
		return nil, err
	}
	s.store.Conf.Programs = slices.DeleteFunc(s.store.Conf.Programs, func(x ProgramEdit) bool { return x.ID == v.ID })
	if err := s.store.saveConf(); err != nil {
		return nil, err
	}
	return listPrograms(s.store.Conf.Programs, s.scan.all()), nil
}

type launchResult struct {
	Started []string `json:"started"`
	Already []string `json:"already"`
	Missing []string `json:"missing"`
	Failed  []string `json:"failed"`
}

var kitGap = 2 * time.Second

var openedMeanwhile = func(s *server, id string) bool {
	return slices.ContainsFunc(s.programs(), func(p Program) bool { return p.ID == id && p.Running })
}

// launch starts one program, or every program in a kit that is not running.
func (s *server) launch(r *http.Request) (any, error) {
	var v struct{ ID, Kit, Path string }
	if err := body(r, &v); err != nil {
		return nil, err
	}
	if v.Path != "" { // from the list of everything on this PC, and only from it
		apps := s.scan.all()
		i := slices.IndexFunc(apps, func(a App) bool { return a.Path == v.Path })
		if i < 0 || !canOpen(v.Path) {
			return nil, errors.New("that program is no longer on this PC")
		}
		if err := shellOpen(v.Path, "", ""); err != nil {
			return nil, fmt.Errorf("%s could not start: %w", apps[i].Name, err)
		}
		return launchResult{[]string{apps[i].Name}, []string{}, []string{}, []string{}}, nil
	}
	all := s.programs()
	out := launchResult{[]string{}, []string{}, []string{}, []string{}}
	for _, p := range all {
		if v.Kit == "" && p.ID != v.ID || v.Kit != "" && (p.Hidden || !slices.Contains(p.Kits, v.Kit)) {
			continue
		}
		switch {
		case !p.Found:
			out.Missing = append(out.Missing, p.Name)
		case p.Running && v.Kit != "":
			out.Already = append(out.Already, p.Name)
		default:
			if len(out.Started) > 0 {
				time.Sleep(kitGap) // let rig control come up first
				// fldigi can open flamp and flrig by itself, so look again.
				if openedMeanwhile(s, p.ID) {
					out.Already = append(out.Already, p.Name)
					continue
				}
			}
			if err := shellOpen(p.Path, p.Args, p.Dir); err != nil {
				log.Printf("start %s (%s): %v", p.Name, p.Path, err)
				out.Failed = append(out.Failed, p.Name+": "+err.Error())
			} else {
				out.Started = append(out.Started, p.Name)
			}
		}
	}
	return out, nil
}

func (s *server) netLog(r *http.Request) (any, error) {
	var v struct {
		Do    string
		Entry NetEntry
		Head  NetLog
	}
	if err := body(r, &v); err != nil {
		return nil, err
	}
	n := &s.store.Net
	old := *n
	old.Entries = slices.Clone(n.Entries)
	switch v.Do {
	case "head":
		n.Incident, n.Net, n.Period, n.Operator, n.UTC = v.Head.Incident, v.Head.Net, v.Head.Period, v.Head.Operator, v.Head.UTC
	case "save":
		e := v.Entry
		e.From, e.To = clean(e.From), clean(e.To)
		if e.Time.IsZero() {
			e.Time = time.Now().UTC()
		}
		if i := slices.IndexFunc(n.Entries, func(x NetEntry) bool { return x.ID == e.ID }); i >= 0 {
			n.Entries[i] = e
		} else {
			e.ID = newID()
			n.Entries = append(n.Entries, e)
		}
		slices.SortStableFunc(n.Entries, func(a, b NetEntry) int { return a.Time.Compare(b.Time) })
	case "delete":
		n.Entries = slices.DeleteFunc(n.Entries, func(x NetEntry) bool { return x.ID == v.Entry.ID })
	case "new":
		if err := s.store.archive("net log", *n); err != nil {
			return nil, err
		}
		n.Entries = []NetEntry{}
		n.Incident, n.Period = "", ""
	default:
		return nil, errors.New("unknown action")
	}
	if err := s.store.saveNet(); err != nil {
		*n = old
		return nil, fmt.Errorf("the log could not be saved: %w", err)
	}
	return n, nil
}

func (s *server) qsoLog(r *http.Request) (any, error) {
	var v struct {
		Do    string
		Entry QSO
		Head  QSOLog
	}
	if err := body(r, &v); err != nil {
		return nil, err
	}
	l := &s.store.QSOs
	old := *l
	old.Entries = slices.Clone(l.Entries)
	switch v.Do {
	case "head":
		l.Program, l.MyRef = v.Head.Program, clean(v.Head.MyRef)
	case "save":
		e := v.Entry
		e.Call, e.TheirRef, e.Mode = clean(e.Call), clean(e.TheirRef), clean(e.Mode)
		if e.Call == "" {
			return nil, errors.New("a contact needs a callsign")
		}
		if b := bandOf(e.Freq); b != "" {
			e.Band = b
		}
		if e.Band == "" || e.Mode == "" {
			return nil, errors.New("a contact needs a frequency in an amateur band, and a mode")
		}
		if e.Time.IsZero() {
			e.Time = time.Now().UTC()
		}
		if i := slices.IndexFunc(l.Entries, func(x QSO) bool { return x.ID == e.ID }); i >= 0 {
			o := l.Entries[i]
			e.Program, e.MyRef, e.MyCall, e.MyGrid = o.Program, o.MyRef, o.MyCall, o.MyGrid
			l.Entries[i] = e
		} else {
			c := s.store.Conf.Settings
			if c.Callsign == "" {
				return nil, errors.New("enter your callsign in Setup first")
			}
			e.ID, e.Program, e.MyRef, e.MyCall, e.MyGrid = newID(), l.Program, l.MyRef, c.Callsign, c.Grid
			l.Entries = append(l.Entries, e)
		}
		slices.SortStableFunc(l.Entries, func(a, b QSO) int { return a.Time.Compare(b.Time) })
	case "delete":
		l.Entries = slices.DeleteFunc(l.Entries, func(x QSO) bool { return x.ID == v.Entry.ID })
	case "new":
		if err := s.store.archive("contacts", *l); err != nil {
			return nil, err
		}
		l.Entries, l.MyRef = []QSO{}, ""
	default:
		return nil, errors.New("unknown action")
	}
	if err := s.store.saveQSOs(); err != nil {
		*l = old
		return nil, fmt.Errorf("the contact could not be saved: %w", err)
	}
	return l, nil
}
