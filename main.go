// Let's Play Radio: one window that starts ham radio programs and shows
// time, weather, band conditions, spots and field logs.
//
// The program is a small web server that listens only on this PC (127.0.0.1)
// and shows its page in a Microsoft Edge app window.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

var version = "0.7.1" // a variable so a test build can claim another

const preferredPort = 47311

//go:embed web
var webFiles embed.FS

// idleTicks counts 5-second ticks since the window last checked in. Counting
// ticks rather than clock time means a sleeping laptop does not close the app.
var idleTicks atomic.Int32

const maxIdleTicks = 48 // 4 minutes

// quietTicks is how long an open window can go without checking in.
const quietTicks = 7

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(version)
		return
	}
	dir := dataDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fatal("Let's Play Radio cannot create its data folder:\n" + err.Error())
	}
	exe, err := os.Executable()
	if err != nil {
		fatal(err.Error())
	}
	if detach() {
		return
	}
	// Set when a new version takes over from the one before it.
	resumeAddr, resumeToken, resuming := strings.Cut(os.Getenv("HFL_RESUME"), " ")
	os.Unsetenv("HFL_RESUME") // not for the programs started from here

	// A second start opens another window on the copy that is already running.
	runFile := filepath.Join(dir, "running.txt")
	if b, err := os.ReadFile(runFile); err == nil && !resuming {
		u := strings.TrimSpace(string(b))
		if _, own := windowOpen(); own { // the last copy may be ending, as its window just closed
			for i := 0; i < 30 && alreadyRunning(u); i++ {
				time.Sleep(200 * time.Millisecond)
			}
		}
		if alreadyRunning(u) {
			if !showWindow(u, dir) {
				openWindow(u, dir)
			}
			return
		}
	}

	if !resuming { // kept for Get help, in case the last run ended badly
		os.Rename(filepath.Join(dir, "launcher.log"), filepath.Join(dir, "launcher-before.log"))
	}
	if f, err := os.OpenFile(filepath.Join(dir, "launcher.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644); err == nil {
		log.SetOutput(io.MultiWriter(f, os.Stderr))
	}
	log.Printf("version %s, data in %s", version, dir)

	go func() { // left by the last update, whose program may still be closing
		time.Sleep(10 * time.Second)
		os.Remove(exe + ".old")
	}()
	f := newFeeds(dir)
	self := newSelfUpdater(dir, exe, f, func() bool { return true })
	if !resuming && self.pending() { // downloaded last time, but not put in place
		if err := self.apply(); err != nil {
			log.Printf("launcher update: %v", err)
		} else if _, err := startAgain(exe, ""); err == nil {
			return
		}
	}

	store, err := openStore(dir)
	if err != nil {
		fatal("Let's Play Radio cannot read its saved data:\n" + err.Error())
	}
	var ln net.Listener
	token := resumeToken
	if resuming {
		for range 50 { // the old version is letting go of the address
			if ln, err = net.Listen("tcp", resumeAddr); err == nil {
				break
			}
			time.Sleep(200 * time.Millisecond)
		}
	}
	if ln == nil {
		resuming = false
		buf := make([]byte, 24)
		if _, err := rand.Read(buf); err != nil {
			fatal(err.Error())
		}
		token = hex.EncodeToString(buf)
		if ln, err = net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", preferredPort)); err != nil {
			if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
				fatal("Let's Play Radio cannot start:\n" + err.Error())
			}
		}
	}
	url := fmt.Sprintf("http://%s/?t=%s", ln.Addr(), token)
	os.WriteFile(runFile, []byte(url), 0o600)

	static, _ := fs.Sub(webFiles, "web")
	s := &server{store: store, token: token, host: ln.Addr().String(), static: pages(static), feeds: f, self: self, scan: newScan(dir), calls: newCallbook(dir, f), parks: &parkBook{dir: filepath.Join(dir, "parks")}}
	s.up = newUpdater(dir, s.feeds, s.programs, s.autoUpdates)
	self.on = s.selfUpdates
	stationCall = func() string {
		s.store.mu.Lock()
		defer s.store.mu.Unlock()
		return s.store.Conf.Settings.Callsign
	}
	web := &http.Server{Handler: s.handler()}
	s.restart = func() {
		web.Close() // the window's connections too, or Windows may not free the address
		self.handOver(runFile, ln.Addr().String()+" "+token)
		os.Exit(0)
	}
	go self.loop()
	go s.scan.run()
	go s.up.loop()
	go s.calls.loop(s.weeklyCalls)
	go func() { log.Print(web.Serve(ln)) }()

	if resuming {
		log.Print("carrying on in the open window")
	} else if os.Getenv("HFL_NO_WINDOW") == "" {
		openWindow(url, dir)
	} else {
		fmt.Println(url)
	}
	waitForClose()
	s.up.installing.Lock() // let a running installer finish; a check can be dropped
	if self.pending() {
		if err := self.apply(); err != nil {
			log.Printf("launcher update: %v", err)
		}
	}
	if b, _ := os.ReadFile(runFile); string(b) == url {
		os.Remove(runFile)
		closeWindow() // not when a newer copy took over, whose window is in the same browser
	}
	log.Print("window closed, exiting")
}

// waitForClose returns when the window is gone. The Mac version can see its own
// window. Elsewhere, the window's page checks in until it is closed.
func waitForClose() {
	for {
		open, own := windowOpen()
		if !own {
			break
		}
		if !open {
			return
		}
		idleTicks.Store(0)
		time.Sleep(time.Second)
	}
	for range time.Tick(5 * time.Second) {
		if idleTicks.Add(1) > maxIdleTicks {
			return
		}
	}
}

// pageText changes the wording of a page, and say that of a message, where the
// Mac version differs. Both are left alone on Windows.
var (
	pageText func(name, text string) string
	say      = func(s string) string { return s }
)

// pages serves the files of the window.
func pages(static fs.FS) http.Handler {
	files := http.FileServer(http.FS(static))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "" {
			name = "index.html"
		}
		kind := map[string]string{".js": "text/javascript; charset=utf-8", ".html": "text/html; charset=utf-8"}[filepath.Ext(name)]
		if pageText != nil && kind != "" {
			if b, err := fs.ReadFile(static, name); err == nil {
				w.Header().Set("Content-Type", kind)
				io.WriteString(w, pageText(name, string(b)))
				return
			}
		}
		files.ServeHTTP(w, r)
	})
}

func alreadyRunning(u string) bool {
	if !strings.HasPrefix(u, "http://127.0.0.1:") {
		return false
	}
	c := http.Client{Timeout: 2 * time.Second}
	r, err := c.Get(strings.Replace(u, "/?t=", "/hello?t=", 1))
	if err != nil {
		return false
	}
	defer r.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(r.Body, 64))
	return string(b) == "ham-field-launcher "+version // an older copy still closing down does not count
}

// dataDir keeps data beside the exe when a HamFieldData folder is there (for a
// USB stick), and in the user's AppData folder otherwise.
func dataDir() string {
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "HamFieldData")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "HamFieldLauncher")
}

func fatal(msg string) {
	log.Print(msg)
	messageBox("Let's Play Radio", msg)
	os.Exit(1)
}
