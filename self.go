package main

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Where new launcher versions are announced. The file names the newest
// version and its checksum, and sits beside the program it describes.
var selfBase = "https://raw.githubusercontent.com/ThicBluLin3/ham-field-launcher/main/"

// selfUpdates is off where no update file is made for this kind of computer.
var selfUpdates = true

// newsFile names the newest version on a kind of computer where the launcher
// only tells about it. Its package is then downloaded from the website.
var newsFile = ""

type manifest struct {
	Version string `json:"version"`
	File    string `json:"file"` // gzipped exe, beside the manifest
	SHA256  string `json:"sha256"`
	Notes   string `json:"notes"`
}

type selfUpdater struct {
	work    sync.Mutex // one download or swap at a time
	mu      sync.Mutex // guards the fields below
	dir     string
	exe     string
	feeds   *feeds
	on      func() bool
	ready   *manifest // downloaded, checked, and waiting for a restart
	out     string    // a newer version to download by hand
	problem string
	checked time.Time
}

func newSelfUpdater(dir, exe string, f *feeds, on func() bool) *selfUpdater {
	return &selfUpdater{dir: filepath.Join(dir, "downloads"), exe: exe, feeds: f, on: on}
}

func (s *selfUpdater) staged() string { return filepath.Join(s.dir, "launcher-new.exe") }
func (s *selfUpdater) record() string { return filepath.Join(s.dir, "launcher-new.json") }

func (s *selfUpdater) loop() {
	time.Sleep(15 * time.Second)
	for {
		if s.on() {
			if err := s.check(); err != nil {
				log.Printf("launcher update: %v", err)
			}
		}
		time.Sleep(4 * time.Hour)
	}
}

func (s *selfUpdater) view() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := map[string]any{"version": version, "ready": "", "out": s.out, "notes": "", "problem": s.problem, "checked": s.checked}
	if s.ready != nil {
		v["ready"], v["notes"] = s.ready.Version, s.ready.Notes
	}
	return v
}

// check looks for a newer launcher and downloads it, ready for a restart.
func (s *selfUpdater) check() error {
	if !selfUpdates && newsFile == "" {
		return nil
	}
	s.work.Lock()
	defer s.work.Unlock()
	get := s.fetch
	if !selfUpdates {
		get = s.news
	}
	err := get()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.problem = ""
	if err != nil {
		s.problem = plainError(err)
		return err
	}
	s.checked = time.Now()
	return nil
}

// news looks for a newer launcher without downloading it.
func (s *selfUpdater) news() error {
	var m manifest
	if err := s.feeds.fetchJSON(selfBase+newsFile, &m); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.out = ""
	if plainVersion.MatchString(m.Version) && newer(m.Version, version) {
		s.out = m.Version
	}
	return nil
}

func (s *selfUpdater) fetch() error {
	var m manifest
	if err := s.feeds.fetchJSON(selfBase+"latest.json", &m); err != nil {
		return err
	}
	if !plainVersion.MatchString(m.Version) || !newer(m.Version, version) || s.view()["ready"] == m.Version {
		return nil
	}
	if m.File != filepath.Base(m.File) || strings.ContainsAny(m.File, `/\:?#`) || len(m.SHA256) != 64 {
		return errors.New("the update notice was not in the expected form")
	}
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	s.setReady(nil)
	os.Remove(s.record())
	ctx, cancel := context.WithTimeout(context.Background(), time.Hour)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", selfBase+m.File, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "HamFieldLauncher/"+version)
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return statusError{req.URL.Host, r.StatusCode}
	}
	z, err := gzip.NewReader(r.Body)
	if err != nil {
		return err
	}
	f, err := os.Create(s.staged())
	if err != nil {
		return err
	}
	_, err = io.Copy(f, io.LimitReader(z, 200<<20))
	if err2 := f.Close(); err == nil {
		err = err2
	}
	if err == nil {
		err = s.verify(m)
	}
	if err == nil {
		err = saveJSON(s.record(), m)
	}
	if err != nil {
		os.Remove(s.staged())
		return err
	}
	log.Printf("launcher %s is ready to install", m.Version)
	s.setReady(&m)
	return nil
}

func (s *selfUpdater) setReady(m *manifest) {
	s.mu.Lock()
	s.ready = m
	s.mu.Unlock()
}

// verify checks the download against the announced checksum, then has it say
// its own version, so a broken or blocked file never replaces a working one.
func (s *selfUpdater) verify(m manifest) error {
	f, err := os.Open(s.staged())
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	f.Close()
	if err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), m.SHA256) {
		return errors.New("the download did not match its checksum, so it was thrown away")
	}
	os.Chmod(s.staged(), 0o755)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, s.staged(), "--version").Output()
	if err != nil || strings.TrimSpace(string(out)) != m.Version {
		return errors.New("the new version did not start on this PC, so the current one was kept")
	}
	return nil
}

// apply puts the downloaded version in this program's place. Windows lets a
// running program be renamed, though not overwritten.
func (s *selfUpdater) apply() error {
	s.work.Lock()
	defer s.work.Unlock()
	var m manifest
	if b, err := os.ReadFile(s.record()); err != nil || len(b) == 0 {
		return errors.New("there is no new version to install")
	}
	if err := loadJSON(s.record(), &m); err != nil {
		return err
	}
	// The file can be moved while it runs, which leaves the first path stale.
	if _, err := os.Stat(s.exe); err != nil {
		p := runningFile()
		if _, err := os.Stat(p); p == "" || err != nil {
			return errors.New("the launcher's file was moved while it was open. Close this window, open the launcher from its new place, and try again")
		}
		s.exe = p
	}
	defer func() {
		os.Remove(s.record())
		os.Remove(s.record() + ".bak")
		os.Remove(s.staged())
		s.setReady(nil)
	}()
	if !newer(m.Version, version) {
		return errors.New("there is no new version to install")
	}
	if err := s.verify(m); err != nil {
		return err
	}
	// Copy first: the data folder can be on another drive.
	next, old := s.exe+".new", s.exe+".old"
	if err := copyFile(s.staged(), next); err != nil {
		os.Remove(next)
		return errors.New("the launcher's folder cannot be written to. Move the launcher to a folder of your own, such as Documents")
	}
	os.Remove(old)
	if err := os.Rename(s.exe, old); err != nil {
		os.Remove(next)
		return err
	}
	if err := os.Rename(next, s.exe); err != nil {
		os.Rename(old, s.exe)
		return err
	}
	log.Printf("launcher %s is in place", m.Version)
	return nil
}

func (s *selfUpdater) pending() bool {
	if !selfUpdates {
		return false
	}
	var m manifest
	if _, err := os.Stat(s.record()); err != nil || loadJSON(s.record(), &m) != nil {
		return false
	}
	return newer(m.Version, version)
}

func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if err2 := out.Close(); err == nil {
		err = err2
	}
	return err
}

// startAgain runs the program file afresh. resume hands over the address and
// secret of the open window, so that window carries on with the new version.
func startAgain(exe, resume string) (*exec.Cmd, error) {
	c := exec.Command(exe)
	c.Env = os.Environ()
	if resume != "" {
		c.Env = append(c.Env, "HFL_RESUME="+resume)
	}
	return c, c.Start()
}

// How long a new version gets to answer. Virus scanners can hold up the first
// start of a new file.
var handOverWait = 60 * time.Second

// handOver starts the version now in place and waits for it to answer at the
// address in runFile. If it does not, the version before it is put back.
func (s *selfUpdater) handOver(runFile, resume string) {
	c, err := startAgain(s.exe, resume)
	if err == nil {
		ended := make(chan struct{})
		go func() { c.Wait(); close(ended) }()
		if answers(runFile, ended) {
			return
		}
		c.Process.Kill()
		<-ended
		err = errors.New("it did not answer")
	}
	log.Printf("the new version did not start, going back to %s: %v", version, err)
	bad := s.exe + ".bad"
	os.Remove(bad)
	if err := os.Rename(s.exe, bad); err != nil {
		log.Print(err)
		return
	}
	if err := os.Rename(s.exe+".old", s.exe); err != nil {
		log.Print(err)
		os.Rename(bad, s.exe)
		return
	}
	os.Remove(bad)
	if _, err := startAgain(s.exe, resume); err != nil {
		log.Print(err)
	}
}

// answers waits for a launcher to answer, until it ends or time is up.
func answers(runFile string, ended <-chan struct{}) bool {
	c := http.Client{Timeout: 2 * time.Second}
	for end := time.Now().Add(handOverWait); time.Now().Before(end); {
		u, _ := os.ReadFile(runFile) // rewritten if the new version had to take another address
		if r, err := c.Get(strings.Replace(string(u), "/?t=", "/hello?t=", 1)); err == nil {
			b, _ := io.ReadAll(io.LimitReader(r.Body, 64))
			r.Body.Close()
			if strings.HasPrefix(string(b), "ham-field-launcher ") {
				return true
			}
		}
		select {
		case <-ended:
			return false
		case <-time.After(200 * time.Millisecond):
		}
	}
	return false
}
