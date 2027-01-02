package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

type Settings struct {
	Callsign  string   `json:"callsign"`
	Operator  string   `json:"operator"`
	Grid      string   `json:"grid"`
	Lat       *float64 `json:"lat"`
	Lon       *float64 `json:"lon"`
	Theme     string   `json:"theme"`
	Sound     bool     `json:"sound"`
	Updates   string   `json:"updates"`   // "auto", or "manual"
	KeepOld   bool     `json:"keepOld"`   // do not update the launcher itself
	KeepCalls bool     `json:"keepCalls"` // do not update the callsign lists every week
	Guide     Guide    `json:"guide"`
	GPS       GPSPort  `json:"gps"` // the receiver the user chose
}

// Guide is what the user answered on the Getting started page.
type Guide struct {
	License string          `json:"license"`
	Uses    []string        `json:"uses"`
	Radio   string          `json:"radio"`
	Rig     string          `json:"rig"`    // radio model, for Radio setup
	Box     string          `json:"box"`    // sound interface, for Radio setup
	Done    map[string]bool `json:"done"`   // steps ticked by hand
	Hidden  bool            `json:"hidden"` // not in the menu
}

// ProgramEdit is what the user changed about one program.
type ProgramEdit struct {
	ID     string   `json:"id"`
	Name   string   `json:"name,omitempty"` // custom programs only
	Path   string   `json:"path"`
	Args   string   `json:"args"`
	Dir    string   `json:"dir"`
	Kits   []string `json:"kits"`
	Hidden bool     `json:"hidden"`
	Custom bool     `json:"custom"`
}

type Channel struct {
	Name string `json:"name"`
	Freq string `json:"freq"`
	Tone string `json:"tone"`
	Note string `json:"note"`
}

type Checklist struct {
	Name  string   `json:"name"`
	Items []string `json:"items"`
	Done  []bool   `json:"done"`
}

type Config struct {
	Settings   Settings      `json:"settings"`
	Programs   []ProgramEdit `json:"programs"`
	Channels   []Channel     `json:"channels"`
	Checklists []Checklist   `json:"checklists"`
	RadioTips  []RadioTips   `json:"clubs"`
}

// RadioTips are radio setups from a club's file. Version 0.6.0 could add such
// files. The channels and checklists in them are now the user's own, and these
// stay on the Radio setup page until the user removes them.
type RadioTips struct {
	ID     string `json:"id"`
	Name   string `json:"name"` // of the club
	Setups []struct {
		Radio string      `json:"radio"` // ids from web/rigs.js
		Box   string      `json:"box"`   // empty: any sound interface
		Set   [][2]string `json:"set"`   // menu, value
		Note  string      `json:"note"`
	} `json:"setups"`
}

type NetEntry struct {
	ID      string    `json:"id"`
	Time    time.Time `json:"time"`
	From    string    `json:"from"`
	FromMsg string    `json:"fromMsg"`
	To      string    `json:"to"`
	ToMsg   string    `json:"toMsg"`
	Text    string    `json:"text"`
}

type NetLog struct {
	Incident string     `json:"incident"`
	Net      string     `json:"net"`
	Period   string     `json:"period"`
	Operator string     `json:"operator"`
	UTC      bool       `json:"utc"`
	Entries  []NetEntry `json:"entries"`
}

type QSO struct {
	ID       string    `json:"id"`
	Time     time.Time `json:"time"`
	Call     string    `json:"call"`
	Freq     string    `json:"freq"` // MHz
	Band     string    `json:"band"`
	Mode     string    `json:"mode"`
	Sent     string    `json:"sent"`
	Rcvd     string    `json:"rcvd"`
	TheirRef string    `json:"theirRef"`
	Notes    string    `json:"notes"`
	// Copied from the log's heading when the contact is saved, so changing
	// parks mid-log does not rewrite earlier contacts.
	Program string `json:"program"`
	MyRef   string `json:"myRef"`
	MyCall  string `json:"myCall"`
	MyGrid  string `json:"myGrid"`
}

type QSOLog struct {
	Program string `json:"program"` // POTA or empty
	MyRef   string `json:"myRef"`
	Entries []QSO  `json:"entries"`
}

type Store struct {
	mu    sync.Mutex
	dir   string
	Conf  Config
	Net   NetLog
	QSOs  QSOLog
	Forms FormBook
}

func openStore(dir string) (*Store, error) {
	s := &Store{dir: dir}
	s.Conf.Settings.Theme = "day"
	for name, v := range map[string]any{"settings.json": &s.Conf, "netlog.json": &s.Net, "contacts.json": &s.QSOs, "forms.json": &s.Forms} {
		if err := loadJSON(filepath.Join(dir, name), v); err != nil {
			return nil, err
		}
	}
	if s.Conf.Checklists == nil {
		s.Conf.Checklists = defaultChecklists()
	}
	s.dropSOTA()
	s.Conf.RadioTips = slices.DeleteFunc(orEmpty(s.Conf.RadioTips), func(t RadioTips) bool { return len(t.Setups) == 0 })
	if s.Net.Entries == nil {
		s.Net.Entries = []NetEntry{}
	}
	if s.QSOs.Entries == nil {
		s.QSOs.Entries = []QSO{}
		if s.QSOs.Program == "" {
			s.QSOs.Program = "POTA"
		}
	}
	s.Forms.Forms = orEmpty(s.Forms.Forms)
	if s.Conf.Settings.Updates != "auto" {
		s.Conf.Settings.Updates = "manual"
	}
	return s, nil
}

// dropSOTA tidies up after versions before 0.6.0, which also covered Summits on
// the Air. It removes their starter checklist unless the user changed it.
// Contacts that were already logged stay.
func (s *Store) dropSOTA() {
	s.Conf.Checklists = slices.DeleteFunc(s.Conf.Checklists, func(l Checklist) bool {
		return l.Name == "SOTA" && len(l.Items) == 10 && l.Items[0] == "Summit reference and activation zone checked" && l.Items[8] == "Alert posted on SOTAwatch"
	})
	if s.QSOs.Program == "SOTA" {
		s.QSOs.Program, s.QSOs.MyRef = "", ""
	}
}

// loadJSON reads a file, and falls back to its previous copy when a power cut
// left the current one unreadable.
func loadJSON(path string, v any) error {
	b, err := os.ReadFile(path)
	if err == nil && json.Unmarshal(b, v) == nil {
		return nil
	}
	missing := errors.Is(err, os.ErrNotExist)
	if old, err2 := os.ReadFile(path + ".bak"); err2 == nil && json.Unmarshal(old, v) == nil {
		return nil
	}
	if missing {
		return nil
	}
	return fmt.Errorf("%s is damaged. Move it somewhere safe, then start again", path)
}

// saveJSON writes beside the old file and swaps it in, so a power cut never
// leaves half a log.
func saveJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if err2 := f.Close(); err == nil {
		err = err2
	}
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil && json.Valid(old) {
		os.WriteFile(path+".bak", old, 0o644)
	}
	return os.Rename(tmp, path)
}

func (s *Store) saveConf() error { return saveJSON(filepath.Join(s.dir, "settings.json"), s.Conf) }
func (s *Store) saveNet() error  { return saveJSON(filepath.Join(s.dir, "netlog.json"), s.Net) }
func (s *Store) saveQSOs() error { return saveJSON(filepath.Join(s.dir, "contacts.json"), s.QSOs) }

// archive keeps a dated copy of a log before the user starts a new one.
func (s *Store) archive(name string, v any) error {
	d := filepath.Join(s.dir, "old logs")
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	return saveJSON(filepath.Join(d, name+" "+time.Now().UTC().Format("2006-01-02 150405")+"Z.json"), v)
}

func defaultChecklists() []Checklist {
	mk := func(name string, items ...string) Checklist {
		return Checklist{Name: name, Items: items, Done: make([]bool, len(items))}
	}
	return []Checklist{
		mk("RACES", "Activation confirmed by the served agency or EC", "ID badge and vest", "Radio, mic, spare handheld", "Antennas, coax, adapters", "Batteries charged, power supply, fuses", "Laptop charged, USB cables, sound interface", say("PC clock checked"), "ICS-213, ICS-214 and ICS-309 forms, pens", "Local frequency list loaded", "Winlink and flmsg message tested before leaving", "Water, food, medication, weather gear", "Check in with net control"),
		mk("POTA", "Park reference checked on pota.app", "Park open, permit and hours checked", "Radio, mic or key", "Antenna, mast, coax, ground stakes", "Battery charged", "Laptop charged, clock checked", "Activation scheduled or spotted", "Paper log as backup", "Water, sun and bug protection", "Site left clean"),
	}
}
