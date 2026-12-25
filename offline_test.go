package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

const parksHead = "\"reference\",\"name\",\"active\",\"entityId\",\"locationDesc\",\"latitude\",\"longitude\",\"grid\"\n"

func TestParks(t *testing.T) {
	var file string
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++; w.Write([]byte(file)) }))
	defer srv.Close()
	defer func(u string, n int) { parksURL, parksMin = u, n }(parksURL, parksMin)
	parksURL, parksMin = srv.URL, 4
	s, call := newTest(t)
	if c, b := call("GET", "/api/parks/find?q=x", ""); c == 200 || !strings.Contains(b, "not saved") {
		t.Error(c, b)
	}
	for _, bad := range []string{"", "<html>no</html>", parksHead, parksHead + "\"US-0001\",\"A\",\"1\",\"291\",\"US-ME\",\"1\",\"1\",\"x\"\n"} {
		file = bad
		if c, b := call("POST", "/api/offline/parks", "{}"); c == 200 {
			t.Errorf("accepted %q: %s", bad, b)
		}
	}
	file = parksHead + `"US-0001","Acadia National Park","1","291","US-ME","44.31","-68.2034","FN54vh"
"US-0002","Closed Park","0","291","US-TN","36","-83","x"
"US-0680","Panther ""Creek""` + "\t" + `State Park","1","291","US-TN","36.2","-83.4","x"
"US-0700","Far State Park","1","291","US-TN","35.1","-89.9","x"
"CA-0680","Panther Lake","1","1","CA-ON","0","0","x"
`
	if c, b := call("POST", "/api/offline/parks", "{}"); c != 200 || !strings.Contains(b, `"count":4`) {
		t.Fatal(c, b)
	}
	n := hits
	call("POST", "/api/offline/parks", "{}") // a day has not passed
	if hits != n {
		t.Error("the list was downloaded again")
	}
	refs := func(q string) string {
		_, b := call("GET", "/api/parks/find?q="+q, "")
		var v struct{ Parks []Park }
		if err := json.Unmarshal([]byte(b), &v); err != nil {
			t.Fatal(err, b)
		}
		out := ""
		for _, p := range v.Parks {
			out += p.Ref + " "
		}
		return out
	}
	for q, want := range map[string]string{"": "", "panther+tn": "US-0680 ", "K-0680": "US-0680 ", "us-680": "US-0680 ", "0680": "CA-0680 US-0680 ", "closed": "", "state+park": "US-0680 US-0700 ", "%22creek%22": "US-0680 "} {
		if got := refs(q); got != want {
			t.Errorf("%q gave %q, want %q", q, got, want)
		}
	}
	la, lo := 35.0, -90.0
	s.store.Conf.Settings.Lat, s.store.Conf.Settings.Lon = &la, &lo
	if got := refs(""); got != "US-0700 US-0680 US-0001 CA-0680 " {
		t.Errorf("nearest first gave %q", got)
	}
	if d := milesBetween(36.2, -83.4, 44.31, -68.2034); d < 965 || d > 1005 {
		t.Errorf("%f miles", d)
	}
	b, _ := os.ReadFile(s.parks.path())
	if strings.Count(string(b), "\n") != 4 || strings.Contains(string(b), "Closed") {
		t.Errorf("%s", b)
	}
}

func TestSaveRadar(t *testing.T) {
	var up atomic.Bool
	up.Store(true)
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			w.WriteHeader(500)
		} else if strings.HasSuffix(r.URL.Path, "n0q_0.json") {
			fmt.Fprint(w, `{"meta":{"valid":"2026-12-25T09:05:00Z"}}`)
		} else {
			hits.Add(1)
			w.Write([]byte("\x89PNG tile"))
		}
	}))
	defer srv.Close()
	defer func(o string) { radarBase = o }(radarBase)
	radarBase = srv.URL
	s, call := newTest(t)
	if c, _ := call("POST", "/api/offline/radar", "{}"); c == 200 {
		t.Error("saved radar for no place")
	}
	la, lo := 39.7, -105.0
	s.store.Conf.Settings.Lat, s.store.Conf.Settings.Lon = &la, &lo
	if c, b := call("POST", "/api/offline/radar", "{}"); c != 200 || hits.Load() != 9+35+35 {
		t.Error(c, b, hits.Load())
	}
	if x, y := tileAt(la, lo, 7); x != 26 || y != 48 {
		t.Errorf("Denver is in square %d, %d", x, y)
	}
	up.Store(false)
	if c, _ := call("GET", "/api/radar/tile/202612250905/7/26/48", ""); c != 200 {
		t.Error("the saved square did not show offline")
	}
	if _, b := call("GET", "/api/offline", ""); !strings.Contains(b, `"radar":"2026-12-25T09:05:00Z"`) || !strings.Contains(b, `"radarHere":true`) {
		t.Error(b)
	}
	la = 21.3
	lo = -157.8
	if c, b := call("POST", "/api/offline/radar", "{}"); c == 200 || !strings.Contains(b, "48") {
		t.Error(c, b)
	}
}
