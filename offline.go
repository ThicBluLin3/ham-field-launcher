package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// What the "Go offline" page saves before a trip, beyond the feeds: the list
// of POTA parks, and radar around the user's location.

var (
	parksURL = "https://pota.app/all_parks_ext.csv"
	parksMin = 1000 // a list shorter than this is a bad file
)

type Park struct {
	Ref   string   `json:"ref"`
	Name  string   `json:"name"`
	Where string   `json:"where"`
	Lat   float64  `json:"lat"`
	Lon   float64  `json:"lon"`
	Miles *float64 `json:"miles,omitempty"` // from the user
}

type parkList struct {
	Date  time.Time `json:"date"`
	Count int       `json:"count"`
}

type parkBook struct {
	dir  string
	busy sync.Mutex   // one download at a time
	file sync.RWMutex // the list is swapped under this
}

func (p *parkBook) path() string { return filepath.Join(p.dir, "parks.txt") }

func (p *parkBook) info() parkList {
	var l parkList
	if _, err := os.Stat(p.path()); err == nil {
		loadJSON(filepath.Join(p.dir, "parks.json"), &l)
	}
	return l
}

// load downloads the list of parks, unless the saved one is less than a day
// old. The saved list stays until the new one is complete.
func (p *parkBook) load() (parkList, error) {
	p.busy.Lock()
	defer p.busy.Unlock()
	old := p.info()
	if age := time.Since(old.Date); old.Count > 0 && age >= 0 && age < 24*time.Hour {
		return old, nil
	}
	req, err := http.NewRequest("GET", parksURL, nil)
	if err != nil {
		return old, err
	}
	req.Header.Set("User-Agent", "HamFieldLauncher/"+version)
	r, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return old, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return old, statusError{req.URL.Host, r.StatusCode}
	}
	if err := os.MkdirAll(p.dir, 0o755); err != nil {
		return old, err
	}
	tmp := p.path() + ".new"
	defer os.Remove(tmp)
	f, err := os.Create(tmp)
	if err != nil {
		return old, err
	}
	w := bufio.NewWriter(f)
	n, err := writeParks(io.LimitReader(r.Body, 64<<20), w)
	err = errors.Join(err, w.Flush(), f.Close())
	if err != nil {
		return old, err
	}
	if n < parksMin || n*2 < old.Count {
		return old, errors.New("the new list of parks was too short, so it was not used")
	}
	p.file.Lock()
	defer p.file.Unlock()
	if err := os.Rename(tmp, p.path()); err != nil {
		return old, err
	}
	l := parkList{time.Now(), n}
	return l, saveJSON(filepath.Join(p.dir, "parks.json"), l)
}

// writeParks keeps the active parks, one to a line: reference, name, places,
// latitude and longitude.
func writeParks(from io.Reader, to io.Writer) (int, error) {
	c := csv.NewReader(from)
	c.FieldsPerRecord = -1
	c.LazyQuotes = true
	bad := errors.New("the list of parks was not in the expected form")
	head, err := c.Read()
	if err != nil {
		return 0, readError(err, bad)
	}
	var at [6]int
	for i, k := range []string{"reference", "name", "active", "locationDesc", "latitude", "longitude"} {
		at[i] = slices.IndexFunc(head, func(h string) bool { return strings.TrimPrefix(h, "\ufeff") == k })
		if at[i] < 0 {
			return 0, bad
		}
	}
	n := 0
	for {
		v, err := c.Read()
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return n, readError(err, bad)
		}
		if len(v) <= slices.Max(at[:]) || v[at[2]] != "1" {
			continue
		}
		la, e1 := strconv.ParseFloat(v[at[4]], 64)
		lo, e2 := strconv.ParseFloat(v[at[5]], 64)
		if e1 != nil || e2 != nil {
			la, lo = 0, 0
		}
		num := func(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
		if _, err := io.WriteString(to, strings.Join([]string{plainLine(v[at[0]]), plainLine(v[at[1]]), plainLine(v[at[3]]), num(la), num(lo)}, "\t")+"\n"); err != nil {
			return n, err
		}
		n++
	}
}

func readError(err, bad error) error {
	var pe *csv.ParseError
	if errors.As(err, &pe) || err == io.EOF {
		return bad
	}
	return err
}

var parkRef = regexp.MustCompile(`^(?:([A-Z0-9]{1,4})-)?(\d{1,6})$`)

// find lists the parks that match q, which is a reference, its number, or words
// from the name or place. With a location the nearest come first, and an empty
// q gives those nearest.
func (p *parkBook) find(q string, lat, lon *float64) (map[string]any, error) {
	const most = 25
	q = strings.ToUpper(strings.TrimSpace(q))
	words := strings.Fields(q)
	country, number := "", ""
	if m := parkRef.FindStringSubmatch(q); m != nil {
		country, number = m[1], m[2]
		if country == "K" { // how US parks were numbered until 2024
			country = "US"
		}
	}
	out := []Park{}
	total := 0
	p.file.RLock()
	defer p.file.RUnlock()
	f, err := os.Open(p.path())
	if err != nil {
		return nil, errors.New("the list of parks is not saved on this PC yet")
	}
	defer f.Close()
	if q == "" && lat == nil {
		return map[string]any{"parks": out, "total": 0}, nil
	}
	order := func(a, b Park) int {
		if a.Miles != nil && b.Miles != nil && *a.Miles != *b.Miles {
			if *a.Miles < *b.Miles {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Ref, b.Ref)
	}
	for s := bufio.NewScanner(f); s.Scan(); {
		v := strings.Split(s.Text(), "\t")
		if len(v) != 5 {
			continue
		}
		if number != "" {
			c, n, _ := strings.Cut(v[0], "-")
			if strings.TrimLeft(n, "0") != strings.TrimLeft(number, "0") || country != "" && c != country {
				continue
			}
		} else {
			t := strings.ToUpper(v[0] + " " + v[1] + " " + v[2])
			if slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(t, w) }) {
				continue
			}
		}
		x := Park{Ref: v[0], Name: v[1], Where: v[2]}
		x.Lat, _ = strconv.ParseFloat(v[3], 64)
		x.Lon, _ = strconv.ParseFloat(v[4], 64)
		if lat != nil {
			d := math.Inf(1)
			if x.Lat != 0 || x.Lon != 0 {
				d = milesBetween(*lat, *lon, x.Lat, x.Lon)
			}
			x.Miles = &d
		}
		total++
		i, _ := slices.BinarySearchFunc(out, x, order)
		if i < most {
			out = slices.Insert(out, i, x)
			out = out[:min(len(out), most)]
		}
	}
	for i := range out {
		if out[i].Miles != nil && math.IsInf(*out[i].Miles, 1) {
			out[i].Miles = nil // its place is not listed
		}
	}
	return map[string]any{"parks": out, "total": total}, nil
}

func milesBetween(la1, lo1, la2, lo2 float64) float64 {
	const r = math.Pi / 180
	h := func(x float64) float64 { s := math.Sin(x * r / 2); return s * s }
	a := h(la2-la1) + math.Cos(la1*r)*math.Cos(la2*r)*h(lo2-lo1)
	return 3958.8 * 2 * math.Asin(math.Sqrt(min(1, a)))
}

// radarCovers is a rough box around the 48 contiguous states.
func radarCovers(lat, lon float64) bool { return lat > 23 && lat < 50.5 && lon > -126 && lon < -65 }

// tileAt gives the square of a radar picture that a place is in.
func tileAt(lat, lon float64, z int) (x, y int) {
	n := float64(int(1) << z)
	l := lat * math.Pi / 180
	return int((lon + 180) / 360 * n), int((1 - math.Asinh(math.Tan(l))/math.Pi) / 2 * n)
}

// saveRadar saves the newest radar picture around a place, at the sizes the
// Weather page shows when it opens and a step or two farther out.
func (f *feeds) saveRadar(lat, lon float64) error {
	if !radarCovers(lat, lon) {
		return errors.New("radar covers only the 48 contiguous states")
	}
	info := f.get("radar", "", 2*time.Minute, f.radarInfo)
	if info.Error != "" {
		return errors.New(info.Error)
	}
	var v struct{ Valid time.Time }
	if err := json.Unmarshal(info.Data, &v); err != nil {
		return err
	}
	stamp := v.Valid.UTC().Format(radarStamp)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var first error
	for z, reach := range map[int][2]int{5: {1, 1}, 6: {3, 2}, 7: {3, 2}} {
		x0, y0 := tileAt(lat, lon, z)
		for x := x0 - reach[0]; x <= x0+reach[0]; x++ {
			for y := y0 - reach[1]; y <= y0+reach[1]; y++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					if _, err := f.radarSquare(stamp, z, x, y); err != nil {
						mu.Lock()
						first = err
						mu.Unlock()
					}
				}()
			}
		}
	}
	wg.Wait()
	return first
}

// radarNear is the time of the newest saved picture that covers a place.
func (f *feeds) radarNear(lat, lon float64) *time.Time {
	x, y := tileAt(lat, lon, 7)
	for _, d := range f.radarSaved() {
		if _, err := os.Stat(f.radarFile(d, 7, x, y)); err == nil {
			if t, err := time.Parse(radarStamp, d); err == nil {
				return &t
			}
		}
	}
	return nil
}

func (s *server) location() (lat, lon *float64) {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	return s.store.Conf.Settings.Lat, s.store.Conf.Settings.Lon
}

func (s *server) offlineRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/offline", s.free(func(r *http.Request) (any, error) {
		out := map[string]any{"parks": s.parks.info(), "metered": meteredNetwork(), "radar": nil, "radarHere": false}
		if la, lo := s.location(); la != nil && lo != nil {
			out["radar"], out["radarHere"] = s.feeds.radarNear(*la, *lo), radarCovers(*la, *lo)
		}
		return out, nil
	}))
	m.HandleFunc("POST /api/offline/radar", s.free(func(r *http.Request) (any, error) {
		la, lo := s.location()
		if la == nil || lo == nil {
			return nil, errors.New("set your location first")
		}
		return nil, s.feeds.saveRadar(*la, *lo)
	}))
	m.HandleFunc("POST /api/offline/parks", s.free(func(r *http.Request) (any, error) {
		l, err := s.parks.load()
		if err != nil {
			return nil, errors.New(plainError(err))
		}
		return l, nil
	}))
	m.HandleFunc("GET /api/parks/find", s.free(func(r *http.Request) (any, error) {
		la, lo := s.location()
		if lo == nil {
			la = nil
		}
		return s.parks.find(r.URL.Query().Get("q"), la, lo)
	}))
}
