package main

import (
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Public data sources. None needs an account or a key.
var (
	nwsBase  = "https://api.weather.gov"
	swpcBase = "https://services.swpc.noaa.gov"
	solarURL = "https://www.hamqsl.com/solarxml.php"
	potaURL  = "https://api.pota.app/spot/activator"
	sotaURL  = "https://api-db2.sota.org.uk/api/spots/50/all/all"
	summits  = "https://api-db2.sota.org.uk/api/summits/"
	ntpHosts = []string{"time.windows.com:123", "time.nist.gov:123"}
)

// Feed is what the window gets: the last good data, its age, and any problem.
type Feed struct {
	Data    json.RawMessage `json:"data"`
	Fetched time.Time       `json:"fetched"`
	Key     string          `json:"key"`
	Error   string          `json:"error,omitempty"`
}

type feeds struct {
	dir    string
	client *http.Client
	mu     sync.Mutex
	locks  map[string]*sync.Mutex
	failed map[string]failure
}

type failure struct {
	at  time.Time
	key string
	msg string
}

func newFeeds(dir string) *feeds {
	d := filepath.Join(dir, "cache")
	os.MkdirAll(d, 0o755)
	return &feeds{dir: d, client: &http.Client{Timeout: 15 * time.Second}, locks: map[string]*sync.Mutex{}, failed: map[string]failure{}}
}

// get returns saved data while it is younger than maxAge, and otherwise loads
// it again. When loading fails it returns the saved copy with the error. key
// says what the data is for, so weather for another place is never shown.
func (f *feeds) get(name, key string, maxAge time.Duration, load func() (any, error)) Feed {
	f.mu.Lock()
	l := f.locks[name]
	if l == nil {
		l = &sync.Mutex{}
		f.locks[name] = l
	}
	f.mu.Unlock()
	l.Lock()
	defer l.Unlock()

	var saved Feed
	path := filepath.Join(f.dir, name+".json")
	if b, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(b, &saved) != nil || saved.Key != key {
			saved = Feed{}
		}
	}
	// A clock set back would otherwise make old data look fresh for good.
	if age := time.Since(saved.Fetched); saved.Data != nil && age >= 0 && age < maxAge {
		return saved
	}
	// Do not hammer a source that just failed.
	f.mu.Lock()
	x := f.failed[name]
	f.mu.Unlock()
	if x.key == key && time.Since(x.at) < 20*time.Second {
		saved.Error = x.msg
		return saved
	}
	v, err := load()
	if err == nil {
		var b []byte
		if b, err = json.Marshal(v); err == nil {
			f.mu.Lock()
			delete(f.failed, name)
			f.mu.Unlock()
			fresh := Feed{Data: b, Fetched: time.Now(), Key: key}
			saveJSON(path, fresh)
			return fresh
		}
	}
	saved.Key, saved.Error = key, plainError(err)
	f.mu.Lock()
	f.failed[name] = failure{time.Now(), key, saved.Error}
	f.mu.Unlock()
	return saved
}

type statusError struct {
	host string
	code int
}

func (e statusError) Error() string { return fmt.Sprintf("%s answered with error %d", e.host, e.code) }

func plainError(err error) string {
	var se statusError
	var ne net.Error
	switch {
	case errors.As(err, &se):
		return se.Error()
	case errors.As(err, &ne):
		return "no internet connection"
	}
	return err.Error()
}

func (f *feeds) fetch(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "HamFieldLauncher/"+version)
	r, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, statusError{req.URL.Host, r.StatusCode}
	}
	return io.ReadAll(io.LimitReader(r.Body, 8<<20))
}

func (f *feeds) fetchJSON(url string, v any) error {
	b, err := f.fetch(url)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("the data from %s was not in the expected form", strings.Split(url, "/")[2])
	}
	return nil
}

type Period struct {
	Name     string    `json:"name"`
	Start    time.Time `json:"startTime"`
	End      time.Time `json:"endTime"`
	Day      bool      `json:"isDaytime"`
	Temp     float64   `json:"temperature"`
	Unit     string    `json:"temperatureUnit"`
	Wind     string    `json:"windSpeed"`
	WindDir  string    `json:"windDirection"`
	Short    string    `json:"shortForecast"`
	Detailed string    `json:"detailedForecast"`
	Rain     struct {
		Value *float64 `json:"value"`
	} `json:"probabilityOfPrecipitation"`
}

type Alert struct {
	Event       string     `json:"event"`
	Severity    string     `json:"severity"`
	Headline    string     `json:"headline"`
	Description string     `json:"description"`
	Instruction string     `json:"instruction"`
	Area        string     `json:"areaDesc"`
	Onset       *time.Time `json:"onset"`
	Ends        *time.Time `json:"ends"`
	Expires     *time.Time `json:"expires"`
}

type Weather struct {
	Place  string   `json:"place"`
	Office string   `json:"office"`
	Alerts []Alert  `json:"alerts"`
	Hourly []Period `json:"hourly"`
	Daily  []Period `json:"daily"`
}

func coord(v float64) string {
	return strconv.FormatFloat(float64(int64(v*1e4+sign(v)*0.5))/1e4, 'f', -1, 64)
}

func sign(v float64) float64 {
	if v < 0 {
		return -1
	}
	return 1
}

func (f *feeds) weather(lat, lon float64) (any, error) {
	at := coord(lat) + "," + coord(lon)
	var pt struct {
		Properties struct {
			Cwa              string `json:"cwa"`
			Forecast         string `json:"forecast"`
			ForecastHourly   string `json:"forecastHourly"`
			RelativeLocation struct {
				Properties struct{ City, State string } `json:"properties"`
			} `json:"relativeLocation"`
		} `json:"properties"`
	}
	if err := f.fetchJSON(nwsBase+"/points/"+at, &pt); err != nil {
		var se statusError
		if errors.As(err, &se) && se.code == 404 {
			return nil, errors.New("the National Weather Service only covers the US and its territories")
		}
		return nil, err
	}
	p := pt.Properties
	w := Weather{Office: p.Cwa, Alerts: []Alert{}}
	if c := p.RelativeLocation.Properties; c.City != "" {
		w.Place = c.City + ", " + c.State
	}
	var wg sync.WaitGroup
	errs := make([]error, 3)
	wg.Add(3)
	go func() {
		defer wg.Done()
		var r struct {
			Features []struct {
				Properties Alert `json:"properties"`
			} `json:"features"`
		}
		errs[0] = f.fetchJSON(nwsBase+"/alerts/active?point="+at, &r)
		for _, x := range r.Features {
			w.Alerts = append(w.Alerts, x.Properties)
		}
	}()
	periods := func(i int, url string, max int, dst *[]Period) {
		defer wg.Done()
		var r struct {
			Properties struct {
				Periods []Period `json:"periods"`
			} `json:"properties"`
		}
		errs[i] = f.fetchJSON(url, &r)
		*dst = r.Properties.Periods
		if len(*dst) > max {
			*dst = (*dst)[:max]
		}
	}
	go periods(1, p.ForecastHourly, 48, &w.Hourly)
	go periods(2, p.Forecast, 14, &w.Daily)
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		for _, e := range errs {
			if e != nil {
				return nil, e
			}
		}
	}
	return w, nil
}

type Bands struct {
	Flux    string     `json:"flux"`
	Spots   string     `json:"spots"`
	A       string     `json:"a"`
	K       string     `json:"k"`
	XRay    string     `json:"xray"`
	Wind    string     `json:"wind"`
	Field   string     `json:"field"`
	Noise   string     `json:"noise"`
	Updated string     `json:"updated"`
	HF      []BandCond `json:"hf"`
	VHF     []BandCond `json:"vhf"`
}

type BandCond struct {
	Name  string `json:"name"`
	When  string `json:"when"`
	State string `json:"state"`
}

func (f *feeds) bands() (any, error) {
	b, err := f.fetch(solarURL)
	if err != nil {
		return nil, err
	}
	return parseSolar(b)
}

func parseSolar(b []byte) (*Bands, error) {
	var x struct {
		D struct {
			Updated string `xml:"updated"`
			Flux    string `xml:"solarflux"`
			A       string `xml:"aindex"`
			K       string `xml:"kindex"`
			XRay    string `xml:"xray"`
			Spots   string `xml:"sunspots"`
			Wind    string `xml:"solarwind"`
			Field   string `xml:"geomagfield"`
			Noise   string `xml:"signalnoise"`
			HF      []struct {
				Name  string `xml:"name,attr"`
				Time  string `xml:"time,attr"`
				State string `xml:",chardata"`
			} `xml:"calculatedconditions>band"`
			VHF []struct {
				Name  string `xml:"name,attr"`
				Loc   string `xml:"location,attr"`
				State string `xml:",chardata"`
			} `xml:"calculatedvhfconditions>phenomenon"`
		} `xml:"solardata"`
	}
	d := xml.NewDecoder(strings.NewReader(string(b)))
	d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
	if err := d.Decode(&x); err != nil || len(x.D.HF) == 0 {
		return nil, errors.New("the data from hamqsl.com was not in the expected form")
	}
	t := strings.TrimSpace
	out := &Bands{Flux: t(x.D.Flux), Spots: t(x.D.Spots), A: t(x.D.A), K: t(x.D.K), XRay: t(x.D.XRay), Wind: t(x.D.Wind), Field: t(x.D.Field), Noise: t(x.D.Noise), Updated: t(x.D.Updated)}
	for _, h := range x.D.HF {
		out.HF = append(out.HF, BandCond{h.Name, h.Time, t(h.State)})
	}
	for _, v := range x.D.VHF {
		out.VHF = append(out.VHF, BandCond{v.Name, strings.ReplaceAll(v.Loc, "_", " "), t(v.State)})
	}
	return out, nil
}

type SpaceWeather struct {
	R    string  `json:"r"`
	S    string  `json:"s"`
	G    string  `json:"g"`
	Kp   float64 `json:"kp"`
	KpAt string  `json:"kpAt"`
}

// space gets NOAA's blackout, radiation and storm levels, and the latest Kp.
func (f *feeds) space() (any, error) {
	type lvl struct {
		Scale *string `json:"Scale"`
	}
	var sc map[string]struct{ R, S, G lvl }
	if err := f.fetchJSON(swpcBase+"/products/noaa-scales.json", &sc); err != nil {
		return nil, err
	}
	now, ok := sc["0"]
	if !ok {
		return nil, errors.New("the data from NOAA was not in the expected form")
	}
	val := func(l lvl) string {
		if l.Scale == nil {
			return "?"
		}
		return *l.Scale
	}
	out := SpaceWeather{R: val(now.R), S: val(now.S), G: val(now.G)}
	var kp []struct {
		At string  `json:"time_tag"`
		Kp float64 `json:"Kp"`
	}
	if err := f.fetchJSON(swpcBase+"/products/noaa-planetary-k-index.json", &kp); err != nil {
		return nil, err
	}
	if n := len(kp); n > 0 {
		out.Kp, out.KpAt = kp[n-1].Kp, kp[n-1].At
	}
	return out, nil
}

type Spot struct {
	Time  time.Time `json:"time"`
	Call  string    `json:"call"`
	Freq  float64   `json:"freq"` // MHz
	Mode  string    `json:"mode"`
	Ref   string    `json:"ref"`
	Name  string    `json:"name"`
	Where string    `json:"where"`
	Note  string    `json:"note"`
	Lat   *float64  `json:"lat"`
	Lon   *float64  `json:"lon"`
	By    string    `json:"by"`   // who posted the spot
	Self  bool      `json:"self"` // the operator posted it
	Off   bool      `json:"off"`  // signed off
}

// loose reads a number that a source may send bare or in quotes.
type loose float64

func (l *loose) UnmarshalJSON(b []byte) error {
	v, _ := strconv.ParseFloat(strings.Trim(string(b), `" `), 64)
	*l = loose(v)
	return nil
}

func spotTime(s string) time.Time {
	s = strings.TrimSuffix(s, "Z")
	t, _ := time.Parse("2006-01-02T15:04:05", s)
	return t
}

// homeCall strips portable signs, so JK2CNV/2 and F/JK2CNV both give JK2CNV.
func homeCall(c string) string {
	best := ""
	for _, p := range strings.Split(clean(c), "/") {
		if len(p) > len(best) {
			best = p
		}
	}
	return best
}

var signedOff = regexp.MustCompile(`(?i)\bqrt\b`)

func (s Spot) finish() Spot {
	s.Self = s.By != "" && homeCall(s.By) == homeCall(s.Call)
	s.Off = signedOff.MatchString(s.Note)
	if s.Lat == nil || s.Lon == nil || *s.Lat == 0 && *s.Lon == 0 || math.Abs(*s.Lat) > 90 || math.Abs(*s.Lon) > 180 {
		s.Lat, s.Lon = nil, nil
	}
	return s
}

func (f *feeds) pota() (any, error) {
	var in []struct {
		Activator, Mode, Reference, Name, LocationDesc, Comments, SpotTime, Spotter string
		Frequency                                                                   loose
		Latitude, Longitude                                                         *float64
	}
	if err := f.fetchJSON(potaURL, &in); err != nil {
		return nil, err
	}
	out := []Spot{}
	for _, s := range in {
		out = append(out, Spot{Time: spotTime(s.SpotTime), Call: s.Activator, Freq: float64(s.Frequency) / 1000, Mode: s.Mode, Ref: s.Reference, Name: s.Name,
			Where: s.LocationDesc, Note: s.Comments, Lat: s.Latitude, Lon: s.Longitude, By: s.Spotter}.finish())
	}
	return out, nil
}

func (f *feeds) sota() (any, error) {
	var in []struct {
		TimeStamp, ActivatorCallsign, Callsign, SummitCode, SummitName, Mode, Comments, Type string
		Frequency                                                                            loose
	}
	if err := f.fetchJSON(sotaURL, &in); err != nil {
		return nil, err
	}
	var refs []string
	for _, s := range in {
		refs = append(refs, s.SummitCode)
	}
	at := f.summitPlaces(refs)
	out := []Spot{}
	for _, s := range in {
		if strings.EqualFold(s.Type, "test") {
			continue
		}
		x := Spot{Time: spotTime(s.TimeStamp), Call: s.ActivatorCallsign, Freq: float64(s.Frequency), Mode: strings.ToUpper(s.Mode), Ref: s.SummitCode, Name: s.SummitName, Note: s.Comments, By: s.Callsign}
		if p, ok := at[s.SummitCode]; ok {
			x.Lat, x.Lon = &p[0], &p[1]
		}
		x = x.finish()
		x.Off = x.Off || strings.EqualFold(s.Type, "qrt")
		out = append(out, x)
	}
	return out, nil
}

var summitCode = regexp.MustCompile(`^[A-Z0-9]{1,4}/[A-Z]{2}-\d{3}$`)

// summitPlaces gives the position of each summit. SOTA spots do not carry one,
// so each summit is looked up once and then kept on this PC.
func (f *feeds) summitPlaces(refs []string) map[string][2]float64 {
	path := filepath.Join(f.dir, "summits.json")
	known := map[string][2]float64{}
	loadJSON(path, &known)
	var mu sync.Mutex
	var wg sync.WaitGroup
	slots := make(chan struct{}, 4)
	stop := time.Now().Add(10 * time.Second) // the rest wait for the next minute
	asked, added := map[string]bool{}, false
	for _, r := range refs {
		mu.Lock()
		_, have := known[r]
		mu.Unlock()
		f.mu.Lock()
		skip := have || asked[r] || time.Since(f.failed["summit "+r].at) < time.Hour
		f.mu.Unlock()
		if skip || !summitCode.MatchString(r) {
			continue
		}
		asked[r] = true
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if time.Now().After(stop) {
				return
			}
			var s struct{ Latitude, Longitude *loose }
			if err := f.fetchJSON(summits+r, &s); err != nil || s.Latitude == nil || s.Longitude == nil {
				f.mu.Lock()
				f.failed["summit "+r] = failure{at: time.Now()}
				f.mu.Unlock()
				return
			}
			mu.Lock()
			known[r], added = [2]float64{float64(*s.Latitude), float64(*s.Longitude)}, true
			mu.Unlock()
		}()
	}
	wg.Wait()
	if added {
		saveJSON(path, known)
	}
	return known
}

// clockOffset asks a time server how far this PC's clock is off. A positive
// answer means the PC is slow.
func clockOffset(hosts []string) (time.Duration, error) {
	err := errors.New("no time server")
	for _, h := range hosts {
		var d time.Duration
		if d, err = sntp(h); err == nil {
			return d, nil
		}
	}
	return 0, err
}

const ntpEpoch = 2208988800 // seconds from 1900 to 1970

func sntp(host string) (time.Duration, error) {
	c, err := net.DialTimeout("udp", host, 3*time.Second)
	if err != nil {
		return 0, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(3 * time.Second))
	q := make([]byte, 48)
	q[0] = 0x23 // version 4, client
	t1 := time.Now()
	binary.BigEndian.PutUint64(q[40:], uint64(t1.UnixNano())) // echoed back
	if _, err := c.Write(q); err != nil {
		return 0, err
	}
	r := make([]byte, 48)
	n, err := c.Read(r)
	t4 := t1.Add(time.Since(t1))
	if err != nil {
		return 0, err
	}
	if n < 48 || r[0]&7 != 4 || r[1] == 0 || r[1] > 15 || r[0]>>6 == 3 || string(r[24:32]) != string(q[40:48]) {
		return 0, errors.New("the time server gave a bad answer")
	}
	ts := func(b []byte) time.Time {
		s, frac := binary.BigEndian.Uint32(b), binary.BigEndian.Uint32(b[4:])
		return time.Unix(int64(s)-ntpEpoch, int64(frac)*1e9>>32)
	}
	t2, t3 := ts(r[32:]), ts(r[40:])
	return (t2.Sub(t1) + t3.Sub(t4)) / 2, nil
}
