package main

import (
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormsInTheWindow(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	if out, err := exec.Command(node, "--test", "forms.test.mjs").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestForms(t *testing.T) {
	s, call := newTest(t)
	save := func(body string) (f Form, code int) {
		code, b := call("POST", "/api/forms", body)
		json.Unmarshal([]byte(b), &f)
		return f, code
	}
	f, _ := save(`{"do":"save","form":{"kind":"213","data":{"subj":"Cots"},"state":"unsent","to":"a@b.org"}}`)
	if f.ID == "" || f.State != "unsent" || f.Sent != nil || f.Made.IsZero() {
		t.Fatalf("%+v", f)
	}
	g, _ := save(`{"do":"save","form":{"id":"` + f.ID + `","kind":"213","data":{"subj":"More cots"},"state":"sent"}}`)
	if g.Sent == nil || !g.Made.Equal(f.Made) {
		t.Errorf("%+v", g)
	}
	for _, bad := range []string{`{"do":"save","form":{"kind":"999","data":{}}}`, `{"do":"save","form":{"kind":"213","data":"x"}}`, `{"do":"save","form":{"id":"gone","kind":"213","data":{}}}`, `{"do":"x"}`} {
		if _, code := save(bad); code != 400 {
			t.Errorf("accepted %s", bad)
		}
	}
	call("POST", "/api/forms", `{"do":"activation","activation":{"incident":"Flood"}}`)
	again, err := openStore(s.store.dir)
	if err != nil || len(again.Forms.Forms) != 1 || again.Forms.Activation.Incident != "Flood" || !strings.Contains(string(again.Forms.Forms[0].Data), "More cots") {
		t.Errorf("after restart: %+v %v", again.Forms, err)
	}
	call("POST", "/api/forms", `{"do":"delete","form":{"id":"`+f.ID+`"}}`)
	if len(s.store.Forms.Forms) != 0 {
		t.Error("not deleted")
	}
}

func TestFormFiles(t *testing.T) {
	s, call := newTest(t)
	for name, want := range map[string]string{"ICS-213 Flood": "ICS-213 Flood.pdf", `..\..\ICS-214 x.exe`: "ICS-form -  -ICS-214 x exe.pdf", "CON": "ICS-form CON.pdf"} {
		if code, b := call("POST", "/api/forms/pdf?name="+url.QueryEscape(name), "%PDF-1.4 x"); code != 200 {
			t.Errorf("%s: %s", name, b)
		}
		if _, err := os.Stat(filepath.Join(s.store.dir, "forms", want)); err != nil {
			t.Error(err)
		}
	}
	if code, _ := call("POST", "/api/forms/pdf?name=x", "MZ"); code != 400 {
		t.Error("saved something that is not a PDF")
	}
	if code, _ := call("POST", "/api/forms/flmsg", `{"name":"x","ext":".exe","parts":["x"]}`); code != 400 {
		t.Error("saved a program")
	}
}

func TestMailto(t *testing.T) {
	u, whole, err := mailto("a@b.org; c+d@e.org", "Cots & \"beds\"\r\nBcc: x", "50% now\nok?&cc=x", "f.pdf")
	if err != nil || !whole || u != `mailto:a@b.org,c+d@e.org?subject=Cots%20%26%20%22beds%22%20Bcc%3A%20x&body=50%25%20now%0D%0Aok%3F%26cc%3Dx` {
		t.Error(u, whole, err)
	}
	u, whole, err = mailto("", "s", strings.Repeat("é ", 1000), "ICS-214.pdf")
	if err != nil || whole || !strings.Contains(u, "ICS-214.pdf") || len(u) > mailtoMost {
		t.Error(u, whole, err)
	}
	for _, bad := range []string{"nobody", "a@b.org?cc=x@y.org", `"x"<a@b.org>`} {
		if _, _, err := mailto(bad, "", "", ""); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
