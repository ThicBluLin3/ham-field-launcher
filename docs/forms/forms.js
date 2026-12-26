// The ICS forms: what is on each one, and how to turn a filled one into a PDF,
// plain text for an email, or a file for flmsg. Nothing here touches the page,
// so the PC program and a phone version can use the same forms.
//
// Block numbers and headings follow FEMA's NIMS ICS forms. The ICS-309 is not
// one of FEMA's, and follows the layout that ARES and RACES groups use.
import { Sheet } from "./pdf.js";

const two = n => String(n).padStart(2, "0");
// Times are kept as they are written on the form: 2026-12-26T14:05.
export const stamp = (d, utc) => utc ? d.toISOString().slice(0, 16) : `${d.getFullYear()}-${two(d.getMonth() + 1)}-${two(d.getDate())}T${two(d.getHours())}:${two(d.getMinutes())}`;
const isWhen = s => /^\d{4}-\d\d-\d\dT\d\d:\d\d/.test(s || "");
export const day = s => isWhen(s) ? `${s.slice(5, 7)}/${s.slice(8, 10)}/${s.slice(0, 4)}` : s || "";
export const clock = s => isWhen(s) ? s.slice(11, 16) : "";
export const when = s => isWhen(s) ? `${day(s)} ${clock(s)}` : s || "";
const brief = s => isWhen(s) ? `${s.slice(5, 7)}/${s.slice(8, 10)} ${clock(s)}` : s || "";
const both = (...a) => a.map(x => (x || "").trim()).filter(Boolean).join(", ");

// Fields are [key, label, options]. t: "when" is a date and time, "long" is
// running text, "pick" is a choice. w is the width on screen.
const incident = ["inc", "Incident name"], period = [["from", "Operational period from", { t: "when" }], ["to", "Operational period to", { t: "when" }]];
const prepared = { title: "Prepared by", fields: [["byName", "Name"], ["byPos", "Position or title"], ["bySig", "Signature", { hint: "Type it, or leave empty to sign on paper" }], ["byWhen", "Date and time", { t: "when" }]] };

export const kinds = {
  213: {
    name: "General message", use: "Send a written message or request to someone at the incident.",
    groups: [
      { fields: [["inc", "Incident name (optional)"], ["when", "Date and time", { t: "when" }]] },
      { title: "To and from", fields: [["toName", "To, name"], ["toPos", "To, position"], ["fromName", "From, name"], ["fromPos", "From, position"]] },
      { title: "Message", fields: [["subj", "Subject", { w: "full" }], ["msg", "Message", { t: "long", rows: 8 }]] },
      { title: "Approved by", fields: [["okName", "Name"], ["okPos", "Position or title"], ["okSig", "Signature", { hint: "Type it, or leave empty to sign on paper" }]] },
      { title: "Reply", fold: true, fields: [["reply", "Reply", { t: "long", rows: 4 }], ["reName", "Replied by, name"], ["rePos", "Position or title"], ["reSig", "Signature"], ["reWhen", "Date and time", { t: "when" }]] },
    ], tables: [], about: d => d.subj,
  },
  214: {
    name: "Activity log", use: "Keep notes of what you did during your shift.",
    groups: [{ fields: [incident, ...period] }, { title: "You", fields: [["name", "Name"], ["pos", "ICS position"], ["agency", "Home agency and unit"]] }],
    tables: [
      { key: "log", title: "Activity log", one: "note", note: "what", cols: [["when", "Date and time", { t: "when", w: 200 }], ["what", "What happened"]] },
      { key: "people", title: "Resources assigned", one: "person", cols: [["name", "Name"], ["pos", "ICS position"], ["agency", "Home agency and unit"]] },
    ], last: prepared, about: d => both(d.name, d.pos),
  },
  205: {
    name: "Radio communications plan", use: "List the channels everyone will use.",
    groups: [{ fields: [incident, ...period] }],
    tables: [{
      key: "ch", title: "Channels", one: "channel", ask: true, show: ["fn", "name", "asg", "rx", "tx", "txTone", "mode"],
      cols: [["zone", "Zone or group"], ["no", "Channel number"], ["fn", "Function", { hint: "Command, tactical, support" }], ["name", "Channel name or talkgroup"], ["asg", "Assignment", { hint: "Who uses it" }],
        ["rx", "Receive MHz, N or W", { hint: "147.0300 W" }], ["rxTone", "Receive tone or NAC"], ["tx", "Transmit MHz, N or W", { hint: "147.6300 W" }], ["txTone", "Transmit tone or NAC"], ["mode", "Mode", { t: "pick", from: [["", ""], ["A", "A, analog"], ["D", "D, digital"], ["M", "M, mixed"]] }], ["rem", "Remarks"]],
    }],
    after: [{ title: "Special instructions", fields: [["special", "Special instructions", { t: "long", rows: 3 }]] }], last: { title: "Prepared by (communications unit leader)", fields: prepared.fields.filter(x => x[0] !== "byPos") },
    about: d => `${rows(d, "ch").length} channels`,
  },
  "205A": {
    name: "Communications list", use: "List how to reach each person.",
    groups: [{ fields: [incident, ...period] }],
    tables: [{ key: "people", title: "Contact list", one: "person", cols: [["pos", "Assigned position"], ["name", "Name"], ["how", "Ways to reach them", { hint: "Radio channel, phone, cell" }]] }],
    last: prepared, about: d => `${rows(d, "people").length} people`,
  },
  211: {
    name: "Check-in list", use: "Record who arrived, and when.",
    groups: [{ fields: [incident, ["incNo", "Incident number"], ["start", "Started", { t: "when" }], ["place", "Check-in location", { t: "pick", from: ["", "Base", "Staging Area", "ICP", "Helibase", "Other"].map(x => [x, x]) }], ["placeNote", "Location details"]] }],
    tables: [{
      key: "people", title: "Check-ins", one: "check-in", ask: true, show: ["name", "agency", "in", "contact", "home", "asg"],
      cols: [["name", "Resource name or identifier", { need: true, hint: "Person's name, or a vehicle or team" }], ["in", "Date and time of check-in", { t: "when" }], ["agency", "Agency"], ["contact", "Contact information", { hint: "Radio channel, phone" }], ["home", "Home unit or agency"], ["asg", "Incident assignment"],
        ["state", "State"], ["cat", "Category"], ["kind", "Kind"], ["type", "Type"], ["st", "Strike team or task force", { t: "pick", from: [["", ""], ["ST", "ST, strike team"], ["TF", "TF, task force"]] }], ["order", "Order request number"], ["leader", "Leader's name"], ["count", "Number of people"],
        ["left", "Departure point, date and time"], ["travel", "Method of travel"], ["quals", "Other qualifications"], ["sent", "Data provided to Resources Unit"]],
    }],
    last: prepared, about: d => `${rows(d, "people").length} checked in${d.place ? ", " + d.place : ""}`,
  },
  309: {
    name: "Communications log", use: "Turn your net log into a form to hand in.",
    groups: [{ fields: [incident, ...period, ["net", "Net name or tactical call"], ["op", "Radio operator"]] }],
    tables: [{ key: "log", title: "Messages", one: "entry", note: "msg", cols: [["when", "Date and time", { t: "when", w: 200 }], ["from", "From", { w: 110 }], ["fromNo", "Msg no.", { w: 75 }], ["to", "To", { w: 110 }], ["toNo", "Msg no.", { w: 75 }], ["msg", "Message"]] }],
    last: prepared, about: d => both(d.net, `${rows(d, "log").length} entries`),
  },
};
export const formNo = k => "ICS-" + k;

// rows gives a table's lines, without the empty ones.
export const rows = (d, key) => (d[key] || []).filter(r => Object.entries(r).some(([k, v]) => k !== "src" && String(v ?? "").trim()));

// blank starts a form with what is known already. c holds the incident, the
// user (name, call, pos, agency), and utc.
export function blank(kind, c, now = new Date()) {
  const t = stamp(now, c.utc), me = both(c.name, c.call), by = { byName: me, byPos: c.pos || "", bySig: "", byWhen: t };
  const top = { utc: !!c.utc, inc: c.inc || "", from: c.from || "", to: c.to || "" };
  switch (String(kind)) {
    case "213": return { utc: top.utc, inc: top.inc, when: t, fromName: me, fromPos: c.pos || "" };
    case "214": return { ...top, ...by, name: me, pos: c.pos || "", agency: c.agency || "", log: [], people: [] };
    case "205": return { ...top, ...by, byPos: "", ch: [] };
    case "205A": return { ...top, ...by, people: me ? [{ pos: c.pos || "", name: me, how: "" }] : [] };
    case "211": return { utc: top.utc, inc: top.inc, incNo: c.incNo || "", start: t, ...by, people: [] };
    case "309": return { ...top, ...by, net: c.net || "", op: c.op || me, log: [] };
  }
}

// ---- filling in from the rest of the program ----------------------------

// txOf works out what a repeater listens on from "147.030 +". It gives an empty
// text when there is no one usual answer, so that nobody copies a wrong guess.
export function txOf(freq) {
  const m = /^(\d+(?:\.\d+)?)\s*(?:MHz)?\s*(?:([+-])\s*(\d+(?:\.\d+)?|\.\d+)?\s*(?:MHz|kHz)?)?$/i.exec(String(freq).trim()); if (!m) return "";
  const f = +m[1]; if (!m[2]) return f.toFixed(4);
  const usual = f >= 144 && f <= 148 ? .6 : f >= 222 && f <= 225 ? 1.6 : f >= 420 && f <= 450 || f >= 462.5 && f < 462.75 ? 5 : 0;
  let by = m[3] ? +m[3] : usual; if (by >= 50) by /= 1000; // written in kHz
  return by ? (f + (m[2] === "+" ? by : -by)).toFixed(4) : "";
}
export function fromChannel(c) {
  const rx = /^\d+(\.\d+)?/.exec(c.freq.trim())?.[0];
  return { name: c.name, rx: rx ? (+rx).toFixed(4) : c.freq, tx: txOf(c.freq), txTone: c.tone || "", rem: c.note || "" };
}
// addNet copies net log entries that are not on the form yet, in time order.
// It gives how many it added.
export function addNet(kind, d, net) {
  const key = kind === "211" ? "people" : "log", list = d[key] ||= [], have = new Set(list.map(r => r.src).filter(Boolean)); let n = 0;
  const at = e => stamp(new Date(e.time), d.utc);
  if (kind === "211") {
    const known = new Set(list.map(r => (r.src || r.name || "").toUpperCase()));
    for (const e of net.entries) if (e.from && !known.has(e.from)) { known.add(e.from); list.push({ src: e.from, name: e.from, in: at(e) }); n++; }
    return n;
  }
  for (const e of net.entries) {
    if (have.has(e.id)) continue; n++;
    list.push(kind === "309" ? { src: e.id, when: at(e), from: e.from, fromNo: e.fromMsg, to: e.to, toNo: e.toMsg, msg: e.text }
      : { src: e.id, when: at(e), what: `${e.from}${e.to ? " to " + e.to : ""}${e.text ? ": " + e.text : ""}` });
  }
  if (n) list.sort((a, b) => { const x = a.when || "~", y = b.when || "~"; return x < y ? -1 : x > y ? 1 : 0; }); // no time yet: last
  return n;
}

// ---- out -----------------------------------------------------------------

const clean = s => String(s || "").replace(/[<>:"/\\|?*.\s\u0000-\u001f]+/g, " ").trim();
// fileName has no full stop in it, because flmsg looks for its endings
// anywhere in a name.
export function fileName(f) {
  const d = f.data, what = f.kind === "213" ? d.subj : f.kind === "214" ? d.name : "";
  return [formNo(f.kind), clean(d.inc).slice(0, 40).trim(), clean(what).slice(0, 40).trim(), stamp(new Date(f.made), d.utc).replace("T", " ").replace(":", "")].filter(Boolean).join(" ");
}
export const subject = f => [`${formNo(f.kind)} ${kinds[f.kind].name}`, f.data.inc, f.kind === "213" ? f.data.subj : ""].filter(Boolean).join(" - ").replace(/\s+/g, " ");

const show = (v, o, utc) => o?.t === "when" ? when(v) + (utc && isWhen(v) ? " UTC" : "") : String(v ?? "").trim();
// textOf is the form as plain text.
export function textOf(f) {
  const k = kinds[f.kind], d = f.data, out = [`${k.name.toUpperCase()} (${formNo(f.kind)})`];
  const group = g => {
    const l = g.fields.map(([key, label, o]) => [label, show(d[key], o, d.utc), o]).filter(x => x[1]); if (!l.length) return;
    out.push("", ...(g.title && !(l.length === 1 && l[0][0] === g.title) ? [g.title.toUpperCase()] : []), ...l.map(([a, b, o]) => o?.t === "long" ? `${a}:\n${b}` : `${a}: ${b}`));
  };
  k.groups.forEach(group);
  for (const t of k.tables) {
    const r = rows(d, t.key); if (!r.length) continue;
    out.push("", t.title.toUpperCase());
    for (const x of r) { const c = t.cols.map(([key, label, o]) => [label, show(x[key], o)]).filter(c => c[1]); out.push(t.ask ? "- " + c.map(([a, b]) => `${a}: ${b}`).join("; ") : c.map(c => c[1]).join(" | ")); }
  }
  (k.after || []).forEach(group); if (k.last) group(k.last);
  return out.join("\n") + "\n";
}

const title = (s, name, no) => { const p = s.pdf; p.text(name, s.x, s.y + 12, 14, true); p.text(no, s.x + s.w - 62, s.y + 12, 11, true); s.y += 20; };
export function pdfOf(f) {
  const d = f.data, z = d.utc ? " (UTC)" : "", no = "ICS " + f.kind, k = kinds[f.kind];
  const period = n => ({ w: 5, label: `${n}. Operational Period${z}`, value: `From: ${when(d.from)}\nTo: ${when(d.to)}`, size: 9 });
  const by = (n, more = "") => [{ w: 4, label: `${n}. Prepared by${more}: Name`, value: d.byName, min: 32 }, { w: 3, label: "Position/Title", value: d.byPos }, { w: 4, label: "Signature", value: d.bySig }, { w: 3, label: `Date/Time${z}`, value: when(d.byWhen) }];
  const foot = (i, n) => `${no}${/^205/.test(f.kind) ? " IAP" : ""}, Page ${i} of ${n}`;
  const make = (name, o) => new Sheet(`${formNo(f.kind)} ${name}`, { footer: foot, ...o, head: s => { title(s, name.toUpperCase(), `(${no})`); o.head(s); } });
  const list = (key, keys, t = brief) => rows(d, key).map(r => keys.map(c => ["when", "in"].includes(c) ? t(r[c]) : r[c] || ""));
  switch (f.kind) {
    case "213": {
      const ok = [{ w: 4, label: "8. Approved by: Name", value: d.okName, min: 34 }, { w: 4, label: "Signature", value: d.okSig }, { w: 3, label: "Position/Title", value: d.okPos }];
      const s = make("General Message", { head: s => {
        s.row([{ w: 1, label: "1. Incident Name (Optional)", value: d.inc }]); s.row([{ w: 1, label: "2. To (Name and Position)", value: both(d.toName, d.toPos) }]); s.row([{ w: 1, label: "3. From (Name and Position)", value: both(d.fromName, d.fromPos) }]);
        s.row([{ w: 6, label: "4. Subject", value: d.subj }, { w: 2, label: "5. Date", value: day(d.when) }, { w: 2, label: `6. Time${z}`, value: clock(d.when) }]);
      } });
      s.block("7. Message", d.msg, 260); if (s.room < s.height(ok)) s.next(); s.row(ok);
      const re = [{ w: 4, label: "10. Replied by: Name", value: d.reName, min: 34 }, { w: 3, label: "Position/Title", value: d.rePos }, { w: 4, label: "Signature", value: d.reSig }, { w: 3, label: `Date/Time${z}`, value: when(d.reWhen) }], h = s.height(re);
      s.block("9. Reply", d.reply, Math.max(60, s.room - h)); if (s.room < h) s.next(); s.row(re);
      return s.done();
    }
    case "214": {
      const s = make("Activity Log", { tail: by(8), head: s => s.row([{ w: 5, label: "1. Incident Name", value: d.inc }, period(2)]) });
      s.row([{ w: 1, label: "3. Name", value: d.name }, { w: 1, label: "4. ICS Position", value: d.pos }, { w: 1, label: "5. Home Agency (and Unit)", value: d.agency }]);
      s.table("6. Resources Assigned", [{ name: "Name", w: 1 }, { name: "ICS Position", w: 1 }, { name: "Home Agency (and Unit)", w: 1 }], list("people", ["name", "pos", "agency"]), { fill: 8 });
      s.table("7. Activity Log", [{ name: "Date/Time" + z, w: 1 }, { name: "Notable Activities", w: 5 }], list("log", ["when", "what"]));
      return s.done();
    }
    case "205": {
      const s = make("Incident Radio Communications Plan", { wide: true, tail: by(6, " (Communications Unit Leader)").filter(c => c.label !== "Position/Title"), head: s => s.row([{ w: 5, label: "1. Incident Name", value: d.inc }, { w: 3, label: `2. Date/Time Prepared${z}`, value: when(d.byWhen) }, period(3)]) });
      s.table("4. Basic Radio Channel Use", [["Zone Grp.", 3], ["Ch #", 2.4], ["Function", 6], ["Channel Name/Trunked Radio System Talkgroup", 10], ["Assignment", 7], ["RX Freq N or W", 6], ["RX Tone/NAC", 4.6], ["TX Freq N or W", 6], ["TX Tone/NAC", 4.6], ["Mode (A, D, or M)", 3.6], ["Remarks", 11]].map(([name, w]) => ({ name, w })),
        list("ch", ["zone", "no", "fn", "name", "asg", "rx", "rxTone", "tx", "txTone", "mode", "rem"]), { size: 8, keep: 62 });
      s.block("5. Special Instructions", d.special, Math.max(56, s.room));
      return s.done();
    }
    case "205A": {
      const s = make("Communications List", { tail: by(4), head: s => s.row([{ w: 5, label: "1. Incident Name", value: d.inc }, period(2)]) });
      s.table("3. Basic Local Communications Information", [{ name: "Incident Assigned Position", w: 3 }, { name: "Name (Alphabetized)", w: 3 }, { name: "Method(s) of Contact (phone, pager, cell, etc.)", w: 5 }], list("people", ["pos", "name", "how"]).sort((a, b) => a[1].localeCompare(b[1])));
      return s.done();
    }
    case "211": {
      const s = make("Incident Check-In List", { wide: true, tail: by(17), head: s => s.row([{ w: 5, label: "1. Incident Name", value: d.inc }, { w: 3, label: "2. Incident Number", value: d.incNo }, { w: 5, label: "3. Check-In Location", value: both(d.place, d.placeNote) }, { w: 3, label: `4. Start Date/Time${z}`, value: when(d.start) }]) });
      s.table("Check-In Information (5 is the resource: state, agency, category, kind, type, name or identifier, ST or TF)", [["5. State", 3], ["Agency", 4.6], ["Cat.", 3], ["Kind", 3], ["Type", 3], ["Resource Name or Identifier", 8], ["ST or TF", 2.4], ["6. Order Request #", 4.4], ["7. Date/Time Check-In" + z, 5], ["8. Leader's Name", 5.6], ["9. Total Number of Personnel", 5], ["10. Incident Contact Information", 6.6], ["11. Home Unit or Agency", 5.6], ["12. Departure Point, Date and Time", 6], ["13. Method of Travel", 4.8], ["14. Incident Assign- ment", 5.4], ["15. Other Qualifi- cations", 5], ["16. Data Provided to Resources Unit", 5]].map(([name, w]) => ({ name, w })),
        list("people", ["state", "agency", "cat", "kind", "type", "name", "st", "order", "in", "leader", "count", "contact", "home", "left", "travel", "asg", "quals", "sent"]), { size: 7 });
      return s.done();
    }
    case "309": {
      const s = make("Communications Log", { tail: by(6), head: s => { s.row([{ w: 5, label: "1. Incident Name", value: d.inc }, period(2)]); s.row([{ w: 1, label: "3. Radio Net Name (for NCS) or Position/Tactical Call", value: d.net }, { w: 1, label: "4. Radio Operator (Name, Call Sign)", value: d.op }]); } });
      s.table("5. Communications Log", [{ name: "Time" + z, w: 3 }, { name: "From: Call Sign/ID", w: 3 }, { name: "Msg #", w: 1.6 }, { name: "To: Call Sign/ID", w: 3 }, { name: "Msg #", w: 1.6 }, { name: "Message", w: 11 }], list("log", ["when", "from", "fromNo", "to", "toNo", "msg"]));
      return s.done();
    }
  }
  throw new Error(`There is no page for ${k?.name || f.kind}.`);
}

// flmsg's own files. It has no ICS-211. A form with more lines than flmsg holds
// becomes several files.
export const flmsgKinds = { 213: { ext: ".213", tag: "ics213" }, 214: { ext: ".214", tag: "ics214", most: 16 }, 205: { ext: ".205", tag: "ics205", most: 20 }, "205A": { ext: ".25A", tag: "ics205a", most: 32 }, 309: { ext: ".309", tag: "ics309", most: 34 } };
export function flmsgOf(f) {
  const k = flmsgKinds[f.kind], d = f.data, z = d.utc ? "Z" : ""; if (!k) return null;
  const iso = s => isWhen(s) ? s.slice(0, 10) : s || "", hm = s => clock(s) && clock(s) + z, full = s => isWhen(s) ? `${iso(s)} ${hm(s)}` : s || "", short = s => isWhen(s) ? `${brief(s)}${z}` : s || "";
  const file = lines => `<flmsg>4.0.23\n<${k.tag}>\n` + lines.map(([tag, v, long]) => {
    v = String(v ?? "").replace(/\r\n?/g, "\n").trim(); if (!long) v = v.replace(/\s+/g, " ");
    return v ? `${tag}${new TextEncoder().encode(v).length} ${v}\n` : "";
  }).join("");
  const split = (list, most) => { const out = []; do out.push(list.slice(out.length * most, (out.length + 1) * most)); while (out.length * most < list.length); return out; };
  const span = [[":dfm:", iso(d.from)], [":tfm:", hm(d.from)], [":dto:", iso(d.to)], [":tto:", hm(d.to)]], prep = both(d.byName, d.byPos);
  switch (f.kind) {
    case "213": return [file([[":inc:", d.inc], [":to:", d.toName], [":p1:", d.toPos], [":fm:", d.fromName], [":p2:", d.fromPos], [":d1:", iso(d.when)], [":t1:", hm(d.when)], [":sb:", d.subj], [":s1:", d.okName || d.okSig], [":p3:", d.okPos], [":s2:", d.reName || d.reSig], [":p4:", d.rePos], [":d2:", iso(d.reWhen)], [":t2:", hm(d.reWhen)], [":mg:", d.msg, 1], [":rp:", d.reply, 1]])];
    case "214": {
      const log = split(rows(d, "log"), k.most), people = split(rows(d, "people"), k.most);
      return Array.from({ length: Math.max(log.length, people.length) }, (_, i) => file([[":inc:", d.inc], [":dat:", iso(d.byWhen)], [":tim:", hm(d.byWhen)], [":opp:", [full(d.from), full(d.to)].filter(Boolean).join(" to ")], [":und:", d.agency], [":unl:", both(d.name, d.pos)], [":pre:", prep],
        ...(people[i] || []).flatMap((r, n) => [[`:nam[${n}]:`, r.name], [`:pos[${n}]:`, r.pos], [`:hom[${n}]:`, r.agency]]), ...(log[i] || []).flatMap((r, n) => [[`:at[${n}]:`, short(r.when)], [`:ev[${n}]:`, r.what]])]));
    }
    case "205": {
      const all = rows(d, "ch").map(r => ({ ...r, rem: both(r.zone && "Zone " + r.zone, r.no && "Ch " + r.no, r.rem) })); if (d.special?.trim()) all.push({ fn: "Special instructions", rem: d.special }); // flmsg has no box for them
      return split(all, k.most).map(l => file([[":nam:", d.inc], [":dt1:", full(d.byWhen)], [":dt2:", full(d.from)], [":dt3:", full(d.to)], ...l.flatMap((r, n) => [["func", r.fn], ["chan", r.name], ["asgn", r.asg], ["rxfq", r.rx], ["rxtn", r.rxTone], ["txfq", r.tx], ["txtn", r.txTone], ["mode", r.mode], ["rmrk", r.rem]].map(([t, v]) => [`:${t}${two(n)}:`, v])), [":prp:", prep]]));
    }
    case "205A": return split(rows(d, "people"), k.most).map(l => file([[":inc:", d.inc], ...span, [":pre:", d.byName], [":pos:", d.byPos], [":dtm:", full(d.byWhen)], ...l.flatMap((r, n) => [[`:asg[${n}]:`, r.pos], [`:nam[${n}]:`, r.name], [`:inf[${n}]:`, r.how]])]));
    case "309": { const no = (c, n) => [c, n && "#" + n].filter(Boolean).join(" "); return split(rows(d, "log"), k.most).map(l => file([[":inc:", d.inc], ...span, [":pre:", prep], [":dtm:", full(d.byWhen)], [":net:", d.net], [":opr:", d.op], ...l.flatMap((r, n) => [[`:tm[${n}]:`, short(r.when)], [`:to[${n}]:`, no(r.to, r.toNo)], [`:fm[${n}]:`, no(r.from, r.fromNo)], [`:msg[${n}]:`, r.msg]])])); }
  }
}
