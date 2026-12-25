package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	webAddress = regexp.MustCompile(`(https?://[^/\s"]+)[^\s"]*`)
	userFolder = regexp.MustCompile(`(?i)([\\/](?:users|home)[\\/])[^\\/"\r\n]+`)
	workFolder = regexp.MustCompile(`OneDrive - [^\\/"\r\n]+`)
	place      = regexp.MustCompile(`-?\d{1,3}\.\d{3,}`)
	callsign   = regexp.MustCompile(`\b[A-Z]{1,2}\d[A-Z]{1,4}\b`)
	gridSquare = regexp.MustCompile(`\b[A-Ra-r]{2}\d\d(?:[A-Xa-x]{2}(?:\d\d)?)?\b`)
	secret     = regexp.MustCompile(`\b[0-9a-f]{32,}\b`)
)

// private takes out what could say who or where the user is.
func private(s string, c Settings) string {
	s = userFolder.ReplaceAllString(s, "${1}(user)")
	s = workFolder.ReplaceAllString(s, "OneDrive")
	s = secret.ReplaceAllString(s, "(removed)")
	host, _ := os.Hostname()
	for _, w := range []string{c.Callsign, c.Operator, c.Grid, os.Getenv("USERNAME"), host} {
		if w = strings.TrimSpace(w); len(w) > 2 {
			s = regexp.MustCompile(`(?i)(^|[^\pL\pN])`+regexp.QuoteMeta(w)+`($|[^\pL\pN])`).ReplaceAllString(s, "${1}(removed)${2}")
		}
	}
	return s
}

// privateLog is stricter, because a log line can hold anything: addresses that
// were asked for, places and other people's callsigns.
func privateLog(s string, c Settings) string {
	s = webAddress.ReplaceAllString(s, "$1")
	s = place.ReplaceAllString(s, "(number)")
	s = callsign.ReplaceAllString(s, "(callsign)")
	s = gridSquare.ReplaceAllString(s, "(grid)")
	return private(s, c)
}

func lastLines(path string, n int) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	l := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")), "\n")
	return l[max(0, len(l)-n):]
}

// helpReport is a text the user can read, change and pass on by hand. The
// launcher never sends it anywhere.
func (s *server) helpReport() string {
	s.store.mu.Lock()
	c, clubs := s.store.Conf.Settings, len(s.store.Conf.Clubs)
	s.store.mu.Unlock()
	s.up.mu.Lock()
	st := s.up.st
	items, notes, problems := append([]UpdateItem{}, st.Items...), append([]UpdateNote{}, st.Notes...), append([]string{}, st.Errors...)
	s.up.mu.Unlock()

	var b strings.Builder
	line := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	line("Let's Play Radio %s", version)
	line("%s", osVersion())
	line("Made %s UTC", time.Now().UTC().Format("2006-01-02 15:04"))
	line("Updates: %s", orText(c.Updates, "manual"))
	if c.Guide.Rig != "" {
		line("Radio setup: %s %s", c.Guide.Rig, c.Guide.Box)
	}
	if c.GPS.Port != "" {
		line("GPS: %s", private(c.GPS.Name, c))
	}

	if clubs > 0 {
		line("Club files: %d", clubs)
	}

	byID := map[string]UpdateItem{}
	for _, i := range items {
		byID[i.ID] = i
	}
	line("\nPrograms found")
	own, none := 0, true
	for _, p := range s.programs() {
		if p.Custom {
			own++
			continue
		}
		if !p.Found {
			continue
		}
		none = false
		extra := ""
		if i := byID[p.ID]; i.Installed != "" {
			extra = " " + i.Installed
		}
		if p.Chosen {
			extra += ", chosen by hand"
		}
		if i := byID[p.ID]; i.Problem != "" {
			extra += ", update problem: " + privateLog(i.Problem, c)
		}
		line("- %s%s", p.Name, extra)
	}
	if none {
		line("- none")
	}
	if own > 0 {
		line("- and %d added by the user", own)
	}

	if len(notes) > 0 {
		line("\nInstalls and updates")
		for _, n := range notes[max(0, len(notes)-10):] {
			line("- %s UTC: %s", n.Time.UTC().Format("2006-01-02 15:04"), private(n.Text, c))
		}
	}
	if len(problems) > 0 {
		line("\nLast update check")
		for _, e := range problems {
			line("- %s", private(e, c))
		}
	}
	for _, l := range []struct{ title, file string }{{"Log from the time before", "launcher-before.log"}, {"Log from this time", "launcher.log"}} {
		if x := lastLines(filepath.Join(s.store.dir, l.file), 40); len(x) > 0 {
			line("\n%s", l.title)
			for _, v := range x {
				line("%s", privateLog(v, c))
			}
		}
	}
	return b.String()
}
