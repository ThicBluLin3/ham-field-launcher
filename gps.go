package main

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

// GPSPort is a COM port, with the name Windows gives its device.
type GPSPort struct {
	Port string `json:"port"`
	Name string `json:"name"`
}

// Fix is what a GPS receiver says. OffsetSeconds is how far this PC's clock is
// behind GPS time.
type Fix struct {
	Lat           float64 `json:"lat"`
	Lon           float64 `json:"lon"`
	Satellites    int     `json:"satellites"`
	SlowBySeconds float64 `json:"slowBySeconds"`
}

// serialPort gives no bytes and no error when nothing arrives for a moment.
type serialPort interface {
	Read([]byte) (int, error)
	Close() error
}

var (
	gpsBusy  sync.Mutex
	gpsBauds = []uint32{4800, 9600, 38400, 115200}

	errNoGPS = errors.New("no GPS data came from that port. Check that it is the GPS, and that no other program is using it")
	errNoFix = errors.New("the GPS works, but it has no position yet. Give it a clear view of the sky for a few minutes, then try again")
)

// readGPS opens a port the user chose, for as long as it takes to get a fix.
// It never tries ports by itself: opening the port of a radio interface can
// key the transmitter. The device's name has to be the one the user chose,
// because Windows can give its number to something else later.
func readGPS(want GPSPort, wait time.Duration) (Fix, error) {
	if !gpsBusy.TryLock() {
		return Fix{}, errors.New("the GPS is already being read")
	}
	defer gpsBusy.Unlock()
	ok := false
	for _, p := range serialPorts() {
		ok = ok || p == want
	}
	if !ok {
		return Fix{}, errors.New("the GPS is not plugged in, or is on another port now. Choose it again")
	}
	until := time.Now().Add(wait)
	for _, baud := range gpsBauds {
		p, err := openSerial(want.Port, baud)
		if err != nil {
			return Fix{}, err
		}
		fix, err := listenGPS(p, baud, 2500*time.Millisecond, until)
		p.Close()
		if err != errNoGPS {
			return fix, err
		}
	}
	return Fix{}, errNoGPS
}

// listenGPS reads one port at one speed. It gives up after quiet when no valid
// sentence has come, and at until when there is no fix.
func listenGPS(p serialPort, baud uint32, quiet time.Duration, until time.Time) (Fix, error) {
	var (
		fix             Fix
		line            []byte
		buf             = make([]byte, 256)
		start           = time.Now()
		last, burst     time.Time
		valid           bool
		fixes           int
		offset, nearest = 0.0, math.Inf(-1)
	)
	for {
		now := time.Now()
		if !valid && now.Sub(start) > quiet {
			return Fix{}, errNoGPS
		}
		if now.After(until) {
			if fixes > 0 {
				return fix, nil
			}
			return Fix{}, errNoFix
		}
		n, err := p.Read(buf)
		if err != nil {
			if valid {
				return Fix{}, errors.New("the GPS stopped answering")
			}
			return Fix{}, errNoGPS
		}
		if n == 0 {
			continue
		}
		// A receiver sends its sentences in one burst, starting just after the
		// second they belong to. So the burst's start is what to time.
		now = time.Now()
		if now.Sub(last) > 150*time.Millisecond {
			burst = now.Add(-time.Duration(n) * 10 * time.Second / time.Duration(baud))
		}
		last = now
		for _, c := range buf[:n] {
			if c == '$' {
				line = line[:0]
			}
			if c != '\r' && c != '\n' {
				if len(line) < 120 {
					line = append(line, c)
				}
				continue
			}
			f := nmea(string(line))
			line = line[:0]
			if f == nil {
				continue
			}
			valid = true
			if kind := f[0]; strings.HasSuffix(kind, "GGA") && len(f) > 7 {
				fix.Satellites, _ = strconv.Atoi(f[7])
			} else if strings.HasSuffix(kind, "RMC") {
				t, lat, lon, ok := parseRMC(f)
				if !ok {
					continue
				}
				at := burst
				if now.Sub(at) > time.Second {
					at = now
				}
				// Every delay makes the GPS look late, so the largest is the best.
				offset = foldWeeks(t.Sub(at)).Seconds()
				nearest = math.Max(nearest, offset)
				fix.Lat, fix.Lon, fix.SlowBySeconds = lat, lon, nearest
				if fixes++; fixes >= 3 {
					return fix, nil
				}
			}
		}
	}
}

// foldWeeks undoes the date error of old receivers, which are wrong by a
// multiple of 1024 weeks.
func foldWeeks(d time.Duration) time.Duration {
	const era = 1024 * 7 * 24 * time.Hour
	return d - time.Duration(math.Round(float64(d)/float64(era)))*era
}

// nmea splits a sentence into its fields, or gives nil when it is damaged.
func nmea(s string) []string {
	body, sum, ok := strings.Cut(strings.TrimPrefix(s, "$"), "*")
	if !ok || len(s) == 0 || s[0] != '$' || len(sum) != 2 {
		return nil
	}
	want, err := strconv.ParseUint(sum, 16, 8)
	if err != nil {
		return nil
	}
	var x byte
	for i := range len(body) {
		x ^= body[i]
	}
	if x != byte(want) {
		return nil
	}
	return strings.Split(body, ",")
}

// parseRMC reads the time, date and place. ok is false until there is a fix.
func parseRMC(f []string) (t time.Time, lat, lon float64, ok bool) {
	if len(f) < 10 || f[2] != "A" {
		return
	}
	clock, frac, _ := strings.Cut(f[1], ".")
	t, err := time.Parse("020106 150405", f[9]+" "+clock)
	if err != nil {
		return
	}
	if v, err := strconv.ParseFloat("0."+frac+"0", 64); err == nil {
		t = t.Add(time.Duration(v * float64(time.Second)))
	}
	lat, ok1 := degrees(f[3], f[4], "N", "S", 90)
	lon, ok2 := degrees(f[5], f[6], "E", "W", 180)
	return t, lat, lon, ok1 && ok2
}

// degrees reads 3944.3520,N: whole degrees, then two digits of minutes.
func degrees(v, side, plus, minus string, limit float64) (float64, bool) {
	whole, _, _ := strings.Cut(v, ".")
	if len(whole) < 3 || side != plus && side != minus {
		return 0, false
	}
	d, err1 := strconv.ParseFloat(whole[:len(whole)-2], 64)
	m, err2 := strconv.ParseFloat(v[len(whole)-2:], 64)
	d += m / 60
	if err1 != nil || err2 != nil || m >= 60 || d > limit || d < 0 {
		return 0, false
	}
	if side == minus {
		d = -d
	}
	return d, true
}
