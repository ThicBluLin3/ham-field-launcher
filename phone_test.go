package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The phone version of the forms lives on the website, in docs/forms. It has
// its own copies of the files it shares with the program.
func TestPhoneFormsMatchProgram(t *testing.T) {
	for _, name := range []string{"forms.js", "pdf.js"} {
		ours, err := os.ReadFile(filepath.Join("web", name))
		if errors.Is(err, fs.ErrNotExist) {
			t.Skip("the program has no ICS forms yet") // they arrive with 0.7.0
		}
		phone, err2 := os.ReadFile(filepath.Join("docs", "forms", name))
		if err != nil || err2 != nil {
			t.Fatal(err, err2)
		}
		if !bytes.Equal(ours, phone) {
			t.Errorf("docs/forms/%s differs from web/%s: copy the newer one over the other", name, name)
		}
	}
}

// Phones fetch the files again only when the version in sw.js changes.
func TestPhoneFormsVersion(t *testing.T) {
	sw, err := os.ReadFile("docs/forms/sw.js")
	if err != nil {
		t.Fatal(err)
	}
	version := regexp.MustCompile(`const version = "(\w+)"`).FindSubmatch(sw)
	list := regexp.MustCompile(`const files = (\[.*\]);`).FindSubmatch(sw)
	var files []string
	if version == nil || list == nil || json.Unmarshal(list[1], &files) != nil {
		t.Fatal("cannot read the version and files in sw.js")
	}
	sum, listed := sha256.New(), map[string]bool{"sw.js": true}
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join("docs", "forms", f))
		if err != nil {
			t.Fatal(err)
		}
		sum.Write(b)
		listed[f] = true
	}
	if want := hex.EncodeToString(sum.Sum(nil))[:10]; string(version[1]) != want {
		t.Errorf("docs/forms has changed: set version in sw.js to %q", want)
	}
	have, err := os.ReadDir("docs/forms")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range have {
		if !listed[f.Name()] {
			t.Errorf("docs/forms/%s is not in the files of sw.js, so it is missing with no signal", f.Name())
		}
	}
}
