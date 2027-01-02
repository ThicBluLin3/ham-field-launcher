package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var bandEdges = []struct {
	name     string
	from, to float64 // MHz
}{
	{"160M", 1.8, 2}, {"80M", 3.5, 4}, {"60M", 5.06, 5.45}, {"40M", 7, 7.3}, {"30M", 10.1, 10.15}, {"20M", 14, 14.35},
	{"17M", 18.068, 18.168}, {"15M", 21, 21.45}, {"12M", 24.89, 24.99}, {"10M", 28, 29.7}, {"6M", 50, 54}, {"2M", 144, 148},
	{"1.25M", 222, 225}, {"70CM", 420, 450}, {"33CM", 902, 928}, {"23CM", 1240, 1300},
}

func bandOf(freq string) string {
	f, err := strconv.ParseFloat(strings.TrimSpace(freq), 64)
	if err != nil {
		return ""
	}
	for _, b := range bandEdges {
		if f >= b.from && f <= b.to {
			return b.name
		}
	}
	return ""
}

// ADIF files some modes under a parent mode.
var submodes = map[string]string{"FT4": "MFSK", "JS8": "MFSK", "OLIVIA": "OLIVIA", "PSK31": "PSK", "PSK63": "PSK", "USB": "SSB", "LSB": "SSB", "C4FM": "DIGITALVOICE", "DMR": "DIGITALVOICE", "DSTAR": "DIGITALVOICE"}

func pickQSOs(all []QSO, ref, day string) []QSO {
	var out []QSO
	for _, q := range all {
		if q.MyRef == ref && (day == "" || q.Time.UTC().Format("2006-01-02") == day) {
			out = append(out, q)
		}
	}
	return out
}

func adif(qs []QSO) []byte {
	var b bytes.Buffer
	field := func(name, v string) {
		// Lengths count characters, and ADIF text is plain ASCII.
		v = strings.Map(func(r rune) rune {
			if r < 32 || r > 126 {
				return '?'
			}
			return r
		}, strings.TrimSpace(v))
		if v != "" {
			fmt.Fprintf(&b, "<%s:%d>%s ", name, len(v), v)
		}
	}
	b.WriteString("Let's Play Radio contact log\r\n")
	field("ADIF_VER", "3.1.4")
	field("PROGRAMID", "HamFieldLauncher")
	field("PROGRAMVERSION", version)
	b.WriteString("<EOH>\r\n")
	for _, q := range qs {
		t := q.Time.UTC()
		field("STATION_CALLSIGN", q.MyCall)
		field("CALL", q.Call)
		field("QSO_DATE", t.Format("20060102"))
		field("TIME_ON", t.Format("150405"))
		field("BAND", q.Band)
		if bandOf(q.Freq) != "" {
			field("FREQ", q.Freq)
		}
		if parent, ok := submodes[q.Mode]; ok && parent != q.Mode {
			field("MODE", parent)
			field("SUBMODE", q.Mode)
		} else {
			field("MODE", q.Mode)
		}
		field("RST_SENT", q.Sent)
		field("RST_RCVD", q.Rcvd)
		field("MY_GRIDSQUARE", q.MyGrid)
		switch q.Program {
		case "POTA":
			if q.MyRef != "" {
				field("MY_SIG", "POTA")
				field("MY_SIG_INFO", q.MyRef)
			}
			if q.TheirRef != "" {
				field("SIG", "POTA")
				field("SIG_INFO", q.TheirRef)
			}
		case "SOTA": // logged with a version before 0.6.0
			field("MY_SOTA_REF", q.MyRef)
			field("SOTA_REF", q.TheirRef)
		}
		field("COMMENT", q.Notes)
		b.WriteString("<EOR>\r\n")
	}
	return b.Bytes()
}

func safeName(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) || r < 32 {
			return '-'
		}
		return r
	}, s))
}

func logZone(n NetLog) *time.Location {
	if n.UTC {
		return time.UTC
	}
	return time.Local
}

func operatorOf(n NetLog, c Settings) string {
	if n.Operator != "" {
		return n.Operator
	}
	return strings.Trim(c.Operator+", "+c.Callsign, ", ")
}

func ics309CSV(n NetLog, c Settings) []byte {
	var b bytes.Buffer
	b.WriteString("\ufeff") // so Excel reads accents correctly
	w := csv.NewWriter(&b)
	w.UseCRLF = true
	// A leading = + - @ would run as a formula in a spreadsheet.
	row := func(v ...string) {
		for i := range v {
			if v[i] != "" && strings.ContainsRune("=+-@", rune(v[i][0])) {
				v[i] = "'" + v[i]
			}
		}
		w.Write(v)
	}
	row("Communications log (ICS-309 layout)")
	row("Incident name", n.Incident)
	row("Operational period", n.Period)
	row("Radio net name", n.Net)
	row("Radio operator", operatorOf(n, c))
	row()
	z := logZone(n)
	row("Date", "Time ("+zoneName(z)+")", "From call", "From msg no", "To call", "To msg no", "Message")
	for _, e := range n.Entries {
		t := e.Time.In(z)
		row(t.Format("2006-01-02"), t.Format("15:04"), e.From, e.FromMsg, e.To, e.ToMsg, e.Text)
	}
	w.Flush()
	return b.Bytes()
}

func zoneName(z *time.Location) string {
	if z == time.UTC {
		return "UTC"
	}
	return "local"
}

var printKey = "Ctrl+P" // Command-P on a Mac

var form309 = template.Must(template.New("309").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><title>ICS-309 Communications Log</title>
<style>@page{size:letter;margin:12mm}body{font:11pt Arial,sans-serif;color:#000;background:#fff;margin:16px}table{border-collapse:collapse;width:100%}
td,th{border:1px solid #000;padding:4px 6px;text-align:left;vertical-align:top;overflow-wrap:anywhere}th{font-size:9pt}small{display:block;font-size:8pt}thead{display:table-header-group}tr{break-inside:avoid}
.head td{width:50%;height:34px}.tip{padding:10px;background:#eee;margin-bottom:12px}@media print{.tip{display:none}body{margin:0}}</style>
<div class="tip">Press {{.Key}} to print this or save it as a PDF. It follows the ICS-309 layout. Check whether your agency requires its own form.</div>
<table class="head"><tr><td><b>COMMUNICATIONS LOG</b><br>ICS 309</td><td><small>1. Incident name</small>{{.N.Incident}}</td></tr>
<tr><td><small>2. Operational period</small>{{.N.Period}}</td><td><small>3. Radio net name (for net control) or tactical call</small>{{.N.Net}}</td></tr>
<tr><td colspan="2"><small>4. Radio operator (name, call sign)</small>{{.Op}}</td></tr></table>
<table style="margin-top:-1px"><thead><tr><th style="width:15%">Time ({{.Zone}})</th><th style="width:12%">From call</th><th style="width:8%">Msg #</th><th style="width:12%">To call</th><th style="width:8%">Msg #</th><th>Message</th></tr></thead>
{{range .Rows}}<tr><td>{{.T}}</td><td>{{.E.From}}</td><td>{{.E.FromMsg}}</td><td>{{.E.To}}</td><td>{{.E.ToMsg}}</td><td>{{.E.Text}}</td></tr>{{end}}</table>
<table style="margin-top:-1px"><tr><td style="width:60%"><small>6. Prepared by (name, call sign)</small>{{.Op}}</td><td><small>7. Date and time prepared</small>{{.Now}}</td></tr></table></html>`))

func ics309HTML(n NetLog, c Settings) []byte {
	type row struct {
		T string
		E NetEntry
	}
	z := logZone(n)
	var rows []row
	for _, e := range n.Entries {
		rows = append(rows, row{e.Time.In(z).Format("01/02 15:04"), e})
	}
	var b bytes.Buffer
	form309.Execute(&b, map[string]any{"Key": printKey, "N": n, "Op": operatorOf(n, c), "Zone": zoneName(z), "Rows": rows, "Now": time.Now().In(z).Format("2006-01-02 15:04")})
	return b.Bytes()
}

// plainLine drops line breaks, and the invisible characters that can make text
// look like something else.
func plainLine(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}
