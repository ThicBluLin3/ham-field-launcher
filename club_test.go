package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func clubText(change func(m map[string]any)) string {
	m := map[string]any{"format": clubFormat, "version": 1, "id": "abcdef0123456789", "name": "Test Club", "by": "K0TST", "about": "", "link": "https://example.org/x", "made": "2026-12-25",
		"channels":   []any{map[string]any{"name": "Main", "freq": "146.940 -", "tone": "100.0", "note": ""}, map[string]any{"name": "Mine too", "freq": "147.000", "tone": "", "note": ""}},
		"checklists": []any{map[string]any{"name": "RACES", "items": []string{"Vest", "Radio"}}},
		"setups":     []any{map[string]any{"radio": "ftm150", "box": "dra", "set": [][2]string{{"46 DATA SPEED", "1200"}}, "note": ""}}}
	if change != nil {
		change(m)
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func TestClub(t *testing.T) {
	f, err := readClub("\ufeff" + clubText(nil))
	if err != nil {
		t.Fatal(err)
	}
	c := Config{Channels: []Channel{{Name: "mine too", Freq: "147.000"}, {Name: "Own", Freq: "1"}}, Checklists: []Checklist{{Name: "RACES", Items: []string{"a"}, Done: []bool{true}}}}
	if p := c.previewClub(f); p.Have != nil || p.Same != 1 {
		t.Error("preview", p)
	}
	if err := c.addClub(f); err != nil || len(c.Channels) != 3 || c.Channels[2].Club != f.ID || len(c.Checklists) != 2 || !c.Checklists[0].Done[0] {
		t.Fatal(err, c)
	}
	// The same club again, with one channel fewer, takes the older one's place.
	f2, _ := readClub(clubText(func(m map[string]any) { m["name"] = "Test Club 2"; m["channels"] = []any{} }))
	if p := c.previewClub(f2); p.Have == nil || p.Have.Name != "Test Club" {
		t.Error("the older file was not noticed")
	}
	c.addClub(f2)
	if len(c.Clubs) != 1 || c.Clubs[0].Name != "Test Club 2" || len(c.Channels) != 2 || len(c.Checklists) != 2 {
		t.Error("update", c)
	}
	c.removeClub(f.ID)
	if len(c.Clubs) != 0 || len(c.Channels) != 2 || len(c.Checklists) != 1 {
		t.Error("remove", c)
	}

	refused := map[string]string{"empty": "", "text": "hello", "list": "[]", "big": clubText(func(m map[string]any) { m["about"] = strings.Repeat("a", clubSize) }), "trailing": "{}"}
	for name, f := range map[string]func(map[string]any){
		"format":     func(m map[string]any) { m["format"] = "other" },
		"newer":      func(m map[string]any) { m["version"] = 2 },
		"program":    func(m map[string]any) { m["programs"] = []any{map[string]any{"path": `C:\x.exe`}} },
		"command":    func(m map[string]any) { m["setups"].([]any)[0].(map[string]any)["run"] = "calc.exe" },
		"path":       func(m map[string]any) { m["channels"].([]any)[0].(map[string]any)["path"] = "x" },
		"no name":    func(m map[string]any) { m["name"] = " \u200b " },
		"id":         func(m map[string]any) { m["id"] = `"><img>` },
		"js link":    func(m map[string]any) { m["link"] = "javascript:alert(1)" },
		"http link":  func(m map[string]any) { m["link"] = "http://example.org" },
		"file link":  func(m map[string]any) { m["link"] = "file:///c:/x.exe" },
		"trick link": func(m map[string]any) { m["link"] = "https://arrl.org@example.org/" },
		"radio":      func(m map[string]any) { m["setups"].([]any)[0].(map[string]any)["radio"] = `x" onclick="` },
		"long":       func(m map[string]any) { m["name"] = strings.Repeat("a", 81) },
		"nothing":    func(m map[string]any) { m["channels"], m["checklists"], m["setups"] = nil, nil, nil },
		"many": func(m map[string]any) {
			v := []any{}
			for i := range 501 {
				v = append(v, map[string]any{"name": fmt.Sprint(i), "freq": "1"})
			}
			m["channels"] = v
		},
	} {
		refused[name] = clubText(f)
	}
	for name, text := range refused {
		if _, err := readClub(text); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if f, err := readClub(clubText(func(m map[string]any) { m["name"] = "A\u202egnp.exe\n\x00 B"; m["made"] = "soon" })); err != nil || f.Name != "Agnp.exe B" || f.Made != "" {
		t.Errorf("%q %q %v", f.Name, f.Made, err)
	}
	for range 25 {
		f.ID = newID()
		err = c.addClub(f)
	}
	if err == nil || len(c.Clubs) != 20 {
		t.Error("no limit on club files")
	}
}
