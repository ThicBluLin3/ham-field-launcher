package main

import (
	"io/fs"
	"log"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// App is one piece of software found on this PC.
type App struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Source string `json:"source"`
	rank   int    // lower is a more reliable way to start it
}

const storePrefix = `shell:AppsFolder\`

// scanRoot is a folder to search for program files, and how deep to go.
type scanRoot struct {
	dir   string
	depth int
}

// pcScan holds the slow part of the search: Store apps and program files on
// the drives. It runs at each start and when the user asks to look again.
type pcScan struct {
	mu   sync.Mutex
	busy sync.Mutex
	path string
	apps []App
	done bool
}

func newScan(dir string) *pcScan {
	s := &pcScan{path: filepath.Join(dir, "found.json")}
	loadJSON(s.path, &s.apps) // last time's results, until the new search ends
	for i := range s.apps {
		s.apps[i].rank = 3
		if strings.HasPrefix(s.apps[i].Path, storePrefix) {
			s.apps[i].rank = 1
		}
	}
	return s
}

func (s *pcScan) run() {
	s.busy.Lock()
	defer s.busy.Unlock()
	began := time.Now()
	apps := storeApps()
	roots := searchRoots()
	apps = append(apps, searchFiles(roots, began.Add(40*time.Second))...)
	if len(roots) > 0 { // a Mac has nothing to search but its Applications folders
		log.Printf(say("search of this PC found %d entries in %v"), len(apps), time.Since(began).Round(time.Millisecond))
	}
	s.mu.Lock()
	s.apps, s.done = apps, true
	s.mu.Unlock()
	if err := saveJSON(s.path, apps); err != nil {
		log.Print(err)
	}
}

// all lists every program found, one entry per name, most reliable first.
func (s *pcScan) all() []App {
	var out []App
	for _, x := range scanShortcuts() {
		out = append(out, App{x.Name, x.Path, "Start menu", 0})
	}
	for _, a := range registryApps() {
		if !junk.MatchString(a.Name) && !unwanted.MatchString(a.Name) {
			a.rank = 2
			out = append(out, a)
		}
	}
	s.mu.Lock()
	out = append(out, s.apps...)
	s.mu.Unlock()
	sort.SliceStable(out, func(i, j int) bool { return out[i].rank < out[j].rank })
	seen := map[string]bool{}
	kept := out[:0]
	for _, a := range out {
		n, p := "n"+strings.ToLower(a.Name), "p"+strings.ToLower(a.Path)
		if seen[n] || seen[p] {
			continue
		}
		seen[n], seen[p] = true, true
		kept = append(kept, a)
	}
	return kept
}

// Parts of Windows and other software that are not programs to open.
var unwanted = regexp.MustCompile(`(?i)redistributable|runtime|\bdriver|update|hotfix|\bsdk\b|language pack|webview`)

var skipDirs = map[string]bool{"windows": true, "$recycle.bin": true, "system volume information": true, "windowsapps": true, "node_modules": true, "programdata": true,
	"users": true, "temp": true, "cache": true, "packages": true, "recovery": true, "windows.old": true, "microsoft": true, "winsxs": true}

// searchFiles looks through folders for the program files the launcher knows.
func searchFiles(roots []scanRoot, until time.Time) []App {
	var out []App
	seen := map[string]bool{}
	for _, r := range roots {
		base := strings.Count(filepath.Clean(r.dir)+string(filepath.Separator), string(filepath.Separator))
		if strings.HasSuffix(filepath.Clean(r.dir), string(filepath.Separator)) {
			base-- // a drive's own folder already ends in a separator
		}
		filepath.WalkDir(r.dir, func(p string, d fs.DirEntry, err error) error {
			if time.Now().After(until) {
				return fs.SkipAll
			}
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if p != r.dir && (skipDirs[strings.ToLower(d.Name())] || strings.Count(p, string(filepath.Separator))-base >= r.depth) {
					return fs.SkipDir
				}
				return nil
			}
			name := strings.ToLower(d.Name())
			if !strings.HasSuffix(name, ".exe") || junk.MatchString(name) || strings.Contains(name, "setup") || strings.Contains(name, "install") || seen[strings.ToLower(p)] {
				return nil
			}
			for _, k := range catalogue {
				if k.isExe(name) {
					seen[strings.ToLower(p)] = true
					out = append(out, App{k.name, p, "Program file", 3})
					break
				}
			}
			return nil
		})
	}
	// Newest version first, because one entry is kept per name.
	sort.SliceStable(out, func(i, j int) bool { return versionLess(out[j].Path, out[i].Path) })
	return out
}

// appList turns Windows' app list into entries. Ordinary desktop programs are
// in that list too, and start the same way.
func appList(items [][2]string) []App {
	var out []App
	for _, x := range items {
		name, id := x[0], x[1]
		if name == "" || id == "" || junk.MatchString(name) || strings.Contains(id, "://") {
			continue
		}
		out = append(out, App{Name: name, Path: storePrefix + id, Source: "Windows app", rank: 1})
	}
	return out
}

// exeFromIcon turns a DisplayIcon value such as "C:\x\app.exe",0 into a path.
func exeFromIcon(v string) string {
	v = strings.TrimSpace(v)
	if strings.HasPrefix(v, `"`) {
		v, _, _ = strings.Cut(v[1:], `"`)
	} else if i := strings.LastIndex(v, ","); i > 0 {
		v = v[:i]
	}
	l := strings.ToLower(v)
	file := l[strings.LastIndex(l, `\`)+1:]
	if !strings.HasSuffix(l, ".exe") || strings.HasPrefix(file, "unins") || strings.Contains(file, "setup") || strings.Contains(file, "install") || strings.Contains(l, `\windows\installer\`) || strings.Contains(l, `\package cache\`) {
		return ""
	}
	return v
}

var letters = regexp.MustCompile(`[^a-z]+`)

// mainExe guesses which file in a program's folder starts it: the one named
// like the program, or the only one there.
func mainExe(dir, name string) string {
	if dir == "" {
		return ""
	}
	all, _ := filepath.Glob(filepath.Join(dir, "*.exe"))
	want := letters.ReplaceAllString(strings.ToLower(name), "")
	var usable []string
	for _, p := range all {
		file := strings.ToLower(filepath.Base(p))
		if junk.MatchString(file) || strings.HasPrefix(file, "unins") || strings.Contains(file, "setup") || strings.Contains(file, "install") {
			continue
		}
		usable = append(usable, p)
		if have := letters.ReplaceAllString(strings.TrimSuffix(file, ".exe"), ""); len(have) > 2 && (strings.HasPrefix(want, have) || strings.HasPrefix(have, want)) {
			return p
		}
	}
	if len(usable) == 1 {
		return usable[0]
	}
	return ""
}
