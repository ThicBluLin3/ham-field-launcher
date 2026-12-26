// Run with: node --test forms.test.mjs (go test runs it too, where node is installed)
import test from "node:test";
import assert from "node:assert/strict";
import { kinds, blank, rows, txOf, fromChannel, addNet, textOf, pdfOf, fileName, flmsgOf, flmsgKinds } from "./web/forms.js";
import { wrap, widthOf } from "./web/pdf.js";

const me = { inc: "Flood drill", from: "2026-12-26T08:00", to: "2026-12-26T20:00", name: "Pat Doe", call: "K0TST", pos: "Radio Operator", agency: "County RACES" };
const form = (kind, data) => ({ kind, made: "2026-12-26T14:05:00Z", data: { ...blank(kind, me, new Date(2026, 11, 26, 9, 5)), ...data } });
const pages = f => { const s = Buffer.from(pdfOf(f)).toString("latin1"); return { s, n: +/\/Count (\d+)/.exec(s)[1], text: [...s.matchAll(/<([0-9a-f]+)> Tj/g)].map(m => Buffer.from(m[1], "hex").toString("latin1")).join("\n") }; };

test("transmit frequencies are worked out only when there is one usual answer", () => {
  for (const [a, b] of [["147.030 +", "147.6300"], ["146.940 -", "146.3400"], ["443.450 +", "448.4500"], ["224.500 -", "222.9000"], ["146.520", "146.5200"], ["147.030 + 600 kHz", "147.6300"], ["146.94-0.6", "146.3400"], ["462.550 +", "467.5500"],
    ["53.010 -", ""], ["29.660 -", ""], ["927.5 -", ""], ["147.030 split 146.5", ""], ["", ""]]) assert.equal(txOf(a), b, a);
  assert.deepEqual(fromChannel({ name: "W2IQ", freq: "147.030 +", tone: "156.7", note: "" }), { name: "W2IQ", rx: "147.0300", tx: "147.6300", txTone: "156.7", rem: "" });
});

test("net log entries are added once, in time order", () => {
  const net = { entries: [{ id: "a", time: "2026-12-26T10:00:00Z", from: "K0ABC", to: "NET", text: "On scene", fromMsg: "3" }, { id: "b", time: "2026-12-26T11:00:00Z", from: "K0ABC", to: "NET", text: "" }] };
  const d = { utc: true, log: [{ when: "2026-12-26T10:30", what: "Mine" }, { when: "", what: "No time" }] };
  assert.equal(addNet("214", d, net), 2); assert.equal(addNet("214", d, net), 0);
  assert.deepEqual(d.log.map(r => r.what), ["K0ABC to NET: On scene", "Mine", "K0ABC to NET", "No time"]);
  const c = { utc: true, people: [] }; assert.equal(addNet("211", c, net), 1); c.people[0].name = "Sam"; assert.equal(addNet("211", c, net), 0);
  assert.equal(c.people[0].in, "2026-12-26T10:00");
});

test("every form makes a PDF and text with all that was filled in", () => {
  for (const [kind, k] of Object.entries(kinds)) {
    const want = [], fill = (key, o) => { if (o?.t === "when") return "2026-12-26T09:05"; if (o?.t === "pick") return o.from.at(-1)[0] ?? ""; const v = "z" + want.length + "z"; want.push(v); return v; };
    const d = { ...blank(kind, me) };
    for (const g of [...k.groups, ...(k.after || []), ...(k.last ? [k.last] : [])]) for (const [key, , o] of g.fields) d[key] = fill(key, o);
    for (const t of k.tables) d[t.key] = Array.from({ length: 90 }, () => Object.fromEntries(t.cols.map(([key, , o]) => [key, fill(key, o)])));
    const f = { kind, made: "2026-12-26T14:05:00Z", data: d }, p = pages(f), t = textOf(f), joined = p.text.replaceAll("\n", ""); // narrow columns cut long words
    for (const v of want) { assert.ok(joined.includes(v), `ICS-${kind} PDF lacks ${v}`); assert.ok(t.includes(v), `ICS-${kind} text lacks ${v}`); }
    if (k.tables.length) assert.ok(p.n > 1); assert.ok(p.text.includes(`Page ${p.n} of ${p.n}`));
    const start = +/startxref\n(\d+)/.exec(p.s)[1]; assert.equal(p.s.slice(start, start + 4), "xref");
  }
});

test("empty forms fit on one page", () => { for (const kind of Object.keys(kinds)) assert.equal(pages(form(kind)).n, 1, kind); });

test("a very long message, and a line longer than a page, are not cut off", () => {
  const long = Array.from({ length: 1500 }, (_, i) => "w" + i).join(" "), all = s => { for (const w of ["w0", "w700", "w1499"]) assert.match(s, new RegExp(`\\b${w}\\b`)); };
  const a = pages(form("213", { msg: long, reply: long })); all(a.text); assert.ok(a.n > 1);
  all(pages(form("214", { log: [{ when: "", what: long }] })).text);
});

test("text is measured, broken and encoded for the PDF", () => {
  assert.equal(Math.round(widthOf("Hello", 1000)), 2278);
  for (const l of wrap("A".repeat(200) + " b", 100, 10)) assert.ok(widthOf(l, 10) <= 100);
  assert.deepEqual(wrap("a\n\nb\n", 100, 10), ["a", "", "b"]);
  assert.match(pages(form("213", { msg: "café – “ok” 日 (a) \\" })).text, /caf\u00e9 \u0096 \u0093ok\u0094 \? \(a\) \\/);
});

test("flmsg files count bytes, and split when flmsg would run out of lines", () => {
  const [a] = flmsgOf(form("213", { toName: "EOC", subj: "Cots", msg: "Send café\r\ncots" }));
  assert.match(a, /^<flmsg>4\.0\.23\n<ics213>\n:inc:11 Flood drill\n:to:3 EOC\n/); assert.ok(a.includes(":mg:15 Send café\ncots\n")); assert.ok(a.includes(":d1:10 2026-12-26\n:t1:5 09:05\n"));
  const log = Array.from({ length: 33 }, (_, i) => ({ when: "2026-12-26T09:05", what: "n" + i })), parts = flmsgOf(form("214", { log }));
  assert.equal(parts.length, 3); assert.ok(parts[0].includes(":ev[15]:3 n15\n")); assert.ok(parts[1].includes(":ev[0]:3 n16\n")); assert.ok(parts[2].includes(":ev[0]:3 n32\n"));
  assert.equal(flmsgOf(form("211")), null);
  for (const k of Object.keys(flmsgKinds)) assert.equal(flmsgOf(form(k)).length, 1);
});

test("file names are safe, and hold no full stop", () => {
  assert.match(fileName(form("213", { inc: "A/B: 1.213", subj: "x?\n.." })), /^ICS-213 A B 1 213 x 2026-12-26 \d{4}$/);
  assert.equal(rows({ log: [{ src: "a", what: " " }, { what: "x" }] }, "log").length, 1);
});
