//go:build !windows

package main

import (
	"errors"
	"os"
	"path/filepath"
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

func runningFile() string { return "" }
