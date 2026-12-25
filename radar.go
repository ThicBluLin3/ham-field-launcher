package main

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"time"
)

// NWS radar, combined for the whole contiguous US every 5 minutes by the Iowa
// Environmental Mesonet at Iowa State University.
var radarBase = "https://mesonet.agron.iastate.edu"

const radarStamp = "200601021504"

var radarSlots = make(chan struct{}, 4)

func (f *feeds) radarInfo() (any, error) {
	var in struct {
		Meta struct {
			Valid time.Time `json:"valid"`
		} `json:"meta"`
	}
	if err := f.fetchJSON(radarBase+"/data/gis/images/4326/USCOMP/n0q_0.json", &in); err != nil {
		return nil, err
	}
	if in.Meta.Valid.IsZero() {
		return nil, errors.New("the radar service did not say how old its picture is")
	}
	f.pruneRadar(in.Meta.Valid)
	return map[string]time.Time{"valid": in.Meta.Valid.UTC().Truncate(5 * time.Minute)}, nil
}

var radarDir = regexp.MustCompile(`^\d{12}$`)

// pruneRadar drops pictures more than three hours older than the newest. What
// is left is what shows when there is no internet.
func (f *feeds) pruneRadar(newest time.Time) {
	limit := newest.UTC().Add(-3 * time.Hour).Format(radarStamp)
	l, _ := os.ReadDir(filepath.Join(f.dir, "radar"))
	for _, d := range l {
		if radarDir.MatchString(d.Name()) && d.Name() < limit {
			os.RemoveAll(filepath.Join(f.dir, "radar", d.Name()))
		}
	}
}

// radarTile serves one square of a radar picture. A picture for a given time
// never changes, so each square is downloaded once.
func (f *feeds) radarTile(w http.ResponseWriter, r *http.Request) {
	at, err := time.Parse(radarStamp, r.PathValue("at"))
	var n [3]int
	for i, k := range []string{"z", "x", "y"} {
		v, err2 := strconv.Atoi(r.PathValue(k))
		if err2 != nil {
			err = err2
		}
		n[i] = v
	}
	if err != nil || at.Minute()%5 != 0 || n[0] < 2 || n[0] > 8 || min(n[1], n[2]) < 0 || max(n[1], n[2]) >= 1<<n[0] {
		http.Error(w, "no such radar picture", http.StatusBadRequest)
		return
	}
	b, err := f.radarSquare(at.Format(radarStamp), n[0], n[1], n[2])
	if err != nil {
		http.Error(w, plainError(err), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "private, max-age=10800, immutable")
	w.Write(b)
}

func (f *feeds) radarFile(stamp string, z, x, y int) string {
	return filepath.Join(f.dir, "radar", stamp, fmt.Sprintf("%d-%d-%d.png", z, x, y))
}

// radarSquare gives one square of a picture, from this PC when it is saved.
func (f *feeds) radarSquare(stamp string, z, x, y int) ([]byte, error) {
	path := f.radarFile(stamp, z, x, y)
	b, err := os.ReadFile(path)
	if err == nil {
		return b, nil
	}
	radarSlots <- struct{}{}
	url := fmt.Sprintf("%s/c/tile.py/1.0.0/ridge::USCOMP-N0Q-%s/%d/%d/%d.png", radarBase, stamp, z, x, y)
	b, err = f.fetch(url)
	var busy statusError
	if errors.As(err, &busy) && (busy.code == 429 || busy.code == 503) {
		time.Sleep(1500 * time.Millisecond)
		b, err = f.fetch(url)
	}
	<-radarSlots
	if err == nil && !bytes.HasPrefix(b, []byte("\x89PNG")) {
		err = errors.New("the radar service sent something that is not a picture")
	}
	if err != nil {
		log.Printf("radar %s %d/%d/%d: %v", stamp, z, x, y, err)
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
		// Written beside and moved, so two requests cannot leave half a file.
		tmp := path + "." + newID()
		if os.WriteFile(tmp, b, 0o644) != nil || os.Rename(tmp, path) != nil {
			os.Remove(tmp)
		}
	}
	return b, nil
}

// radarSaved lists the times of the pictures kept on this PC, newest first.
func (f *feeds) radarSaved() []string {
	out := []string{}
	l, _ := os.ReadDir(filepath.Join(f.dir, "radar"))
	for _, d := range l {
		if radarDir.MatchString(d.Name()) {
			out = append(out, d.Name())
		}
	}
	slices.Reverse(out)
	return out
}
