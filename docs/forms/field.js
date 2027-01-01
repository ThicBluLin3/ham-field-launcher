// The POTA spots and contact log pages of the phone version. Spots and park
// names come from POTA's own server. The log never leaves the phone by itself.
import { bandOf, bandNames, latLonToGrid, path } from "./calc.js";

const POTA = "https://api.pota.app/";
// The App Store app leaves out spots and park names. POTA said on January 1, 2027
// that its server is not for other programs yet, and a public one is planned.
const online = !globalThis.lprNative;
export const modes = ["SSB", "CW", "FT8", "FT4", "FM", "AM", "JS8", "PSK31", "RTTY", "OLIVIA", "C4FM", "DMR", "DSTAR"];
const report = m => /^(FT8|FT4|JS8)$/.test(m) ? "-10" : /^(CW|RTTY|PSK31|OLIVIA)$/.test(m) ? "599" : "59";

// parkRef tidies a park's number, so "us5" and "US-0005" are the same. It gives
// null when it cannot be one, and an empty text for none.
export function parkRef(s) {
  s = String(s || "").trim().toUpperCase().replace(/\s+/g, ""); if (!s) return "";
  const m = /^([A-Z0-9]{1,4})-(\d{1,6})$/.exec(s) || /^([A-Z]{1,4})(\d{1,6})$/.exec(s);
  return m ? `${m[1]}-${m[2].padStart(4, "0")}` : null;
}
const callsign = s => { s = String(s || "").trim().toUpperCase(); return /^[A-Z0-9/]{3,15}$/.test(s) && /\d/.test(s) && /[A-Z]/.test(s) ? s : null; };

// ---- the file for POTA and logbooks, as export.go makes it ----
const submodes = { FT4: "MFSK", JS8: "MFSK", PSK31: "PSK", PSK63: "PSK", USB: "SSB", LSB: "SSB", C4FM: "DIGITALVOICE", DMR: "DIGITALVOICE", DSTAR: "DIGITALVOICE" };
export function adif(list) {
  const field = (name, v) => { v = [...String(v ?? "").trim()].map(c => c >= " " && c <= "~" ? c : "?").join(""); return v ? `<${name}:${v.length}>${v} ` : ""; };
  return "Let's Play Radio contact log\r\n" + field("ADIF_VER", "3.1.4") + field("PROGRAMID", "LetsPlayRadioPhone") + "<EOH>\r\n" + list.map(q => {
    const t = new Date(q.time).toISOString(), parent = submodes[q.mode];
    return field("STATION_CALLSIGN", q.myCall) + field("CALL", q.call) + field("QSO_DATE", t.slice(0, 10).replace(/-/g, "")) + field("TIME_ON", t.slice(11, 19).replace(/:/g, "")) + field("BAND", q.band.toUpperCase()) + field("FREQ", q.freq)
      + field("MODE", parent || q.mode) + (parent ? field("SUBMODE", q.mode) : "") + field("RST_SENT", q.sent) + field("RST_RCVD", q.rcvd) + field("MY_GRIDSQUARE", q.myGrid)
      + (q.myRef ? field("MY_SIG", "POTA") + field("MY_SIG_INFO", q.myRef) : "") + (q.theirRef ? field("SIG", "POTA") + field("SIG_INFO", q.theirRef) : "") + field("COMMENT", q.notes) + "<EOR>\r\n";
  }).join("");
}

// readSpots takes POTA's list and keeps the newest spot of each station.
export function readSpots(list) {
  const newest = new Map(), home = c => String(c || "").toUpperCase().split("/").reduce((a, b) => b.length > a.length ? b : a, "");
  for (const x of list) {
    const time = Date.parse(String(x.spotTime).replace(/Z?$/, "Z")), s = { time, call: String(x.activator || ""), mhz: +x.frequency / 1000 || 0, mode: String(x.mode || "").toUpperCase(), ref: String(x.reference || ""), name: String(x.name || ""), where: String(x.locationDesc || ""), note: String(x.comments || ""), by: String(x.spotter || ""), lat: x.latitude, lon: x.longitude };
    if (!s.call || !time) continue;
    s.self = home(s.by) === home(s.call); s.off = /\bqrt\b/i.test(s.note);
    if (typeof s.lat !== "number" || typeof s.lon !== "number" || !s.lat && !s.lon) s.lat = s.lon = null;
    const id = s.call + s.ref, o = newest.get(id); if (!o || o.time < s.time) newest.set(id, s);
  }
  return [...newest.values()].sort((a, b) => b.time - a.time);
}

const KL = "ics.log", KS = "ics.spots";
// app gives the helpers of app.js.
export function fieldPages(app) {
  const { $, esc, on, page, dlg, sheet, toast, go, back, top, read, put, some, here, details, share } = app;
  let L, feed;
  // L is { park, parkName, at: where the phone is, draft, entries, saved }.
  function load() { const v = read(KL) || {}; L = { park: "", parkName: "", at: null, draft: {}, saved: {}, ...v, entries: Array.isArray(v.entries) ? v.entries : [] }; feed ||= read(KS); }
  load();
  const keep = change => { const next = { ...L, ...change }; if (!put(KL, next)) return false; L = next; return true; };
  const day = t => new Date(t).toISOString().slice(0, 10), utc = t => new Date(t).toISOString().slice(11, 16), us = d => `${d.slice(5, 7)}/${d.slice(8)}/${d.slice(0, 4)}`;
  const mhz = f => f ? String(+(+f).toFixed(4)) : "";
  const cancel = `<button type="button" class="btn" data-close>Cancel</button>`;
  const link = (url, text) => `<a href="${url}" target="_blank" rel="noopener noreferrer">${text}</a>`;
  async function ask(what) { const c = new AbortController(), t = setTimeout(() => c.abort(), 15000); try { const r = await fetch(POTA + what, { signal: c.signal, cache: "no-store", credentials: "omit", referrerPolicy: "no-referrer" }); if (!r.ok) throw new Error(r.status); return await r.json(); } finally { clearTimeout(t); } }

  // The phone's place is asked for only when the user taps for it.
  const locate = () => new Promise(done => {
    if (!navigator.geolocation) { toast("This browser can't tell where you are."); return done(false); }
    navigator.geolocation.getCurrentPosition(p => { const { latitude: lat, longitude: lon } = p.coords; done(keep({ at: { lat, lon, grid: latLonToGrid(lat, lon) } })); },
      e => { toast(e.code === 1 ? "Location is turned off for this page. You can allow it in the phone's settings." : "The phone could not find where you are. Try again under open sky."); done(false); }, { enableHighAccuracy: true, timeout: 20000, maximumAge: 60000 });
  });
  const compass = d => ["N", "NE", "E", "SE", "S", "SW", "W", "NW"][Math.round(d / 45) % 8];
  const away = s => { if (!L.at || s.lat == null) return ""; const p = path(L.at, s); return `${Math.round(p.km * .621371).toLocaleString("en-US")} miles ${compass(p.deg)}`; };

  // ---- spots ----
  const view = { band: "", mode: "", near: false }; let busy = false, failed = false, shown = [];
  const ago = t => { const m = Math.max(0, Math.round((Date.now() - t) / 6e4)); return m < 1 ? "just now" : m < 60 ? `${m} min ago` : m < 2880 ? `${some(Math.round(m / 60), "hour")} ago` : `${Math.round(m / 1440)} days ago`; };
  function spots() {
    top("POTA spots", "Stations on the air in parks");
    const opt = (l, v, all) => `<option value="">${all}</option>` + l.map(x => `<option ${x === v ? "selected" : ""}>${x}</option>`).join("");
    page.innerHTML = `<div class="two pair"><label>Band<select id="band">${opt(bandNames, view.band, "All bands")}</select></label><label>Mode<select id="mode">${opt(["SSB", "CW", "FT8", "FT4", "FM"], view.mode, "All modes")}</select></label></div>
    <div class="row"><button class="btn" id="near"></button><button class="btn" id="again">Update</button></div><p class="small dim gap" id="state" role="status"></p><div id="spots"></div>
    <p class="small dim">Spots come from ${link("https://pota.app/", "pota.app")}. To spot yourself, sign in there.</p>`;
    on("#band", "change", e => { view.band = e.target.value; spotList(); }); on("#mode", "change", e => { view.mode = e.target.value; spotList(); });
    on("#again", "click", refresh); on("#near", "click", async () => { if (view.near) view.near = false; else { if (!await locate()) return; view.near = true; } if (here() === "spots") spotList(); });
    spotList(); refresh();
  }
  async function refresh() {
    if (busy) return; busy = true; spotState();
    try { feed = { at: Date.now(), list: readSpots(await ask("spot/activator")) }; failed = false; put(KS, feed); } catch { failed = true; }
    busy = false; if (here() === "spots") spotList();
  }
  function spotState() {
    const n = $("#state"); if (!n) return;
    n.textContent = busy && !feed ? "Getting the spots." : !feed ? "Couldn't get the spots. They need internet." : failed ? `Couldn't update. The last update was ${ago(feed.at)}, so some stations may be gone.` : `${some(shown.length, "station")}, updated ${ago(feed.at)}.`;
    n.classList.toggle("warnline", failed);
  }
  function spotList() {
    const box = $("#spots"); if (!box) return;
    // Old spots go, counted from when the list was fetched so an offline list stays.
    const cut = (feed?.at || 0) - 45 * 6e4, is = s => !view.mode || (view.mode === "SSB" ? /^(SSB|USB|LSB)$/ : new RegExp("^" + view.mode)).test(s.mode);
    shown = (feed?.list || []).filter(s => !s.off && s.time > cut && is(s) && (!view.band || bandOf(s.mhz) === view.band));
    if (view.near && L.at) shown.sort((a, b) => (a.lat == null) - (b.lat == null) || (a.lat == null ? 0 : path(L.at, a).km - path(L.at, b).km));
    $("#near").textContent = view.near ? "Show newest first" : "Show nearest first";
    box.innerHTML = shown.length ? `<ul class="items">${shown.map((s, i) => `<li><button class="item" data-s="${i}"><b class="ends"><span>${esc(s.call)}</span><span>${mhz(s.mhz)} ${esc(s.mode)}</span></b><span>${esc([s.ref, s.name].filter(Boolean).join(", "))}</span><span>${esc([s.where, away(s), ago(s.time)].filter(Boolean).join(". "))}</span></button></li>`).join("")}</ul>` : feed ? "<p>No stations match right now.</p>" : "";
    on("[data-s]", "click", e => spot(shown[e.currentTarget.dataset.s]), box); spotState();
  }
  function spot(s) {
    sheet(`<h2 tabindex="-1" autofocus>${esc(s.call)}</h2><p><b>${mhz(s.mhz)} MHz ${esc(s.mode)}</b></p><p>${esc([s.ref, s.name, s.where].filter(Boolean).join(", "))}</p>${away(s) ? `<p>${away(s)} of you</p>` : ""}${s.note ? `<p>${esc(s.note)}</p>` : ""}<p class="small dim">${s.self ? "Spotted themselves" : "Spotted by " + esc(s.by || "another station")}, ${ago(s.time)}.</p><div class="row"><button class="btn" data-close>Close</button><button class="btn main" id="log">Log this contact</button></div>`);
    on("#log", "click", () => {
      const mode = /^[UL]SB$/.test(s.mode) ? "SSB" : s.mode || "SSB";
      if (keep({ draft: { call: s.call, freq: mhz(s.mhz), mode, sent: report(mode), rcvd: report(mode), theirRef: s.ref, notes: "" } })) { dlg.close(); go("log"); }
    }, dlg);
  }
  setInterval(() => { if (here() === "spots" && document.visibilityState === "visible" && !dlg.open) { if (Date.now() - (feed?.at || 0) > 6e4) refresh(); else spotState(); } }, 15000);

  // ---- the log ----
  // Contacts are kept by park and UTC day, because each UTC day at a park is its own activation.
  const keyOf = q => `${q.myRef}|${day(q.time)}`, inKey = k => L.entries.filter(q => keyOf(q) === k), nameOf = k => { const [r, d] = k.split("|"); return `${r || "No park"}, ${us(d)}`; };
  const counted = l => new Set(l.map(q => [q.call, q.band, q.mode].join())).size;
  const cards = l => `<ul class="items">${[...l].reverse().map(q => `<li><button class="item" data-q="${esc(q.id)}"><b class="ends"><span>${esc(q.call)}</span><span>${esc(q.freq)} ${esc(q.mode)}</span></b><span>${esc([`${utc(q.time)} UTC`, `sent ${q.sent}, got ${q.rcvd}`, q.theirRef].filter(Boolean).join(". "))}</span>${q.notes ? `<span>${esc(q.notes)}</span>` : ""}</button></li>`).join("")}</ul>`;
  const boxes = v => `<div class="pair"><label class="full">Callsign<input name="call" value="${esc(v.call)}" maxlength="15" autocapitalize="characters" autocorrect="off" spellcheck="false" autocomplete="off"></label>
    <label>MHz<input name="freq" value="${esc(v.freq)}" inputmode="decimal" placeholder="14.285" maxlength="12" autocomplete="off"></label><label>Mode<select name="mode">${(modes.includes(v.mode) ? modes : [v.mode, ...modes]).map(m => `<option ${m === v.mode ? "selected" : ""}>${esc(m)}</option>`).join("")}</select></label>
    <label>Sent<input name="sent" value="${esc(v.sent)}" maxlength="8" autocomplete="off"></label><label>Received<input name="rcvd" value="${esc(v.rcvd)}" maxlength="8" autocomplete="off"></label>
    <label>Their park, if any<input name="theirRef" value="${esc(v.theirRef)}" maxlength="12" autocapitalize="characters" autocorrect="off" spellcheck="false" autocomplete="off"></label><label>Notes<input name="notes" value="${esc(v.notes)}" maxlength="200" autocomplete="off"></label></div>`;
  // check gives a tidy contact, or says what is wrong and gives null.
  function check(form) {
    const d = Object.fromEntries([...new FormData(form)].map(([k, v]) => [k, v.trim()])), wrong = (name, why) => { toast(why); form.elements[name].focus(); return null; };
    d.call = callsign(d.call); if (!d.call) return wrong("call", "Enter their callsign, such as W1AW.");
    d.freq = d.freq.replace(",", "."); d.band = /^\d+(\.\d+)?$/.test(d.freq) ? bandOf(+d.freq) : ""; if (!d.band) return wrong("freq", "That frequency isn't in an amateur band. Enter it in MHz, such as 14.285.");
    d.theirRef = parkRef(d.theirRef); if (d.theirRef === null) return wrong("theirRef", "Enter their park like US-0005, or leave it empty.");
    return d;
  }
  const onMode = form => form.elements.mode.addEventListener("change", () => { form.elements.sent.value = form.elements.rcvd.value = report(form.elements.mode.value); });

  function log() {
    top("Contacts", "Kept on this phone");
    const me = callsign(details().call), last = L.entries.at(-1), mode = last?.mode || "SSB", v = { call: "", freq: last?.freq || "", mode, sent: report(mode), rcvd: report(mode), theirRef: "", notes: "", ...L.draft };
    const key = `${L.park}|${day(Date.now())}`, now = inKey(key), n = counted(now), days = [...new Set(L.entries.map(keyOf))].filter(k => k !== key).sort((a, b) => b.split("|")[1].localeCompare(a.split("|")[1]));
    page.innerHTML = `<ul class="items"><li><button class="item" id="place"><b>${esc([me || "Set your callsign", L.park && `at ${L.park}`].filter(Boolean).join(" "))}</b><span>${L.park ? esc([L.parkName, L.at && `Grid ${L.at.grid}`].filter(Boolean).join(". ")) || "Tap to change" : "Activating a park? Tap to add it."}</span></button></li></ul>
    ${L.park ? `<p><b>${some(n, "contact")} today.</b> ${n >= 10 ? "That's enough for POTA." : `${10 - n} more for a POTA activation.`} <span class="dim">The day ends at 0000 UTC.</span></p>` : ""}
    <form class="panel" id="qso">${boxes(v)}<p class="small dim" id="dup" role="status"></p><button class="btn main wide">Log it</button></form>
    ${now.length ? `<h2>Today</h2>${cards(now)}<button class="btn wide" id="out">Save today's log as a file</button>` : ""}
    ${days.length ? `<h2>Earlier logs</h2><ul class="items">${days.map(k => { const l = inKey(k); return `<li><button class="item" data-k="${esc(k)}"><b>${esc(nameOf(k))}</b><span>${some(l.length, "contact")}</span>${savedNote(k, l)}</button></li>`; }).join("")}</ul>` : ""}`;
    const form = $("#qso"), usual = "The time is added for you, in UTC.";
    const dup = () => { const c = form.call.value.trim().toUpperCase(), d = c && now.find(q => q.call === c && q.mode === form.mode.value && q.band === bandOf(+form.freq.value)), n = $("#dup"); n.textContent = d ? `You logged ${c} at ${utc(d.time)} UTC on this band and mode.` : usual; n.classList.toggle("warnline", !!d); };
    onMode(form); dup();
    const draft = () => { dup(); keep({ draft: Object.fromEntries(new FormData(form)) }); };
    form.addEventListener("input", draft); form.addEventListener("change", draft);
    form.addEventListener("submit", e => {
      e.preventDefault(); if (!me) return place(); const d = check(form); if (!d) return;
      const q = { id: crypto.randomUUID(), time: new Date().toISOString(), ...d, myRef: L.park, myCall: me, myGrid: L.at?.grid || "", changed: Date.now() };
      if (keep({ entries: [...L.entries, q], draft: { freq: d.freq, mode: d.mode } })) { log(); toast(`Logged ${d.call}.`); $("#qso").call.focus({ preventScroll: true }); }
    });
    on("#place", "click", place); on("#out", "click", () => out(key)); on("[data-k]", "click", e => go("logs/" + encodeURIComponent(e.currentTarget.dataset.k)));
    on("[data-q]", "click", e => edit(e.currentTarget.dataset.q));
  }
  const savedNote = (k, l) => !L.saved[k] ? `<span class="Fair">Not saved as a file yet</span>` : l.some(q => q.changed > L.saved[k]) ? `<span class="Fair">Changed since you saved the file</span>` : `<span class="Good">Saved as a file</span>`;
  function oldLog(k) {
    const l = inKey(k); top(nameOf(k), some(l.length, "contact"));
    page.innerHTML = `${cards(l)}<div class="row"><button class="btn bad" id="rm">Delete this log</button><button class="btn main" id="out">Save as a file</button></div>`;
    on("[data-q]", "click", e => edit(e.currentTarget.dataset.q)); on("#out", "click", () => out(k));
    on("#rm", "click", () => {
      sheet(`<h2>Delete this log?</h2><p>${some(l.length, "contact")} will be removed from this phone.${L.saved[k] ? "" : " <b>You haven't saved it as a file.</b>"}</p><div class="row"><button class="btn" data-close>Keep it</button><button class="btn bad" id="yes">Delete</button></div>`);
      on("#yes", "click", () => { const saved = { ...L.saved }; delete saved[k]; if (keep({ entries: L.entries.filter(q => keyOf(q) !== k), saved })) { dlg.close(); back(); } }, dlg);
    });
  }
  const again = () => { const y = scrollY; draw(here()); scrollTo(0, y); };
  function edit(id) {
    const q = L.entries.find(q => q.id === id);
    sheet(`<h2 tabindex="-1" autofocus>Change this contact</h2><form>${boxes(q)}<label>Date and time, UTC<input name="time" type="datetime-local" step="1" value="${new Date(q.time).toISOString().slice(0, 19)}"></label><div class="row"><button type="button" class="btn bad" id="rm">Delete</button>${cancel}<button class="btn main">Save</button></div></form>`);
    const form = $("form", dlg); onMode(form);
    form.addEventListener("submit", e => {
      e.preventDefault(); const d = check(form); if (!d) return; const t = Date.parse(d.time + "Z"); if (!t) return toast("Enter the date and time.");
      if (keep({ entries: L.entries.map(x => x.id === id ? { ...x, ...d, time: new Date(t).toISOString(), changed: Date.now() } : x).sort((a, b) => a.time < b.time ? -1 : a.time > b.time ? 1 : 0) })) { dlg.close(); again(); }
    });
    on("#rm", "click", () => {
      sheet(`<h2>Delete ${esc(q.call)}?</h2><p>The contact will be removed from the log.</p><div class="row"><button class="btn" data-close>Keep it</button><button class="btn bad" id="yes">Delete</button></div>`);
      on("#yes", "click", () => { if (keep({ entries: L.entries.filter(x => x.id !== id) })) { dlg.close(); again(); } }, dlg);
    }, dlg);
  }

  // place sets the callsign, the park and the grid square.
  function place() {
    sheet(`<h2 tabindex="-1" autofocus>Your station</h2><form><label>Your callsign<input name="call" value="${esc(details().call)}" maxlength="15" autocapitalize="characters" autocorrect="off" spellcheck="false" autocomplete="off"></label>
    <label>Your park, if you're activating one<input name="park" value="${esc(L.park)}" placeholder="${online ? "US-0005, or part of its name" : "US-0005"}" maxlength="60" autocorrect="off" spellcheck="false" autocomplete="off"></label><div id="found" role="status"></div>${online ? `<button type="button" class="btn wide" id="find">Find a park by name</button>` : ""}
    <p class="gap">${L.at ? `Grid square ${esc(L.at.grid)}` : "No grid square yet"}. <button type="button" class="btn" id="grid">Use where I am</button></p><p class="small dim">Contacts you already logged keep the park they were made from. If you're not at a park, leave it empty.</p>
    <div class="row">${cancel}<button class="btn main">Save</button></div></form>`);
    const form = $("form", dlg), found = $("#found", dlg); let name = "", named = "";
    on("#grid", "click", async e => { const b = e.currentTarget, p = b.parentElement; b.disabled = true; if (await locate() && p.isConnected) p.textContent = `Grid square ${L.at.grid}.`; else b.disabled = false; }, dlg);
    on("#find", "click", async () => {
      const s = form.park.value.trim(); if (s.length < 3) return toast("Type at least three letters of the park's name.");
      found.innerHTML = `<p class="dim">Looking.</p>`; let l;
      try { l = (await ask("lookup?size=20&search=" + encodeURIComponent(s))).filter(x => x.type === "park" && parkRef(x.value)); } catch { found.innerHTML = "<p>Couldn't reach pota.app. With no signal, type the park's number.</p>"; return; }
      found.innerHTML = l.length ? `<ul class="items">${l.map((x, i) => `<li><button type="button" class="item" data-p="${i}">${esc(x.display)}</button></li>`).join("")}</ul>` : "<p>No park matches. Try fewer words.</p>";
      on("[data-p]", "click", e => { const x = l[e.currentTarget.dataset.p]; form.park.value = named = parkRef(x.value); name = String(x.display).replace(x.value, "").trim(); found.innerHTML = `<p><b>${esc(name)}</b></p>`; }, found);
    }, dlg);
    form.addEventListener("submit", e => {
      e.preventDefault(); const call = callsign(form.call.value), park = parkRef(form.park.value);
      if (!call) return toast("Enter your callsign.");
      if (park === null) return toast("Enter the park's number, like US-0005" + (online ? ", or tap Find a park by name." : "."));
      if (!details({ call }) || !keep({ park, parkName: park === named ? name : park === L.park ? L.parkName : "" })) return;
      dlg.close(); if (here() === "log") log(); if (online && park && !L.parkName) learn(park);
    });
  }
  // learn looks up a typed park, and warns if POTA doesn't have it.
  async function learn(park) {
    let p; try { p = await ask("park/" + encodeURIComponent(park)); } catch { return; }
    if (L.park !== park) return;
    if (!p?.name) return toast(`POTA has no park ${park}. Check the number.`);
    keep({ parkName: [p.name, p.parktypeDesc].filter(Boolean).join(" ") }); const s = $("#place span"); if (here() === "log" && s) s.textContent = [L.parkName, L.at && `Grid ${L.at.grid}`].filter(Boolean).join(". ");
  }

  function out(k) {
    const l = inKey(k), [ref, d] = k.split("|"), calls = [...new Set(l.map(q => q.myCall))], name = `${calls[0].replace(/\//g, "-")}${ref ? "@" + ref : ""}-${d.replace(/-/g, "")}.adi`;
    const file = new File([adif(l)], name, { type: "text/plain" }), can = share.can(file);
    sheet(`<h2 tabindex="-1" autofocus>Save ${esc(nameOf(k))}</h2><p>${some(l.length, "contact")} in an ADIF file, which POTA, World Radio League and most logbooks can read.</p>${calls.length > 1 ? `<p class="warnline">These contacts were made with ${esc(calls.join(" and "))}. POTA may want a separate file for each callsign.</p>` : ""}
    ${ref ? `<p>For POTA, save the file on this phone. Then sign in to POTA and add it on the ${link("https://pota.app/#/user/logs", "My Log Uploads page")}.</p>` : `<p>Did you work stations in parks? You don't need to send POTA this file. Their logs give you the credit.</p>`}
    <div class="way"><button class="btn main wide" id="get">Save the file</button></div>${can ? `<div class="way"><button class="btn wide" id="share">Send it to another app</button></div>` : ""}<button class="btn wide" data-close>Close</button>`);
    const done = () => { keep({ saved: { ...L.saved, [k]: Date.now() } }); dlg.close(); again(); };
    on("#get", "click", async () => { if (await share.save(file) !== false) done(); }, dlg);
    on("#share", "click", async () => { try { await share.send(file); done(); } catch (x) { if (x.name !== "AbortError") toast("The phone could not share the file. Use Save the file."); } }, dlg);
  }

  function draw(at) {
    if (online && at === "spots") spots(); else if (at === "log") log();
    else if (at.startsWith("logs/")) { let k = ""; try { k = decodeURIComponent(at.slice(5)); } catch { } if (inKey(k).length) oldLog(k); else log(); }
    else return false; return true;
  }
  return { load, draw, locate, place: () => L.at, start: call => { if (keep({ draft: { ...L.draft, call } })) go("log"); }, tiles: () => `${online ? `<button class="item" data-go="spots"><b>POTA spots</b><span>Who's on the air</span></button>` : ""}<button class="item" data-go="log"><b>Contacts</b><span>${L.entries.length ? `${L.entries.length} logged` : "Log for POTA or home"}</span></button>` };
}
