package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The phone version can't read the FCC's own files: they are too large, and a
// web page may not open them. .github/workflows/callsigns.yml makes small ones
// each week with the functions below, and docs/forms/calls.js reads them.

// phoneList describes one list. The parts are gzip files of partLines lines, in
// order, and all.bin holds every part in a row for keeping on the phone.
type phoneList struct {
	Date  string   `json:"date"` // of the FCC's file, 2026-12-27
	Count int      `json:"count"`
	Dir   string   `json:"dir"`
	First []string `json:"first"` // first callsign of each part
	Sizes []int    `json:"sizes"` // bytes of each part
}

const partLines = 4000

func makePhoneList(kind, dir string, least int) (phoneList, error) {
	out := phoneList{}
	work := filepath.Join(dir, "work")
	defer os.RemoveAll(work)
	c := newCallbook(work, newFeeds(work))
	l, err := c.load(context.Background(), kind, "")
	if err != nil {
		return out, err
	}
	if l.Count < least {
		return out, fmt.Errorf("only %d callsigns in the %s list, so it is not published", l.Count, kind)
	}
	b, err := os.ReadFile(c.path(kind))
	if err != nil {
		return out, err
	}
	out.Date, out.Count = l.Date.Format("2006-01-02"), l.Count
	out.Dir = kind + "-" + strings.ReplaceAll(out.Date, "-", "")
	if err := os.MkdirAll(filepath.Join(dir, out.Dir), 0o755); err != nil {
		return out, err
	}
	var all bytes.Buffer
	lines := bytes.SplitAfter(bytes.TrimSuffix(b, []byte("\n")), []byte("\n"))
	for i := 0; i < len(lines); i += partLines {
		var part bytes.Buffer
		z, _ := gzip.NewWriterLevel(&part, gzip.BestCompression)
		for _, s := range lines[i:min(i+partLines, len(lines))] {
			z.Write(s)
		}
		if err := z.Close(); err != nil {
			return out, err
		}
		call, _, _ := bytes.Cut(lines[i], []byte("\t"))
		out.First, out.Sizes = append(out.First, string(call)), append(out.Sizes, part.Len())
		if err := os.WriteFile(filepath.Join(dir, out.Dir, fmt.Sprintf("%d.gz", len(out.First)-1)), part.Bytes(), 0o644); err != nil {
			return out, err
		}
		all.Write(part.Bytes())
	}
	if len(out.First) == 0 {
		return out, errors.New("the list is empty")
	}
	return out, os.WriteFile(filepath.Join(dir, out.Dir, "all.bin"), all.Bytes(), 0o644)
}

func makePhoneLists(dir string, least map[string]int) error {
	lists := map[string]phoneList{}
	for kind := range callKinds {
		l, err := makePhoneList(kind, dir, least[kind])
		if err != nil {
			return err
		}
		lists[kind] = l
	}
	b, err := json.Marshal(lists)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "lists.json"), b, 0o644)
}

// TestPublishPhoneLists makes the real lists, and runs only when PHONE_LISTS
// names a folder for them.
func TestPublishPhoneLists(t *testing.T) {
	dir := os.Getenv("PHONE_LISTS")
	if dir == "" {
		t.Skip("PHONE_LISTS is not set")
	}
	if err := makePhoneLists(dir, map[string]int{"ham": 600_000, "gmrs": 200_000}); err != nil {
		t.Fatal(err)
	}
}

func TestPhoneLists(t *testing.T) {
	soon := time.Now().AddDate(3, 0, 0).Format("01/02/2006")
	var hd, en strings.Builder
	for i := range 9000 {
		call := fmt.Sprintf("K%d%c%c%c", i%10, 'A'+i/10%26, 'A'+i/260%26, 'A'+i/6760%26)
		fmt.Fprintf(&hd, "HD|%d|||%s|A|%s|05/06/2020|%s|||||\r\n", i+1, call, "HA", soon)
		fmt.Fprintf(&en, "EN|%d|||%s|L|L001||First%d||Last||||a@b.c|1 Secret St|Town|CO|802021234|||||\r\n", i+1, call, i)
	}
	ham := ulsZip(t, map[string]string{"HD.dat": hd.String(), "EN.dat": en.String(), "AM.dat": "AM|1|||K0AAA|E|||||||||||||\r\n"})
	gmrs := ulsZip(t, map[string]string{"HD.dat": "HD|1|||WRXA001|A|ZA|05/06/2020|" + soon + "|||||\r\n", "EN.dat": "EN|1|||WRXA001|L|L001||Pat||Sample|||||1 Secret St|Town|TN|378130000|||||\r\n"})
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "l_amat.zip") {
			w.Write(ham)
		} else {
			w.Write(gmrs)
		}
	}))
	defer src.Close()
	was := fccBase
	defer func() { fccBase = was }()
	fccBase = src.URL + "/"
	dir := t.TempDir()
	if err := makePhoneLists(dir, map[string]int{"ham": 9001}); err == nil {
		t.Error("a short list was made")
	}
	if err := makePhoneLists(dir, nil); err != nil {
		t.Fatal(err)
	}
	var lists map[string]phoneList
	b, _ := os.ReadFile(filepath.Join(dir, "lists.json"))
	if err := json.Unmarshal(b, &lists); err != nil {
		t.Fatal(err)
	}
	l := lists["ham"]
	if l.Count != 9000 || len(l.First) != 3 || lists["gmrs"].Count != 1 {
		t.Fatalf("%+v", lists)
	}
	all, _ := os.ReadFile(filepath.Join(dir, l.Dir, "all.bin"))
	at, last, n := 0, "", 0
	for i, size := range l.Sizes {
		one, _ := os.ReadFile(filepath.Join(dir, l.Dir, fmt.Sprintf("%d.gz", i)))
		if !bytes.Equal(one, all[at:at+size]) {
			t.Fatalf("part %d differs in all.bin", i)
		}
		at += size
		z, err := gzip.NewReader(bytes.NewReader(one))
		if err != nil {
			t.Fatal(err)
		}
		text, _ := io.ReadAll(z)
		if !bytes.HasPrefix(text, []byte(l.First[i]+"\t")) || bytes.Contains(text, []byte("Secret")) {
			t.Fatalf("part %d: %.80s", i, text)
		}
		for _, s := range strings.Split(strings.TrimSuffix(string(text), "\n"), "\n") {
			if v := strings.Split(s, "\t"); len(v) != 11 || v[0] <= last {
				t.Fatalf("line %q after %s", s, last)
			} else {
				last = v[0]
			}
			n++
		}
	}
	if at != len(all) || n != 9000 {
		t.Errorf("%d bytes of %d, %d lines", at, len(all), n)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "work*")); left != nil {
		t.Error("the FCC's file was left behind")
	}
}
