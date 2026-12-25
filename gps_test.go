package main

import (
	"fmt"
	"io"
	"math"
	"strings"
	"testing"
	"time"
)

func sentence(body string) string {
	var x byte
	for i := range len(body) {
		x ^= body[i]
	}
	return fmt.Sprintf("$%s*%02X\r\n", body, x)
}

type fakePort struct {
	send func() string // what comes next, or "" for silence
}

func (f fakePort) Read(b []byte) (int, error) {
	s := f.send()
	if s == "" {
		time.Sleep(20 * time.Millisecond)
	}
	return copy(b, s), nil
}
func (fakePort) Close() error { return nil }

func TestGPS(t *testing.T) {
	read := func(send func() string) (Fix, error) {
		return listenGPS(fakePort{send}, 4800, 400*time.Millisecond, time.Now().Add(1500*time.Millisecond))
	}
	// A receiver 1024 weeks behind, on a PC whose clock is 90 seconds slow.
	burst := func(status string) func() string {
		var next time.Time
		return func() string {
			if time.Now().Before(next) {
				return ""
			}
			next = time.Now().Add(300 * time.Millisecond)
			g := time.Now().Add(90 * time.Second).Add(-1024 * 7 * 24 * time.Hour).UTC()
			return sentence("GPGGA,"+g.Format("150405.00")+",3944.3520,N,10459.4180,W,1,07,1.2,1609.0,M,,M,,") +
				sentence("GNRMC,"+g.Format("150405.000")+","+status+",3944.3520,N,10459.4180,W,0.0,0.0,"+g.Format("020106")+",,,A")
		}
	}
	fix, err := read(burst("A"))
	if err != nil || math.Abs(fix.Lat-39.7392) > 1e-4 || math.Abs(fix.Lon+104.9903) > 1e-4 || fix.Satellites != 7 {
		t.Fatal(fix, err)
	}
	if d := fix.SlowBySeconds; d < 88.9 || d > 91 {
		t.Errorf("clock offset %v", d)
	}
	if _, err := read(burst("V")); err != errNoFix {
		t.Error("without a fix:", err)
	}
	if _, err := read(func() string { return "" }); err != errNoGPS {
		t.Error("a silent port:", err)
	}
	if _, err := read(func() string { return "\x81\xfe$GPRMC,garbage*00\r\n" }); err != errNoGPS {
		t.Error("the wrong speed:", err)
	}
	if _, err := listenGPS(eofPort{}, 4800, time.Second, time.Now().Add(time.Second)); err != errNoGPS {
		t.Error("a port that fails:", err)
	}
	for _, bad := range []string{"", "$", "GPRMC*00", "$GPRMC,1", sentence("GPRMC,1") + "x"} {
		if nmea(bad) != nil {
			t.Errorf("%q was accepted", bad)
		}
	}
	for _, bad := range [][2]string{{"9144.0,", "N"}, {"3960.0", "N"}, {"", ""}, {"3944.3", "E"}, {"4.3", "N"}} {
		if _, ok := degrees(bad[0], bad[1], "N", "S", 90); ok {
			t.Errorf("%q was accepted", bad)
		}
	}
	if _, err := readGPS(GPSPort{"COM9", "not here"}, time.Second); err == nil {
		t.Error("a missing GPS was opened")
	}
}

type eofPort struct{}

func (eofPort) Read([]byte) (int, error) { return 0, io.EOF }
func (eofPort) Close() error             { return nil }

func TestPrivate(t *testing.T) {
	t.Setenv("USERNAME", "Pat Example")
	c := Settings{Callsign: "K0TST", Operator: "Test Op", Grid: "DM79mr"}
	in := `Get "https://api.weather.gov/points/39.7392,-104.9903": refused C:\Users\Pat Example\OneDrive - Big Agency\x.exe k0tst W1AW near DM79 by Test Op 0123456789abcdef0123456789abcdef0123 in dm79MR 39.7392`
	out := privateLog(in, c)
	for _, w := range []string{"39.73", "104.99", "points", "Pat", "Example", "Agency", "k0tst", "W1AW", "DM79", "dm79", "Test Op", "012345"} {
		if strings.Contains(out, w) {
			t.Errorf("%q is still in %q", w, out)
		}
	}
	if !strings.Contains(out, "api.weather.gov") || !strings.Contains(out, "x.exe") {
		t.Error("too much was removed:", out)
	}
	if s := private("flrig was updated from 2.0.11 to 2.0.13", c); s != "flrig was updated from 2.0.11 to 2.0.13" {
		t.Error(s)
	}
}
