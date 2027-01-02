//go:build !windows && !darwin && !(linux && app)

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Stand-ins so the program can be tested away from Windows. HFL_TEST_ROOT
// holds a pretend Start menu and Program Files.

func testRoot(p string) []string {
	if r := os.Getenv("HFL_TEST_ROOT"); r != "" {
		return []string{filepath.Join(r, p)}
	}
	return nil
}

func shortcutDirs() []string            { return testRoot("start") }
func programRoots() []string            { return testRoot("programs") }
func runningExes() map[string]bool      { return map[string]bool{} }
func pickFile() (string, error)         { return "", errors.New("only on Windows") }
func messageBox(string, string)         {}
func openWindow(string, string)         {}
func shellOpen(path, _, _ string) error { return nil }
func showFile(string) error             { return nil }
func documentsDir() string              { return "" }

func registryApps() []App { return nil }
func storeApps() []App    { return nil }
func searchRoots() []scanRoot {
	var out []scanRoot
	for _, p := range testRoot("drive") {
		out = append(out, scanRoot{p, 4})
	}
	return out
}

func registryVersions() [][2]string     { return nil }
func fileVersion(string) string         { return "" }
func onBattery() bool                   { return false }
func meteredNetwork() bool              { return false }
func runInstaller(string, string) error { return nil }
func wingetInstall(_, _ string) error   { return nil }
func wingetUpgrades() ([]wingetRow, error) {
	b, _ := os.ReadFile(filepath.Join(os.Getenv("HFL_TEST_ROOT"), "winget.txt"))
	return parseWinget(string(b)), nil
}

func osVersion() string { return "Not Windows" }

// serialPorts reads a pretend list: port, then the device's name.
func serialPorts() []GPSPort {
	out := []GPSPort{}
	b, _ := os.ReadFile(filepath.Join(os.Getenv("HFL_TEST_ROOT"), "ports.txt"))
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if p, n, ok := strings.Cut(l, " "); ok {
			out = append(out, GPSPort{p, n})
		}
	}
	return out
}

func openSerial(port string, _ uint32) (serialPort, error) {
	return os.OpenFile(filepath.Join(os.Getenv("HFL_TEST_ROOT"), port), os.O_RDWR, 0) // a named pipe
}

func runningFile() string { return "" }

func detach() bool                   { return false } // only a Mac needs it
func showWindow(string, string) bool { return false }
func closeWindow()                   {}

func windowOpen() (open, own bool) { return false, false }
