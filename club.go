package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ClubFile is what a club shares: information only. There is deliberately no
// place in it for a program, a path or a command, and a file with anything
// else in it is refused.
type ClubFile struct {
	Format     string      `json:"format"`
	Version    int         `json:"version"`
	ID         string      `json:"id"`   // stays the same when the club updates its file
	Name       string      `json:"name"` // of the club
	By         string      `json:"by"`
	About      string      `json:"about"`
	Link       string      `json:"link"`
	Made       string      `json:"made"` // 2026-12-25
	Channels   []Channel   `json:"channels"`
	Checklists []ClubList  `json:"checklists"`
	Setups     []ClubSetup `json:"setups"`
}

type ClubList struct {
	Name  string   `json:"name"`
	Items []string `json:"items"`
}

// ClubSetup is what the club found out about one radio.
type ClubSetup struct {
	Radio string      `json:"radio"` // ids from web/rigs.js
	Box   string      `json:"box"`   // empty: any sound interface
	Set   [][2]string `json:"set"`   // menu, value
	Note  string      `json:"note"`
}

// Club is a file that was added. Its channels and checklists sit with the
// user's own, marked with its id.
type Club struct {
	ID     string      `json:"id"`
	Name   string      `json:"name"`
	By     string      `json:"by"`
	About  string      `json:"about"`
	Link   string      `json:"link"`
	Made   string      `json:"made"`
	Setups []ClubSetup `json:"setups"`
}

const (
	clubFormat  = "lets-play-radio-club"
	clubVersion = 1
	clubSize    = 256 << 10
)

var (
	clubID = regexp.MustCompile(`^[a-z0-9]{8,40}$`)
	rigID  = regexp.MustCompile(`^[a-z0-9]{1,20}$`)
)

// readClub reads a file someone else made, so it trusts nothing in it.
func readClub(text string) (ClubFile, error) {
	var c ClubFile
	if len(text) > clubSize {
		return c, errors.New("that file is too large to be a club file")
	}
	b := bytes.TrimPrefix([]byte(text), []byte("\xef\xbb\xbf"))
	var head struct {
		Format  string `json:"format"`
		Version int    `json:"version"`
	}
	if json.Unmarshal(b, &head) != nil || head.Format != clubFormat {
		return c, errors.New("that is not a club file")
	}
	if head.Version > clubVersion {
		return c, errors.New("that club file was made with a newer version. Update the launcher first")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil {
		return ClubFile{}, errors.New("that club file holds something it should not, so it was not opened")
	}
	if err := c.check(); err != nil {
		return ClubFile{}, err
	}
	return c, nil
}

func (c *ClubFile) check() error {
	var bad error
	text := func(what string, s *string, most int) {
		*s = plainLine(*s)
		if n := utf8.RuneCountInString(*s); n > most && bad == nil {
			bad = fmt.Errorf("%s is too long: %d characters, and %d is the most", what, n, most)
		}
	}
	count := func(what string, n, most int) {
		if n > most && bad == nil {
			bad = fmt.Errorf("there are too many %s: %d, and %d is the most", what, n, most)
		}
	}
	need := func(ok bool, what string) {
		if !ok && bad == nil {
			bad = errors.New(what)
		}
	}
	c.Format, c.Version = clubFormat, clubVersion
	need(clubID.MatchString(c.ID), "the club file has no proper id")
	text("the club's name", &c.Name, 80)
	need(c.Name != "", "the club's name is missing")
	text("the maker's name", &c.By, 80)
	text("the description", &c.About, 600)
	text("the link", &c.Link, 300)
	if c.Link != "" {
		u, err := url.Parse(c.Link)
		need(err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil, "the club's link must start with https://")
	}
	if _, err := time.Parse("2006-01-02", c.Made); err != nil {
		c.Made = ""
	}
	count("channels", len(c.Channels), 500)
	count("checklists", len(c.Checklists), 20)
	count("radio setups", len(c.Setups), 40)
	if bad != nil {
		return bad
	}
	for i := range c.Channels {
		v := &c.Channels[i]
		v.Club = ""
		text("a channel's name", &v.Name, 80)
		text("a channel's frequency", &v.Freq, 40)
		text("a channel's tone", &v.Tone, 40)
		text("a channel's note", &v.Note, 200)
		need(v.Name != "" && v.Freq != "", "a channel has no name or frequency")
	}
	for i := range c.Checklists {
		v := &c.Checklists[i]
		text("a checklist's name", &v.Name, 80)
		need(v.Name != "" && len(v.Items) > 0, "a checklist has no name or is empty")
		count("lines in a checklist", len(v.Items), 100)
		for j := range v.Items {
			text("a line in a checklist", &v.Items[j], 200)
		}
		v.Items = slices.DeleteFunc(v.Items, func(s string) bool { return s == "" })
	}
	for i := range c.Setups {
		v := &c.Setups[i]
		need(rigID.MatchString(v.Radio) && (v.Box == "" || rigID.MatchString(v.Box)), "a radio setup names no radio")
		count("settings for a radio", len(v.Set), 60)
		for j := range v.Set {
			text("a radio menu", &v.Set[j][0], 80)
			text("a radio setting", &v.Set[j][1], 80)
		}
		text("a radio note", &v.Note, 1000)
		need(len(v.Set) > 0 || v.Note != "", "a radio setup is empty")
	}
	need(len(c.Channels)+len(c.Checklists)+len(c.Setups) > 0, "the club file is empty. Choose at least one channel, checklist or radio setup")
	return bad
}

// plainLine drops line breaks, and the invisible characters that can make text
// look like something else.
func plainLine(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// clubPreview is what the user sees before saying yes.
type clubPreview struct {
	File ClubFile `json:"file"`
	Have *Club    `json:"have"` // the same club's older file
	Same int      `json:"same"` // channels the user already has
}

func (c *Config) previewClub(f ClubFile) clubPreview {
	p := clubPreview{File: f}
	if i := c.clubAt(f.ID); i >= 0 {
		have := c.Clubs[i]
		p.Have = &have
	}
	for _, ch := range f.Channels {
		if c.ownChannel(ch) {
			p.Same++
		}
	}
	return p
}

func (c *Config) clubAt(id string) int {
	return slices.IndexFunc(c.Clubs, func(x Club) bool { return x.ID == id })
}

func (c *Config) ownChannel(ch Channel) bool {
	return slices.ContainsFunc(c.Channels, func(x Channel) bool {
		return x.Club == "" && strings.EqualFold(x.Name, ch.Name) && x.Freq == ch.Freq && x.Tone == ch.Tone
	})
}

// removeClub takes out what a club's file added, and nothing of the user's.
func (c *Config) removeClub(id string) {
	c.Clubs = slices.DeleteFunc(slices.Clone(c.Clubs), func(x Club) bool { return x.ID == id })
	c.Channels = slices.DeleteFunc(slices.Clone(c.Channels), func(x Channel) bool { return x.Club == id })
	c.Checklists = slices.DeleteFunc(slices.Clone(c.Checklists), func(x Checklist) bool { return x.Club == id })
}

// addClub puts a checked file in, in place of the same club's older one.
func (c *Config) addClub(f ClubFile) error {
	if c.clubAt(f.ID) < 0 && len(c.Clubs) >= 20 {
		return errors.New("there are already 20 club files. Remove one first")
	}
	c.removeClub(f.ID)
	c.Clubs = append(c.Clubs, Club{f.ID, f.Name, f.By, f.About, f.Link, f.Made, orEmpty(f.Setups)})
	for _, ch := range f.Channels {
		if !c.ownChannel(ch) {
			ch.Club = f.ID
			c.Channels = append(c.Channels, ch)
		}
	}
	for _, l := range f.Checklists {
		c.Checklists = append(c.Checklists, Checklist{Name: l.Name, Items: l.Items, Done: make([]bool, len(l.Items)), Club: f.ID})
	}
	return nil
}

func (s *server) clubRoutes(m *http.ServeMux) {
	conf := func() *Config { return &s.store.Conf }
	all := func() any {
		return map[string]any{"clubs": orEmpty(conf().Clubs), "channels": orEmpty(conf().Channels), "checklists": orEmpty(conf().Checklists)}
	}
	read := func(r *http.Request) (ClubFile, error) {
		var v struct{ Text string }
		if err := body(r, &v); err != nil {
			return ClubFile{}, errors.New("that file is too large to be a club file")
		}
		return readClub(v.Text)
	}
	m.HandleFunc("POST /api/club/look", s.api(func(r *http.Request) (any, error) {
		f, err := read(r)
		if err != nil {
			return nil, err
		}
		return conf().previewClub(f), nil
	}))
	m.HandleFunc("POST /api/club/add", s.api(func(r *http.Request) (any, error) {
		f, err := read(r)
		if err != nil {
			return nil, err
		}
		if err := conf().addClub(f); err != nil {
			return nil, err
		}
		return all(), s.store.saveConf()
	}))
	m.HandleFunc("POST /api/club/remove", s.api(func(r *http.Request) (any, error) {
		var v struct{ ID string }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		if conf().clubAt(v.ID) < 0 {
			return nil, errors.New("that club file is not here any more")
		}
		conf().removeClub(v.ID)
		return all(), s.store.saveConf()
	}))
	// make checks the user's own file the same way, and gives its text.
	m.HandleFunc("POST /api/club/make", s.api(func(r *http.Request) (any, error) {
		var f ClubFile
		if err := body(r, &f); err != nil {
			return nil, err
		}
		if f.ID = conf().MyClub.ID; f.ID == "" {
			f.ID = newID() + newID()
		}
		f.Made = time.Now().Format("2006-01-02")
		f.Channels, f.Checklists, f.Setups = orEmpty(f.Channels), orEmpty(f.Checklists), orEmpty(f.Setups)
		if err := f.check(); err != nil {
			return nil, err
		}
		b, err := json.MarshalIndent(f, "", " ")
		if err != nil {
			return nil, err
		}
		if len(b) > clubSize {
			return nil, errors.New("the club file would be too large")
		}
		conf().MyClub = Club{f.ID, f.Name, f.By, f.About, f.Link, f.Made, f.Setups} // to start from next time
		return map[string]any{"text": string(b), "name": safeName(f.Name) + ".club.json", "myClub": conf().MyClub}, s.store.saveConf()
	}))
}
