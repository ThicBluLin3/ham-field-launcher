package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Form is one ICS form. What is on it is up to web/forms.js, so the server
// only keeps it.
type Form struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"` // 213, 205A
	Data    json.RawMessage `json:"data"`
	To      string          `json:"to"`    // email addresses
	State   string          `json:"state"` // draft, unsent or sent
	Made    time.Time       `json:"made"`
	Changed time.Time       `json:"changed"`
	Sent    *time.Time      `json:"sent"`
}

// Activation is what every new form starts with.
type Activation struct {
	Incident string `json:"incident"`
	Number   string `json:"number"`
	From     string `json:"from"` // 2026-12-26T08:00, as written on the form
	To       string `json:"to"`
	Position string `json:"position"`
	Agency   string `json:"agency"`
	Email    string `json:"email"` // where forms usually go
}

type FormBook struct {
	Activation Activation `json:"activation"`
	Forms      []Form     `json:"forms"`
}

var formKinds = []string{"213", "214", "205", "205A", "211", "309"}

func (s *Store) saveForms() error { return saveJSON(filepath.Join(s.dir, "forms.json"), s.Forms) }

func (s *server) formRoutes(m *http.ServeMux) {
	m.HandleFunc("POST /api/forms", s.api(s.forms))
	m.HandleFunc("POST /api/forms/pdf", s.free(s.formPDF))
	m.HandleFunc("POST /api/forms/mail", s.free(func(r *http.Request) (any, error) {
		var v struct{ To, Subject, Text, File string }
		if err := body(r, &v); err != nil {
			return nil, err
		}
		u, whole, err := mailto(v.To, v.Subject, v.Text, v.File)
		if err != nil {
			return nil, err
		}
		if err := shellOpen(u, "", ""); err != nil {
			log.Printf("mail app: %v", err)
			return nil, errors.New("no mail app opened. Choose one in Windows Settings, Default apps, or use Copy for web mail")
		}
		return map[string]bool{"whole": whole}, nil
	}))
	m.HandleFunc("POST /api/forms/flmsg", s.free(s.formFlmsg))
}

func (s *server) forms(r *http.Request) (any, error) {
	var v struct {
		Do         string
		Form       Form
		Activation Activation
	}
	if err := body(r, &v); err != nil {
		return nil, err
	}
	b := &s.store.Forms
	old := FormBook{b.Activation, slices.Clone(b.Forms)}
	at := slices.IndexFunc(b.Forms, func(f Form) bool { return f.ID == v.Form.ID })
	var out any = b
	switch v.Do {
	case "activation":
		b.Activation = v.Activation
	case "save":
		f, now := v.Form, time.Now().UTC()
		if !slices.Contains(formKinds, f.Kind) || !bytes.HasPrefix(bytes.TrimSpace(f.Data), []byte("{")) {
			return nil, errors.New("unknown form")
		}
		if !slices.Contains([]string{"draft", "unsent", "sent"}, f.State) {
			f.State = "draft"
		}
		if at < 0 && f.ID != "" {
			return nil, errors.New("that form was deleted")
		}
		if at < 0 {
			f.ID, f.Made = newID(), now
			b.Forms = append(b.Forms, f)
			at = len(b.Forms) - 1
		}
		was := b.Forms[at]
		f.Made, f.Changed, f.Sent = was.Made, now, was.Sent
		if f.State != "sent" {
			f.Sent = nil
		} else if was.State != "sent" {
			f.Sent = &now
		}
		b.Forms[at] = f
		out = f
	case "delete":
		if at >= 0 {
			b.Forms = slices.Delete(slices.Clone(b.Forms), at, at+1)
		}
	default:
		return nil, errors.New("unknown action")
	}
	if err := s.store.saveForms(); err != nil {
		*b = old
		return nil, fmt.Errorf("the form could not be saved: %w", err)
	}
	return out, nil
}

// formPDF puts a PDF the window made in the forms folder, and then opens it or
// shows where it is.
func (s *server) formPDF(r *http.Request) (any, error) {
	b, err := io.ReadAll(http.MaxBytesReader(nil, r.Body, 20<<20))
	if err != nil || !bytes.HasPrefix(b, []byte("%PDF-")) {
		return nil, errors.New("the PDF could not be made")
	}
	p, err := s.writeForm(r.URL.Query().Get("name"), ".pdf", b)
	if err != nil {
		return nil, err
	}
	switch r.URL.Query().Get("then") {
	case "open":
		if err := shellOpen(p, "", ""); err != nil {
			log.Printf("open %s: %v", p, err)
			return nil, fmt.Errorf("the PDF is saved in %s, but no program opened it", filepath.Dir(p))
		}
	case "show":
		if err := showFile(p); err != nil {
			log.Printf("show %s: %v", p, err)
		}
	}
	return map[string]string{"path": p}, nil
}

var flmsgEndings = []string{".213", ".214", ".205", ".25A", ".309"}

// formFlmsg saves a form the way flmsg does, and opens it there.
func (s *server) formFlmsg(r *http.Request) (any, error) {
	var v struct {
		Name, Ext string
		Parts     []string
	}
	if err := body(r, &v); err != nil {
		return nil, err
	}
	if !slices.Contains(flmsgEndings, v.Ext) || len(v.Parts) == 0 {
		return nil, errors.New("flmsg does not have that form")
	}
	all := s.programs()
	i := slices.IndexFunc(all, func(p Program) bool { return p.ID == "flmsg" })
	if i < 0 || !all[i].Found {
		return nil, errors.New("flmsg was not found on this PC. Get it on the Launch page")
	}
	first := ""
	for n, t := range v.Parts {
		name := v.Name
		if len(v.Parts) > 1 {
			name += fmt.Sprintf(" part %d", n+1)
		}
		p, err := s.writeForm(name, v.Ext, []byte(t))
		if err != nil {
			return nil, err
		}
		if first == "" {
			first = p
		}
	}
	if err := shellOpen(all[i].Path, `"`+first+`"`, all[i].Dir); err != nil {
		return nil, fmt.Errorf("flmsg could not start: %w", err)
	}
	return map[string]any{"path": first, "parts": len(v.Parts)}, nil
}

// writeForm saves a file for the user, in Documents where that works. With
// data on a USB stick, it stays on the stick.
func (s *server) writeForm(name, ext string, b []byte) (string, error) {
	name = strings.Trim(strings.ReplaceAll(safeName(name), ".", " "), " ")
	if r := []rune(name); len(r) > 120 {
		name = strings.TrimSpace(string(r[:120]))
	}
	if !strings.HasPrefix(name, "ICS-") { // also keeps Windows' own names, such as CON, out
		name = strings.TrimSpace("ICS-form " + name)
	}
	dirs := []string{filepath.Join(s.store.dir, "forms")}
	if d := documentsDir(); d != "" && filepath.Base(s.store.dir) != "HamFieldData" {
		dirs = append([]string{filepath.Join(d, "Lets Play Radio forms")}, dirs...)
	}
	var last error
	for _, d := range dirs {
		if last = os.MkdirAll(d, 0o755); last != nil {
			continue
		}
		// A PDF reader can hold the last copy open.
		for _, more := range []string{"", " (2)", " (3)", " (4)"} {
			p := filepath.Join(d, name+more+ext)
			if last = os.WriteFile(p, b, 0o644); last == nil {
				return p, nil
			}
		}
	}
	return "", fmt.Errorf("the file could not be saved: %w", last)
}

// Windows does not pass on addresses much longer than this.
const mailtoMost = 2000

// mailto makes the address that opens the user's mail app with a message
// filled in. whole is false when the form's text did not fit, and the message
// only points to the PDF.
func mailto(to, subject, text, file string) (link string, whole bool, err error) {
	var who []string
	for _, a := range strings.FieldsFunc(to, func(r rune) bool { return strings.ContainsRune(",; \t\r\n", r) }) {
		p, err := mail.ParseAddress(a)
		if err != nil || p.Address != a {
			return "", false, fmt.Errorf("%q is not an email address", a)
		}
		who = append(who, strings.ReplaceAll(url.PathEscape(a), "&", "%26"))
	}
	esc := func(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
	subject = plainLine(subject)
	if r := []rune(subject); len(r) > 150 {
		subject = string(r[:150])
	}
	make := func(text string) string {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
		return "mailto:" + strings.Join(who, ",") + "?subject=" + esc(subject) + "&body=" + esc(text)
	}
	if u := make(text); len(u) <= mailtoMost {
		return u, true, nil
	}
	u := make("The form is in the attached PDF: " + file + "\n")
	if len(u) > mailtoMost {
		return "", false, errors.New("that is too many addresses for one email")
	}
	return u, false, nil
}
