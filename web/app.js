import { gridToLatLon, latLonToGrid, path, sun, isDay, bandOf, bandNames, reportRow, wire, feetInches, batteries, batteryHours, ohmsLaw, wavelength, coilOhms, capOhms, resonance, resistors, withUnit } from "./calc.js";
import { SpotMap } from "./map.js";
import { RadarMap, stamp } from "./radar.js";
import { plan, autoDone, licenses, uses, radios } from "./guide.js";
import { rigs, boxes, findRig, findBox, needsBox, setup } from "./rigs.js";
import { frequencies, phone, weatherRadio, timeStations, bandGuide } from "./reference.js";

const $ = (s, el = document) => el.querySelector(s);
const esc = v => String(v ?? "").replace(/[&<>"']/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]);
const page = $("#page"), dlg = $("#dlg");
const KITS = ["RACES", "POTA", "SOTA"];
const MODES = ["SSB", "CW", "FT8", "FT4", "FM", "AM", "JS8", "PSK31", "RTTY", "OLIVIA", "C4FM", "DMR", "DSTAR"];
let S, programs = [], tab = "launch", spotKind = "both", spotBand = "", spotMode = "", spotWho = "", editQSO = null, editNet = null, prefill = null;
const feed = {};

async function api(url, body) {
  let r;
  try {
    r = await fetch("/api/" + url, body === undefined ? {} : { method: "POST", headers: { "X-HFL": "1", "Content-Type": "application/json" }, body: JSON.stringify(body) });
  } catch { throw new Error("The launcher has stopped. Close this window and start it again."); }
  const text = await r.text();
  let v; try { v = JSON.parse(text); } catch { throw new Error(text || "Something went wrong."); }
  if (!r.ok) throw new Error(v.error || "Something went wrong.");
  return v;
}
let toastTimer;
function toast(msg) { const t = $("#toast"); t.textContent = msg; t.className = "on"; clearTimeout(toastTimer); toastTimer = setTimeout(() => t.className = "", 5000); }
const run = f => async e => { try { await f(e); } catch (x) { toast(x.message[0].toUpperCase() + x.message.slice(1)); } };
const on = (sel, ev, f, el = page) => el.querySelectorAll(sel).forEach(n => n.addEventListener(ev, run(f)));

const two = n => String(n).padStart(2, "0");
const hm = d => two(d.getHours()) + ":" + two(d.getMinutes());
const uhm = d => two(d.getUTCHours()) + ":" + two(d.getUTCMinutes());
const uday = d => d.toISOString().slice(0, 10);
function age(t) {
  const m = Math.round((Date.now() - new Date(t)) / 60000);
  return m < 1 ? "just now" : m < 60 ? m + " min ago" : m < 2880 ? Math.round(m / 60) + " h ago" : Math.round(m / 1440) + " days ago";
}
const here = () => S.settings.lat == null ? null : { lat: S.settings.lat, lon: S.settings.lon };

// ---- clock, ID timer ----------------------------------------------------
let idStart = 0, beeped = 0;
function tick() {
  const d = new Date();
  $("#utc").textContent = two(d.getUTCHours()) + ":" + two(d.getUTCMinutes()) + ":" + two(d.getUTCSeconds());
  $("#utcdate").textContent = uday(d);
  $("#local").textContent = d.toLocaleTimeString();
  $("#localdate").textContent = d.toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" }) + " local";
  const b = $("#idtimer"); $("#idstop").hidden = !idStart;
  if (!idStart) { b.textContent = "Start ID timer"; b.className = "chip"; document.title = "Let's Play Radio"; }
  else {
    const left = 600 - Math.floor((performance.now() - idStart) / 1000);
    const t = Math.floor(Math.max(left, 0) / 60) + ":" + two(Math.max(left, 0) % 60);
    b.textContent = left <= 0 ? "ID NOW, then click" : left <= 60 ? `ID in ${t}, then click` : `ID in ${t}`;
    b.className = "chip" + (left <= 0 ? " due" : left <= 60 ? " warn" : "");
    document.title = left <= 60 ? "ID NOW - Let's Play Radio" : "Let's Play Radio";
    const stage = left <= 0 ? 2 : left <= 60 ? 1 : 0;
    if (stage > beeped) { beeped = stage; if (S.settings.sound) beep(); }
  }
  setTimeout(tick, 1000 - Date.now() % 1000 + 5);
}
function beep() {
  const a = new AudioContext();
  for (const t of [0, .25, .5]) { const o = a.createOscillator(), g = a.createGain(); o.frequency.value = 800; g.gain.value = .2; o.connect(g).connect(a.destination); o.start(t); o.stop(t + .15); }
  setTimeout(() => a.close(), 1500);
}
$("#idtimer").onclick = () => { idStart = performance.now(); beeped = 0; };
$("#idstop").onclick = () => { idStart = 0; };
async function checkClock() {
  const c = $("#clock");
  try {
    const { slowBySeconds: s, source } = await api("clock");
    const off = Math.abs(s), gps = source === "gps";
    c.className = "chip" + (off > 1 ? " warn" : "");
    c.textContent = gps && off <= 1 ? "Clock is right (GPS)" : off < .1 ? "Clock is exact" : `Clock is ${off < 100 ? off.toFixed(1) : Math.round(off)} s ${s > 0 ? "slow" : "fast"}`;
    c.title = off > 1 ? "FT8 and FT4 need the clock within about 1 second. In Windows: Settings > Time & language > Date & time > Sync now." + (gps ? " Without internet, set the time there by hand to match the GPS." : "") : gps ? "Checked against your USB GPS, to within about half a second. Click to check again." : "Checked against a time server. Click to check again.";
  } catch { c.className = "chip"; c.textContent = "Clock not checked"; c.title = "No time server could be reached. Compare the UTC clock with WWV or a GPS receiver. Click to try again."; }
  if (!dlg.open && !offNow) redraw("offline");
}
$("#clock").onclick = checkClock;

// ---- feeds --------------------------------------------------------------
async function load(name, url = name) {
  try { feed[name] = await api(url); } catch (e) { feed[name] = { ...feed[name], error: e.message }; }
  if (name === "weather") alertBar();
  return feed[name];
}
function staleNote(f, what) {
  if (!f) return `<p class="dim">Loading ${what}</p>`;
  if (!f.error) return "";
  if (!f.data) return `<div class="stale">No ${what} yet: ${esc(f.error)}.</div>`;
  return `<div class="stale"><b>Saved ${what} from ${age(f.fetched)}.</b> It could not be updated: ${esc(f.error)}.</div>`;
}
const liveAlerts = () => (feed.weather?.data?.alerts || []).filter(a => !(a.ends || a.expires) || new Date(a.ends || a.expires) > Date.now());
function alertBar() {
  const el = $("#alerts"), old = feed.weather?.error ? ` (saved ${age(feed.weather.fetched)})` : "";
  el.innerHTML = liveAlerts().slice(0, 3).map(a => `<button class="${/Extreme|Severe/.test(a.severity) ? "severe" : ""}">${esc(a.event)}${a.ends || a.expires ? " until " + esc(when(a.ends || a.expires)) : ""}${old}</button>`).join("");
  el.querySelectorAll("button").forEach(b => b.onclick = () => go("weather"));
}
const when = t => { const d = new Date(t); return (d.toDateString() === new Date().toDateString() ? "" : d.toLocaleDateString(undefined, { weekday: "short" }) + " ") + hm(d); };
const nowHour = () => (feed.weather?.data?.hourly || []).filter(h => new Date(h.endTime) > Date.now());
function thunder() {
  const h = nowHour().find(h => /thunder/i.test(h.shortForecast) && new Date(h.startTime) - Date.now() < 12 * 36e5);
  return h ? `<p><b class="Poor">Thunderstorms possible from ${when(h.startTime)}.</b> Take antennas down before they arrive.</p>` : "";
}

// ---- pages --------------------------------------------------------------
const menuLines = ["launch", "weather", "contacts", "ref", "setup"]; // a line goes above each of these in the menu
const pages = {
  start: ["Getting started", startPage], rig: ["Radio setup", rigPage],
  launch: ["Launch", launchPage], offline: ["Go offline", offlinePage], pc: ["This PC", pcPage], updates: ["Updates", updatesPage], weather: ["Weather", weatherPage], bands: ["Bands", bandsPage], spots: ["Spots", spotsPage],
  calls: ["Callsigns", callsPage], contacts: ["Contacts", contactsPage], net: ["Net log", netPage], lists: ["Checklists", listsPage], ref: ["Frequencies", refPage], club: ["Club files", clubPage], tools: ["Calculators", toolsPage], setup: ["Setup", setupPage], help: ["Get help", helpPage],
};
$("nav").innerHTML = `<p class="brand"><b>Let's Play Radio</b>Ham radio made easy</p>` + Object.entries(pages).map(([k, [n]]) => `${menuLines.includes(k) ? "<hr>" : ""}<button data-t="${k}">${n}</button>`).join("");
on("button", "click", e => go(e.target.dataset.t), $("nav"));
const navGuide = () => { $("nav [data-t=start]").hidden = !!S.settings.guide?.hidden; };
function go(t) {
  if (t !== tab) { editNet = null; editQSO = null; }
  tab = t;
  document.querySelectorAll("nav button").forEach(b => b.dataset.t === t ? b.setAttribute("aria-current", "page") : b.removeAttribute("aria-current"));
  page.scrollTop = 0; pages[t][1]();
}
const redraw = t => { if (tab === t) pages[t][1](); };

function sideBar() {
  const w = nowHour()[0], b = feed.bands?.data, h = here(), day = h ? isDay(new Date(), h.lat, h.lon) : null;
  let s = `<div class="panel"><h2>Weather</h2>`;
  if (!h) s += `<p>Set your grid square to see the forecast.</p><button class="btn" data-go="setup">Set location</button>`;
  else if (w) s += `<div class="stats"><div><b>${w.temperature}°${esc(w.temperatureUnit)}</b><span>${esc(w.shortForecast)}</span></div><div><b>${esc(w.windSpeed)}</b><span>wind ${esc(w.windDirection)}</span></div></div>${thunder()}<p class="small dim">Forecast for this hour, loaded ${age(feed.weather.fetched)}</p>`;
  else s += feed.weather?.error ? `<p>${esc(feed.weather.error[0].toUpperCase() + feed.weather.error.slice(1))}.</p>` : feed.weather ? `<p>The saved forecast has run out.</p>` : `<p class="dim">Loading</p>`;
  s += `</div><div class="panel"><h2>Bands ${day == null ? "" : day ? "now, daytime" : "now, night"}</h2>`;
  if (b) {
    const rows = b.hf.filter(x => x.when === (day === false ? "night" : "day"));
    s += `<table>${rows.map(r => `<tr><td>${esc(r.name)}</td><td class="${esc(r.state)}">${esc(r.state)}</td></tr>`).join("")}</table><p class="small dim" style="margin-top:8px">SFI ${esc(b.flux)}, K ${esc(b.k)}. From hamqsl.com, loaded ${age(feed.bands.fetched)}</p>`;
  } else s += feed.bands?.error ? `<p>No report: ${esc(feed.bands.error)}.</p><button class="btn" data-go="bands">Offline band guide</button>` : `<p class="dim">Loading</p>`;
  s += `</div>`;
  if (h) { const x = sun(new Date(), h.lat, h.lon); if (x.up) s += `<div class="panel"><h2>Sun</h2><table><tr><td>Sunrise</td><td class="n">${hm(x.up)} (${uhm(x.up)} UTC)</td></tr><tr><td>Sunset</td><td class="n">${hm(x.down)} (${uhm(x.down)} UTC)</td></tr></table></div>`; }
  return s;
}

function launchPage() {
  const shown = programs.filter(p => !p.hidden), have = shown.filter(p => p.found), miss = shown.filter(p => !p.found), hidden = programs.filter(p => p.hidden);
  const groups = [...new Set(have.map(p => p.group))];
  const kit = k => { const m = have.filter(p => p.kits.includes(k)); return `<button class="kit" data-kit="${k}"><b>Start ${k} kit</b><span>${m.length ? esc(m.map(p => p.name.replace("World Radio League", "WRL")).join(", ")) : "No programs found yet"}</span></button>`; };
  page.innerHTML = `<h1>Launch</h1><div class="split"><div>
  <div class="kits">${KITS.map(kit).join("")}</div><p class="small dim">Programs that are already open are left alone. To change a kit, use Edit on a program.</p>
  ${groups.map(g => `<h2>${esc(g)}</h2><div class="progs">${have.filter(p => p.group === g).map(p => `<div class="prog"><button data-run="${esc(p.id)}"><b>${esc(p.name)}</b><span>${esc(p.desc || p.path)}</span>${p.running ? "<em>Running</em>" : ""}</button><button class="more" data-edit="${esc(p.id)}" aria-label="Edit ${esc(p.name)}">Edit</button></div>`).join("")}</div>`).join("")}
  ${have.length ? "" : `<div class="panel"><h2>No ham programs were found on this PC</h2><p>Install one from the list below, or point the launcher at a program you already have.</p></div>`}
  <p style="margin-top:16px"><button class="btn" id="add">Add a program</button> <button class="btn" id="scan">Search this PC again</button> <button class="btn" data-go="pc">See everything installed</button> <button class="btn" data-go="offline">Get ready to go offline</button></p>
  ${miss.length ? `<details ${have.length ? "" : "open"}><summary>Not found on this PC (${miss.length})</summary><div class="scroll"><table>${miss.map(p => `<tr><td><b>${esc(p.name)}</b><br><span class="small dim">${esc(p.desc)}${p.chosen ? " The file you chose is no longer there." : ""}</span></td><td class="n" style="text-align:right">${p.install ? `<button class="link" data-install="${esc(p.id)}">Install</button>` : ""}${p.url ? `<button class="link" data-url="${esc(p.url)}">${p.install ? "Its page" : "Get it"}</button>` : ""}<button class="link" data-edit="${esc(p.id)}">I have it</button></td></tr>`).join("")}</table></div></details>` : ""}
  ${hidden.length ? `<details><summary>Hidden (${hidden.length})</summary>${hidden.map(p => `<button class="link" data-edit="${esc(p.id)}">${esc(p.name)}</button>`).join("")}</details>` : ""}
  </div><aside>${sideBar()}</aside></div>`;
  on("[data-go]", "click", e => go(e.target.dataset.go));
  on("[data-url]", "click", e => api("open", { url: e.target.dataset.url }));
  on("[data-edit]", "click", e => editProgram(programs.find(p => p.id === e.target.dataset.edit)));
  on("#add", "click", () => editProgram(null)); installButtons();
  on("#scan", "click", e => rescan(e.target));
  on("[data-run]", "click", e => launch({ id: e.currentTarget.dataset.run }));
  on("[data-kit]", "click", e => launch({ kit: e.currentTarget.dataset.kit }, e.currentTarget));
}
async function launch(what, btn) {
  if (btn) btn.disabled = true;
  try {
    const r = await api("launch", what), part = (l, t) => l.length ? t + " " + l.join(", ") + ". " : "";
    toast(r.started.length + r.already.length + r.missing.length + r.failed.length === 0 ? "This kit has no programs. Use Edit on a program to add it." :
      part(r.started, "Started") + part(r.already, "Already open:") + part(r.missing, "Not found:") + part(r.failed, "Could not start"));
  } finally { if (btn) btn.disabled = false; }
  setTimeout(loadPrograms, 2500);
}
// ---- updates ----
let up = null, upTimer, self = null;
async function loadSelf() {
  try { const v = await api("self"), was = self; self = v; if (JSON.stringify(v) !== JSON.stringify(was)) { selfBar(); redraw("updates"); } } catch { }
  setTimeout(loadSelf, 60000);
}
function selfBar() {
  const b = $("#newver"); b.hidden = !self?.ready; if (self?.ready) b.textContent = `Version ${self.ready} is ready. Restart now`;
}
let restarting = false;
async function restartSelf() {
  if (restarting) return;
  restarting = true; const bar = $("#newver"), go = $("#selfgo"); let gone = false;
  bar.disabled = true; bar.textContent = "Restarting"; if (go) { go.disabled = true; go.textContent = "Restarting"; }
  try {
    await api("self/restart", {});
    for (let i = 0; i < 160; i++) {
      await new Promise(r => setTimeout(r, 500));
      let v = null; try { v = await api("state"); } catch { gone = true; }
      if (v && v.version !== S.version) return location.reload();
      if (v && gone) throw new Error("The new version did not start on this PC, so the version you had was put back.");
    }
    throw new Error("The restart is stuck. Close this window and open the launcher again.");
  } finally {
    restarting = false; bar.disabled = false; selfBar(); if (tab === "updates") updatesPage();
  }
}
$("#newver").onclick = run(async () => {
  if (tab === "contacts" && $("#qso")?.call.value || tab === "net" && ($("#ent")?.from.value || $("#ent")?.text.value)) throw new Error("Finish or clear the entry you are typing first.");
  await restartSelf();
});
async function loadUpdates() {
  clearTimeout(upTimer);
  try { showUpdates(await api("updates")); } catch { }
  upTimer = setTimeout(loadUpdates, up?.busy ? 3000 : 60000);
}
function showUpdates(v) {
  const same = JSON.stringify(v) === JSON.stringify(up), wasBusy = up?.busy; up = v;
  const n = up.items.filter(i => i.ham && i.state === "update").length, b = $("nav [data-t=updates]");
  b.innerHTML = "Updates" + (n ? ` <span class="badge">${n}</span>` : "");
  if (!same) { redraw("updates"); if (wasBusy && !up.busy) setTimeout(loadPrograms, 3000); }
}
function updatesPage() {
  const auto = S.settings.updates === "auto", day = t => new Date(t).toLocaleDateString(undefined, { month: "long", day: "numeric" });
  const never = !up || new Date(up.checked).getFullYear() < 2000, busy = !!up?.busy, items = up?.items || [], ham = items.filter(i => i.ham), other = items.filter(i => !i.ham);
  const news = ham.filter(i => i.state === "update"), ok = ham.filter(i => i.state === "current"), hand = ham.filter(i => i.state === "unknown");
  const act = i => i.can ? `<button class="btn" data-up="${esc(i.id)}" ${busy ? "disabled" : ""}>Update</button>` : i.page ? `<button class="link" data-url="${esc(i.page)}">Open its page</button>` : `<span class="small dim">Update it from its own menu</span>`;
  const row = i => `<tr><td><b>${esc(i.name)}</b>${i.problem ? `<br><span class="small Poor">Not updated: ${esc(i.problem)}</span>` : ""}</td><td class="n">${esc(i.installed || "Not known")}</td><td class="n">${esc(i.latest || "")}</td><td class="n" style="text-align:right">${act(i)}</td></tr>`;
  const table = l => `<div class="scroll"><table><tr><th>Program</th><th>Installed</th><th>Latest</th><th></th></tr>${l.map(row).join("")}</table></div>`;
  page.innerHTML = `<div class="row mid"><h1 class="grow">Program updates</h1><button class="btn" id="check" ${busy ? "disabled" : ""}>Check now</button></div>
  <p>${busy ? `<b>${esc(up.busy)}.</b> You can keep using the launcher.` : never ? "The first check has not finished yet." : `Last checked ${day(up.checked)}. The next check is ${new Date(up.next) < Date.now() ? "due now" : "on " + day(up.next)}, or when you next open the launcher after that.`}</p>
  <div class="panel"><h2>When an update is found</h2>
  <label class="check" style="padding:4px 0"><input type="radio" name="mode" value="manual" ${auto ? "" : "checked"}><span><b>Manual.</b> Show it here, and wait for me to press Update.</span></label>
  <label class="check" style="padding:4px 0"><input type="radio" name="mode" value="auto" ${auto ? "checked" : ""}><span><b>Automatic.</b> Install it for my ham radio programs, when the PC is plugged in and those programs are closed.</span></label>
  <p class="small dim" style="margin-top:6px">Either way, installing accepts the publisher's license terms, and Windows may ask for permission.</p>${auto && up?.waiting ? `<p><b>${esc(up.waiting)}</b></p>` : ""}</div>
  <div class="panel"><h2>This launcher</h2><p>Version ${esc(S.version)}. ${self?.ready ? `Version ${esc(self.ready)} is downloaded and takes over when you restart or next close the launcher.${self.notes ? " " + esc(self.notes) : ""}` : self?.problem ? `New versions could not be checked: ${esc(self.problem)}.` : self && new Date(self.checked).getFullYear() > 2000 ? `This is the newest version, checked ${age(self.checked)}.` : ""}</p>
  <label class="check"><input type="checkbox" id="keepnew" ${S.settings.keepOld ? "" : "checked"}>Download new versions of the launcher by itself</label><div class="row" style="margin-top:10px">${self?.ready ? `<button class="btn main" id="selfgo">Restart now</button>` : `<button class="btn" id="selfcheck">Check for a new launcher</button>`}</div></div>
  ${up?.errors.length ? `<div class="stale"><b>Some checks did not finish, and will be tried again.</b><br>${up.errors.map(esc).join("<br>")}</div>` : ""}
  ${news.length ? `<h2>Updates for your ham programs</h2>${table(news)}` : never ? "" : `<p>No updates were found for the ham programs that can be checked.</p>`}
  ${hand.length ? `<h2>Check these yourself</h2><p>The launcher cannot compare versions for these. Some update themselves when you open them.</p>${table(hand)}` : ""}
  ${ok.length ? `<details><summary>Up to date (${ok.length})</summary>${table(ok.map(i => ({ ...i, page: "", can: false }))).replaceAll("Update it from its own menu", "Up to date")}</details>` : ""}
  ${other.length ? `<details><summary>Other software on this PC (${other.length})</summary><p>Automatic updates leave these alone.</p>${table(other)}</details>` : ""}
  ${up?.notes.length ? `<h2>History</h2><table>${up.notes.map(n => `<tr><td class="n" style="width:130px">${day(n.time)}, ${hm(new Date(n.time))}</td><td>${esc(n.text)}</td></tr>`).join("")}</table>` : ""}`;
  on("#check", "click", async e => { e.target.disabled = true; setTimeout(loadUpdates, 400); showUpdates(await api("updates/check", {})); const n = up.items.filter(i => i.ham && i.state === "update").length; toast(up.errors.length ? "Some checks did not finish." : n ? `${n} update${n === 1 ? "" : "s"} found.` : "No updates found."); redraw("updates"); });
  on("#selfgo", "click", restartSelf);
  on("#selfcheck", "click", async e => { e.target.disabled = true; e.target.textContent = "Checking"; self = await api("self/check", {}); selfBar(); updatesPage(); });
  on("#keepnew", "change", async e => { S.settings = await api("self/keep", { on: e.target.checked }); });
  on("[name=mode]", "change", async e => { S.settings = await api("updates/mode", { mode: e.target.value }); toast(e.target.value === "auto" ? "Updates will install by themselves." : "Updates will wait for you."); setTimeout(loadUpdates, 500); updatesPage(); });
  on("[data-url]", "click", e => api("open", { url: e.target.dataset.url }));
  on("[data-up]", "click", async e => { const id = e.target.dataset.up; page.querySelectorAll("[data-up],#check").forEach(b => b.disabled = true); setTimeout(loadUpdates, 400); try { showUpdates(await api("updates/install", { id })); toast(up.notes[0]?.text || "Updated."); } finally { await loadUpdates(); redraw("updates"); } });
}

// ---- everything on this PC ----
let pc = null, pcFind = "";
async function rescan(btn) {
  btn.disabled = true; btn.textContent = "Searching this PC";
  const before = programs.filter(p => p.found).length;
  try { await api("scan", {}); await loadPrograms(); pc = await api("apps"); } finally { btn.disabled = false; btn.textContent = "Search this PC again"; }
  const n = programs.filter(p => p.found).length;
  toast(`${n} ham radio program${n === 1 ? "" : "s"} found${n > before ? `, ${n - before} new` : ""}.`); redraw("pc");
}
const loadPC = async () => { pc = await api("apps"); if (tab === "pc") pcList(); if (!pc.done) setTimeout(() => tab === "pc" && loadPC().catch(() => { }), 3000); };
function pcPage() {
  page.innerHTML = `<h1>Everything on this PC</h1><p>Open any installed program from here, or add it to the Launch page to use it in a kit.</p>
  <div class="row" style="margin-bottom:12px"><label style="flex:1;max-width:380px">Find a program<input id="q" value="${esc(pcFind)}" autocomplete="off" spellcheck="false"></label><button class="btn" id="scan">Search this PC again</button></div><div id="list"></div>`;
  $("#q").oninput = e => { pcFind = e.target.value; pcList(); };
  on("#scan", "click", e => rescan(e.target)); $("#q").focus(); pcList(); loadPC().catch(e => toast(e.message));
}
function pcList() {
  const el = $("#list"); if (!el) return;
  if (!pc) { el.innerHTML = `<p class="dim">Loading</p>`; return; }
  const words = pcFind.toLowerCase().split(/\s+/).filter(Boolean), l = pc.apps.filter(a => words.every(w => a.name.toLowerCase().includes(w))), on1 = new Set(programs.map(p => p.path));
  el.innerHTML = `<p class="small dim">${l.length} program${l.length === 1 ? "" : "s"}${pc.done ? "" : ". Still searching the drives"}</p>` + (l.length ? `<div class="scroll"><table>${l.map((a, i) => `<tr><td><b>${esc(a.name)}</b><br><span class="small dim">${esc(a.source)}</span></td><td class="n" style="text-align:right"><button class="btn" data-open="${i}">Open</button> ${on1.has(a.path) ? `<span class="small dim">On Launch page</span>` : `<button class="btn" data-keep="${i}">Add to Launch</button>`}</td></tr>`).join("")}</table></div>` : `<p>Nothing by that name was found. If it runs from its own folder, use Add a program on the Launch page and choose its file.</p>`);
  on("[data-open]", "click", e => launch({ path: l[e.target.dataset.open].path }), el);
  on("[data-keep]", "click", e => { const a = l[e.target.dataset.keep]; editProgram(null, a); }, el);
}

async function loadPrograms() {
  try { const p = await api("programs"); const same = JSON.stringify(p) === JSON.stringify(programs); programs = p; if (!same) { redraw("launch"); redraw("start"); redraw("rig"); } } catch { }
}

function ask(html, onOK) {
  dlg.innerHTML = `<form method="dialog">${html}</form>`;
  const f = $("form", dlg);
  f.onsubmit = run(async e => { e.preventDefault(); if (await onOK(new FormData(f)) !== false) dlg.close(); });
  on("[data-close]", "click", () => dlg.close(), dlg);
  dlg.showModal(); return f;
}
const sure = (title, text, verb, f) => ask(`<h2>${title}</h2><p>${text}</p><div class="row end"><button type="button" class="btn" data-close autofocus>Cancel</button><button class="btn main">${verb}</button></div>`, f);

function editProgram(p, from) {
  const custom = !p || p.custom; p ||= { name: from?.name || "", path: from?.path || "", args: "", dir: "", kits: [] };
  const f = ask(`<h2>${p.id ? esc(p.name) : "Add a program"}</h2>
  ${custom ? `<div id="pick"><label>Choose from the programs on this PC<select id="short"><option value="">Loading</option></select></label></div><label>Name<input name="name" value="${esc(p.name)}" required></label>` : ""}
  <label>Program file<input name="path" value="${esc(p.chosen || custom ? p.path : "")}" placeholder="${custom ? "" : esc(p.path || "Not found. Choose the file.")}" ${custom ? "required" : ""}></label>
  <div class="row"><button type="button" class="btn" id="browse">Choose file</button>${custom ? "" : `<span class="small dim">Leave empty to let the launcher find it.</span>`}</div>
  <details ${p.args || p.dir ? "open" : ""}><summary>Options and start folder</summary><label>Options added after the program name<input name="args" value="${esc(p.args)}"></label><label>Start in folder<input name="dir" value="${esc(p.dir)}" placeholder="The program's own folder"></label></details>
  <div class="row mid"><span>Start with</span>${KITS.map(k => `<label class="check"><input type="checkbox" name="kits" value="${k}" ${p.kits.includes(k) ? "checked" : ""}>${k} kit</label>`).join("")}</div>
  ${p.id ? `<label class="check"><input type="checkbox" name="hidden" ${p.hidden ? "checked" : ""}>Hide this program</label>` : ""}
  <div class="row end">${p.custom ? `<button type="button" class="btn bad" id="del">Remove from launcher</button>` : ""}<button type="button" class="btn" data-close>Cancel</button><button class="btn main">Save</button></div>`,
    async d => {
      programs = await api("program", { id: p.id || "", name: custom ? d.get("name") : "", path: d.get("path"), args: d.get("args"), dir: d.get("dir"), kits: d.getAll("kits"), hidden: d.has("hidden"), custom });
      redraw("launch"); if (tab === "pc") pcList();
    });
  on("#browse", "click", async () => { const v = await api("browse", {}); if (v) { f.path.value = v; if (custom && !f.elements.name.value) f.elements.name.value = v.split("\\").pop().replace(/\.\w+$/, ""); } }, dlg);
  on("#del", "click", async () => { programs = await api("program/delete", { id: p.id }); dlg.close(); redraw("launch"); }, dlg);
  if (custom) api("apps").then(({ apps: l }) => {
    const s = $("#short", dlg); if (!s) return;
    s.innerHTML = `<option value="">${l.length ? "Pick one, or choose a file below" : "None found"}</option>` + l.map((x, i) => `<option value="${i}">${esc(x.name)}</option>`).join("");
    s.onchange = () => { const x = l[s.value]; if (x) { f.elements.name.value = x.name; f.path.value = x.path; } };
  }).catch(() => { });
}

function weatherPage() {
  const f = feed.weather, w = f?.data;
  if (!here()) { page.innerHTML = `<h1>Weather</h1><p>Set your grid square or location and the National Weather Service forecast will show here.</p><button class="btn main" id="set">Set location</button>`; return on("#set", "click", () => go("setup")); }
  if (!$("#radar")) {
    page.innerHTML = `<div id="wx1"></div><div id="radar"></div><div id="wx2"></div>`; radarStart();
  }
  let s = `<div class="row mid"><h1 class="grow">Weather${w?.place ? " near " + esc(w.place) : ""}</h1><button class="btn" id="re">Update</button></div>${staleNote(f, "forecast")}`;
  if (w) {
    const al = liveAlerts(), h = nowHour();
    s += al.length ? al.map(a => `<div class="panel"><h2 class="Poor">${esc(a.event)}</h2><p>${esc(a.headline)}</p><details><summary>Full text</summary><pre>${esc(a.description)}</pre><pre>${esc(a.instruction)}</pre></details></div>`).join("")
      : `<p>${f.error ? "The saved copy has no active alerts, but new ones may have been issued. Listen to NOAA Weather Radio (see Frequencies)." : "No active watches, warnings or advisories."}</p>`;
    s += thunder();
    $("#wx1").innerHTML = s; s = "";
    if (h.length) s += `<h2>Next hours</h2><div class="scroll"><table><tr><th>Local</th><th>UTC</th><th>Temp</th><th>Wind</th><th>Rain</th><th>Sky</th></tr>${h.slice(0, 18).map(x => `<tr><td class="n">${when(x.startTime)}</td><td class="n">${uhm(new Date(x.startTime))}</td><td class="n">${x.temperature}°${esc(x.temperatureUnit)}</td><td class="n">${esc(x.windDirection)} ${esc(x.windSpeed)}</td><td class="n">${x.probabilityOfPrecipitation?.value ?? 0}%</td><td>${esc(x.shortForecast)}</td></tr>`).join("")}</table></div>`;
    s += `<h2>Coming days</h2><div class="days">${w.daily.filter(d => new Date(d.endTime) > Date.now()).map(d => `<div class="panel"><b>${esc(d.name)}, ${d.temperature}°${esc(d.temperatureUnit)}</b><p class="small">${esc(d.detailedForecast)}</p></div>`).join("")}</div>`;
    s += `<p class="small dim" style="margin-top:12px">National Weather Service ${esc(w.office)}, loaded ${age(f.fetched)}. The forecast is kept on this PC for when you are offline.</p>`;
    $("#wx2").innerHTML = s;
  } else { $("#wx1").innerHTML = s; $("#wx2").innerHTML = ""; }
  on("#re", "click", async () => { await load("weather"); redraw("weather"); });
}

// ---- radar ----
const radarView = {};
let radar = null, radarTimer = 0, radarLoop = 0, radarTimes = [], radarSaved = [], radarPlaying = false, radarSpot = "";
function radarStart() {
  const h = here(), spot = h.lat + "," + h.lon; if (spot !== radarSpot) { radarView.k = 0; radarSpot = spot; }
  radarPlaying = false; clearTimeout(radarLoop); clearTimeout(radarTimer);
  $("#radar").innerHTML = `<h2>Radar</h2><div class="map"><canvas id="rmap" tabindex="0" aria-label="Radar map around your location"></canvas>
  <div class="zoom"><button id="rin" aria-label="Zoom in">+</button><button id="rout" aria-label="Zoom out">−</button></div>
  <div class="rtime" id="rtime">Loading radar</div>
  <div class="tools"><button class="btn" id="rplay">Play last hour</button><button class="btn" id="rhome">Near me</button><span class="ramp" aria-hidden="true"></span><span class="small">Light to heavy</span></div></div><div id="rnote"></div>
  <p class="small dim legend">National Weather Service radar for the 48 contiguous states, combined by the Iowa Environmental Mesonet. A new picture comes every 5 minutes. Radar can miss light rain and low clouds far from a radar site.</p>`;
  const first = !radarView.k;
  radar = new RadarMap($("#rmap"), radarView, { loaded: () => radarLabel() }); radar.set([], h);
  const home = () => { radarView.k = 0; radar.go(h, 6.6); }; if (first) home();
  const el = $("#radar"); on("#rin", "click", () => radar.zoom(1.7), el); on("#rout", "click", () => radar.zoom(1 / 1.7), el); on("#rhome", "click", home, el); on("#rplay", "click", radarToggle, el);
  radarLoad();
}
async function radarLoad() {
  clearTimeout(radarTimer); if (tab !== "weather" || !$("#radar")) return;
  const f = await load("radar", "radar/info"); try { radarSaved = await api("radar/saved"); } catch { }
  if (tab !== "weather" || !$("#radar")) return;
  radarTimer = setTimeout(radarLoad, f.error ? 60000 : 120000);
  if (f.data) {
    const v = +new Date(f.data.valid), newest = stamp(new Date(v)), was = radarTimes.at(-1);
    radarTimes = Array.from({ length: 7 }, (_, i) => stamp(new Date(v - (6 - i) * 6e5)));
    // Offline, the newest picture that was really saved can be a little older.
    if (f.error && !radarSaved.includes(newest) && radarSaved.length) radarTimes = [...radarSaved].slice(0, 7).reverse();
    if (was !== radarTimes.at(-1)) radar.retry();
    if (!radarPlaying) radar.show(radarTimes.at(-1)); if (!f.error) radar.retry();
  }
  radarLabel();
}
const radarDate = s => new Date(`${s.slice(0, 4)}-${s.slice(4, 6)}-${s.slice(6, 8)}T${s.slice(8, 10)}:${s.slice(10, 12)}:00Z`);
function radarLabel() {
  const el = $("#rtime"); if (!el || !radar) return;
  const f = feed.radar, n = $("#rnote");
  if (!radar.at) { el.textContent = f?.error ? "No radar yet" : "Loading radar"; n.innerHTML = f?.error ? `<div class="stale">No radar picture yet: ${esc(f.error)}.</div>` : ""; return; }
  const d = radarDate(radar.at), mins = Math.round((Date.now() - radarDate(radarTimes.at(-1))) / 6e4), st = radar.w ? radar.state(radar.at) : { done: true, bad: 0, all: 0 };
  el.innerHTML = `<b>${when(d)}</b> local, ${uhm(d)} UTC${st.done ? "" : " (loading)"}`; el.classList.toggle("old", mins > 20);
  n.innerHTML = (mins > 20 ? `<div class="stale"><b>This radar is ${mins < 120 ? mins + " minutes" : Math.round(mins / 60) + " hours"} old.</b> Storms have moved since then. Watch the sky and listen to NOAA Weather Radio.</div>` : "") +
    (st.done && st.bad ? `<div class="stale">Part of this map has no radar picture${f?.error ? " saved" : ""}, so a clear area may not be clear.</div>` : "");
}
function radarToggle() {
  radarPlaying = !radarPlaying; $("#rplay").textContent = radarPlaying ? "Stop" : "Play last hour"; clearTimeout(radarLoop);
  if (!radarPlaying) { if (radarTimes.length) radar.show(radarTimes.at(-1)); return radarLabel(); }
  let i = 0;
  const step = () => {
    if (!radarPlaying || tab !== "weather" || !$("#rmap")) { radarPlaying = false; return; }
    const at = radarTimes[i % radarTimes.length], st = at && radar.state(at); if (!at || !st.done) { radarLoop = setTimeout(step, 150); return; }
    radar.show(at); radarLabel(); i++; const next = radarTimes[i % radarTimes.length]; radar.state(next); radarLoop = setTimeout(step, i % radarTimes.length ? 450 : 1500);
  };
  step();
}

function bandsPage() {
  const f = feed.bands, b = f?.data, sp = feed.space, x = sp?.data, h = here(), day = h ? isDay(new Date(), h.lat, h.lon) : null;
  const names = b ? [...new Set(b.hf.map(r => r.name))] : [], st = (n, w) => b.hf.find(r => r.name === n && r.when === w)?.state || "";
  const cell = v => `<td class="${esc(v)}">${esc(v)}</td>`;
  const lvl = (v, l) => `<div><b class="${v > 2 ? "Poor" : v > 0 ? "Fair" : ""}">${l}${esc(v)}</b>`;
  page.innerHTML = `<div class="row mid"><h1 class="grow">Band conditions</h1><button class="btn" id="re">Update</button></div>
  ${staleNote(f, "band report")}
  ${b ? `<div class="scroll"><table><tr><th>Band</th><th>Day${day === true ? " (now)" : ""}</th><th>Night${day === false ? " (now)" : ""}</th></tr>${names.map(n => `<tr><td><b>${esc(n)}</b></td>${cell(st(n, "day"))}${cell(st(n, "night"))}</tr>`).join("")}</table></div>
  <div class="panel stats"><div><b>${esc(b.flux)}</b><span>Solar flux</span></div><div><b>${esc(b.spots)}</b><span>Sunspots</span></div><div><b>${esc(b.a)}</b><span>A index</span></div><div><b>${esc(b.k)}</b><span>K index</span></div><div><b>${esc(b.xray)}</b><span>X-ray</span></div><div><b>${esc(b.noise)}</b><span>Noise</span></div><div><b>${esc(b.field)}</b><span>Geomagnetic field</span></div></div>
  <p class="small dim">Solar data and band estimates by N0NBH, hamqsl.com, issued ${esc(b.updated)}. Loaded ${age(f.fetched)}.</p>` : ""}
  <h2>Space weather now</h2>${staleNote(sp, "space weather")}
  ${x ? `<div class="panel stats">${lvl(x.r, "R")}<span>Radio blackout</span></div>${lvl(x.s, "S")}<span>Radiation storm</span></div>${lvl(x.g, "G")}<span>Geomagnetic storm</span></div><div><b>${esc(x.kp)}</b><span>Planetary K</span></div></div><p class="small dim">NOAA scales run from 0 (quiet) to 5 (extreme). R1 or higher can shut down daytime HF. Loaded ${age(sp.fetched)}.</p>` : ""}
  <h2>What usually works, with no internet needed</h2>
  <div class="scroll"><table><tr><th>Band</th><th>Day</th><th>Night</th></tr>${bandGuide.map(r => `<tr>${r.map((c, i) => `<td>${i ? esc(c) : `<b>${esc(c)}</b>`}</td>`).join("")}</tr>`).join("")}</table></div>`;
  on("#re", "click", async () => { await Promise.all([load("bands"), load("space")]); redraw("bands"); });
}

const mapView = {}, mapShow = { night: true, grid: false };
let map = null, picked = null, spotList = [];
function spotsPage() {
  const h = here(), opt = (l, v, all) => `<option value="">${all}</option>` + l.map(x => `<option ${x === v ? "selected" : ""}>${x}</option>`).join("");
  picked = null;
  page.innerHTML = `<h1>Stations on the air</h1><div class="row" style="margin-bottom:12px">
  <label>Program<select id="k">${[["both", "POTA and SOTA"], ["pota", "POTA"], ["sota", "SOTA"]].map(([v, n]) => `<option value="${v}" ${v === spotKind ? "selected" : ""}>${n}</option>`).join("")}</select></label>
  <label>Band<select id="b">${opt(bandNames, spotBand, "All bands")}</select></label><label>Mode<select id="m">${opt(["SSB", "CW", "FT8", "FT4", "FM"], spotMode, "All modes")}</select></label>
  <label>Spotted by<select id="who"><option value="">Anyone</option><option value="self" ${spotWho ? "selected" : ""}>The operator</option></select></label><button class="btn" id="re">Update</button></div>
  <div id="note"></div>
  <div class="map"><canvas id="map" tabindex="0" aria-label="Map of stations. The same stations are listed below."></canvas>
  <div class="zoom"><button id="zin" aria-label="Zoom in">+</button><button id="zout" aria-label="Zoom out">−</button></div>
  <div class="tools"><button class="btn" id="fit">Show all</button>${h ? `<button class="btn" id="me">Near me</button>` : ""}<label class="check"><input type="checkbox" id="night" ${mapShow.night ? "checked" : ""}>Night</label><label class="check"><input type="checkbox" id="grid" ${mapShow.grid ? "checked" : ""}>Grid squares</label></div><div id="card" hidden></div></div>
  <p class="small dim legend"><i class="dot pota"></i>POTA <i class="dot sota"></i>SOTA <i class="dot ring"></i>Ringed: the operator spotted themselves. Pins mark the park or summit, not the operator's exact position.</p>
  <div id="spots"></div><p><button class="link" data-url="https://pota.app/">Open pota.app to spot yourself</button> <button class="link" data-url="https://sotawatch.sota.org.uk/">Open SOTAwatch</button></p>`;
  map = new SpotMap($("#map"), mapView, { night: () => mapShow.night, grid: () => mapShow.grid, pick: showCard });
  on("#k", "change", e => { spotKind = e.target.value; showSpots(); refreshSpots(); }); on("#b", "change", e => { spotBand = e.target.value; showSpots(); }); on("#m", "change", e => { spotMode = e.target.value; showSpots(); }); on("#who", "change", e => { spotWho = e.target.value; showSpots(); });
  on("#re", "click", refreshSpots); on("[data-url]", "click", e => api("open", { url: e.target.dataset.url }));
  on("#zin", "click", () => map.zoom(1.7)); on("#zout", "click", () => map.zoom(1 / 1.7)); on("#fit", "click", () => map.fitAll()); on("#me", "click", () => { Object.assign(mapView, { k: 0 }); map.go(h); });
  for (const n of ["night", "grid"]) on("#" + n, "change", e => { mapShow[n] = e.target.checked; map.draw(); });
  showSpots(); refreshSpots();
}
const spotKinds = () => spotKind === "both" ? ["pota", "sota"] : [spotKind];
function logSpot(s) { prefill = { call: s.call, freq: s.freq ? String(+s.freq.toFixed(4)) : "", mode: /^[UL]SB$/.test(s.mode) ? "SSB" : s.mode, theirRef: s.ref }; go("contacts"); }
const mhz = s => s.freq ? s.freq.toFixed(4).replace(/0$/, "") : "";
const away = s => { const h = here(); if (!h || s.lat == null) return ""; const p = path(h, s); return Math.round(p.km * .621371) + " mi, " + Math.round(p.deg) % 360 + "°"; };
function rating(s) { const h = here(), day = h ? isDay(new Date(), h.lat, h.lon) : true, n = reportRow(bandOf(s.freq)); return feed.bands?.data?.hf.find(r => r.name === n && r.when === (day ? "day" : "night"))?.state || ""; }
// Fill in the list and the pins, and leave the map where the user put it.
function showSpots() {
  if (tab !== "spots" || !map) return;
  const h = here(), cut = Date.now() - 45 * 6e4, kinds = spotKinds();
  const newest = new Map();
  for (const k of kinds) for (const s of feed[k]?.data || []) { const id = k + s.call + s.ref, o = newest.get(id); if (!o || o.time < s.time) newest.set(id, { ...s, kind: k.toUpperCase(), self: s.self || !!o?.self }); else o.self ||= s.self; }
  spotList = [...newest.values()].filter(s => !s.off && (feed[s.kind.toLowerCase()].error || new Date(s.time) > cut) && (!spotWho || s.self) && (!spotBand || bandOf(s.freq) === spotBand) && (!spotMode || (spotMode === "SSB" ? /^(SSB|USB|LSB)$/ : new RegExp("^" + spotMode)).test(s.mode))).sort((a, b) => a.time < b.time ? 1 : -1);
  $("#note").innerHTML = kinds.map(k => feed[k]?.error || !feed[k] ? staleNote(feed[k], k.toUpperCase() + " spots") : "").join("");
  const lost = spotList.filter(s => s.lat == null).length;
  $("#spots").innerHTML = spotList.length ? `<div class="scroll"><table><tr><th>UTC</th><th>Station</th><th>MHz</th><th>Mode</th><th>Reference</th><th>Where</th>${h ? "<th>From you</th>" : ""}<th>Band</th><th></th></tr>${spotList.slice(0, 200).map((s, i) => { const r = rating(s); return `<tr><td class="n">${uhm(new Date(s.time))}</td><td><b>${esc(s.call)}</b>${s.self ? `<br><span class="small dim">self-spotted</span>` : ""}</td><td class="n">${mhz(s)}</td><td>${esc(s.mode)}</td><td>${esc(s.ref)}</td><td>${esc(s.name)}${s.where ? ", " + esc(s.where) : ""}</td>${h ? `<td class="n">${away(s)}</td>` : ""}<td class="${r}">${r}</td><td class="n">${s.lat == null ? "" : `<button class="link" data-map="${i}">Map</button>`}<button class="link" data-log="${i}">Log</button></td></tr>`; }).join("")}</table></div>${lost ? `<p class="small dim">${lost} of these ${lost === 1 ? "has" : "have"} no known position, so ${lost === 1 ? "it is" : "they are"} not on the map.</p>` : ""}` : kinds.some(k => feed[k]?.data) ? "<p>No spots match right now.</p>" : "";
  const list = $("#spots"); on("[data-log]", "click", e => logSpot(spotList[e.target.dataset.log]), list);
  on("[data-map]", "click", e => { const s = spotList[e.target.dataset.map]; map.go(s); showCard([s]); $(".map").scrollIntoView({ block: "nearest" }); }, list);
  if (picked) { const p = spotList.find(s => s.call === picked.call && s.ref === picked.ref); if (p) map.picked = picked = p; else showCard([]); }
  map.set(spotList.filter(s => s.lat != null), h);
}
function showCard(l) {
  const c = $("#card"); picked = map.picked = l.length === 1 ? l[0] : null; c.hidden = !l.length; map.draw(); if (!l.length) return;
  const s = l[0];
  c.innerHTML = l.length > 1 ? `<button class="x" aria-label="Close">×</button><b>${l.length} stations here</b>${l.map((s, i) => `<button class="link" data-one="${i}">${esc(s.call)}, ${mhz(s)} ${esc(s.mode)}</button>`).join("")}` :
    `<button class="x" aria-label="Close">×</button><b class="big">${esc(s.call)}</b><div><b>${mhz(s)} MHz ${esc(s.mode)}</b></div><div>${esc(s.ref)}, ${esc(s.name)}${s.where ? ", " + esc(s.where) : ""}</div>${away(s) ? `<div>${away(s)} from you</div>` : ""}<div class="small dim">${s.self ? "Spotted themselves" : "Spotted by " + esc(s.by || "another station")} ${age(s.time)}</div>${s.note ? `<div class="small">${esc(s.note)}</div>` : ""}<button class="btn main" id="cardlog">Log this contact</button>`;
  on(".x", "click", () => showCard([]), c); on("[data-one]", "click", e => showCard([l[e.target.dataset.one]]), c); on("#cardlog", "click", () => logSpot(s), c);
}
async function refreshSpots() { await Promise.all(spotKinds().map(k => load(k, "spots/" + k).then(showSpots))); }

const report = m => /^(FT8|FT4|JS8)$/.test(m) ? "-10" : /^(CW|RTTY|PSK31|OLIVIA)$/.test(m) ? "599" : "59";
// ---- going offline ----
// What to save at home. Each step loads one thing and throws when it cannot.
let off = null, offNow = "", offBad = {}, offDone = null, offCalls = null;
const offLoad = async name => { const f = await load(name); if (f.error) throw new Error(f.error); };
async function offList(kind) {
  calls = await api("calls"); const l = calls.lists[kind];
  if (l && Date.now() - new Date(l.date) < 7 * 864e5) return;
  if (!calls.busy) calls = await api("calls/get", { kind });
  if (calls.busy !== kind) throw new Error("another list is being downloaded");
  while (calls.busy === kind) { offSay(calls.stage); await new Promise(r => setTimeout(r, 1000)); calls = await api("calls"); }
  if (calls.problem) throw new Error(calls.problem);
  if (!calls.lists[kind]) throw new Error("the download was stopped");
}
const offSteps = [
  { id: "weather", name: "Weather forecast", why: "Hour by hour for two days, and the week ahead", days: .5, at: () => feed.weather?.data && feed.weather.fetched, get: () => offLoad("weather"), place: true },
  { id: "radar", name: "Radar around you", why: "The latest picture, for the drive. It is out of date within the hour", days: 1 / 24, at: () => off?.radar, get: () => api("offline/radar", {}), place: true, skip: () => off && here() && !off.radarHere && "Not made for your location" },
  { id: "bands", name: "Band conditions", why: "Which bands should work, day and night", days: .5, at: () => feed.bands?.data && feed.bands.fetched, get: async () => { await offLoad("bands"); await offLoad("space"); } },
  { id: "parks", name: "POTA parks", why: "Find a park's number and name", days: 60, at: () => off?.parks.count && off.parks.date, get: () => api("offline/parks", {}), note: () => off?.parks.count ? off.parks.count.toLocaleString() + " parks" : "About 10 MB" },
  { id: "ham", name: "Amateur callsigns", why: "Look up any US ham", days: 21, at: () => calls?.lists.ham?.date, get: () => offList("ham"), note: () => calls?.lists.ham ? "" : "About 190 MB", big: true },
  { id: "gmrs", name: "GMRS callsigns", why: "Look up any US GMRS license", days: 21, at: () => calls?.lists.gmrs?.date, get: () => offList("gmrs"), note: () => calls?.lists.gmrs ? "" : "About 60 MB", big: true },
  { id: "clock", name: "PC clock", why: "FT8 and FT4 need it right within about 1 second", get: async () => { await checkClock(); if (/not checked/.test($("#clock").textContent)) throw new Error("no time server could be reached"); }, clock: true },
];
function offSay(t) { const el = $("#say"); if (el) el.textContent = t; }
function offState(s) {
  if (offNow === s.id) return ["", `<span id="say">Saving</span>`];
  if (s.skip?.()) return ["dim", s.skip()];
  if (s.place && !here()) return ["Poor", `Needs your location. <button class="link" data-go="setup">Set it</button>`];
  if (s.clock) { const c = $("#clock"), t = c.textContent; return /Checking|not checked/.test(t) ? ["Fair", "Not checked"] : c.classList.contains("warn") ? ["Poor", `${esc(t)}. Set it in Windows before you go`] : ["Good", esc(t)]; }
  const t = s.at(), bad = offBad[s.id] ? ` <span class="small Poor">Not updated: ${esc(offBad[s.id])}.</span>` : "", old = t && Date.now() - new Date(t) > s.days * 864e5;
  return t ? [old ? "Fair" : "Good", `${old ? "Old, from" : "Saved"} ${age(t)}${bad}`] : ["Poor", bad ? `Not saved: ${esc(offBad[s.id])}` : "Not saved"];
}
const offWant = s => !s.big || offCalls;
function offlinePage() {
  offCalls ??= !off?.metered;
  const all = offSteps.map(s => [s, ...offState(s)]), poor = all.filter(x => offWant(x[0]) && /Poor|Fair/.test(x[1]));
  page.innerHTML = `<h1>Get ready to go offline</h1>
  <p>Do this at home, before a day in the field. It saves what the launcher normally gets from the internet, so you can still use it where there is no signal.</p>
  <div class="row mid"><button class="btn main" id="ready" ${offNow ? "disabled" : ""}>${offNow ? "Saving" : "Get ready"}</button><label class="check"><input type="checkbox" id="big" ${offCalls ? "checked" : ""} ${offNow ? "disabled" : ""}>Include the callsign lists. They are large the first time.</label></div>
  ${off?.metered ? `<p class="small dim" style="margin-top:8px">Windows says this connection is metered, such as a phone hotspot. The callsign lists could use up its data.</p>` : ""}
  <div id="result" role="status">${!offNow && offDone ? poor.length ? `<div class="stale" style="margin-top:12px"><b>Almost ready.</b> Look at ${list(poor.map(x => x[0].name.replace(/^(?!PC|POTA|GMRS)./, c => c.toLowerCase())))} below.</div>` : `<p style="margin-top:12px"><b class="Good">You're ready to go.</b> Everything below is saved on this PC.</p>` : ""}</div>
  <div class="scroll" style="margin-top:14px"><table><tr><th>What</th><th>For</th><th>Now</th></tr>${all.map(([s, c, t]) => `<tr><td><b>${s.name}</b>${s.note?.() ? `<br><span class="small dim">${s.note()}</span>` : ""}</td><td>${s.why}</td><td>${c && c !== "dim" ? `<span class="${c}">${t}</span>` : c ? `<span class="dim">${t}</span>` : `<b>${t}</b>`}</td></tr>`).join("")}</table></div>
  <div class="row mid"><button class="btn" id="park">Find a POTA park</button><button class="btn" data-go="calls">Look up a callsign</button><button class="btn" data-go="lists">Open the checklists</button></div>
  <h2>What works without internet</h2>
  <ul class="plain"><li><b>Always:</b> your radio programs, contacts, net log, checklists, frequencies, club files, calculators, radio setup, clocks, the ID timer, sunrise and sunset, and the general band guide.</li>
  <li><b>Once saved here:</b> everything in the table above.</li>
  <li><b>Only online:</b> live spots, new weather alerts, and installing or updating programs. Carry a weather radio for storm warnings. Its channels are in <button class="link" data-go="ref">Frequencies</button>.</li></ul>`;
  on("[data-go]", "click", e => go(e.target.dataset.go)); on("#big", "change", e => { offCalls = e.target.checked; }); on("#park", "click", () => parkFinder());
  on("#ready", "click", getReady);
  if (!off) offLook();
}
async function offLook() { [off, calls] = await Promise.all([api("offline"), api("calls")]); if (offCalls === true && off.metered && !offNow && !offDone) offCalls = false; redraw("offline"); }
async function getReady() {
  if (offNow) return; offBad = {}; offDone = null;
  for (const s of offSteps) {
    if (!offWant(s) || s.skip?.() || s.place && !here()) continue;
    offNow = s.id; redraw("offline");
    try { await s.get(); } catch (e) { offBad[s.id] = e.message; }
    try { off = await api("offline"); } catch { }
  }
  offNow = ""; offDone = Date.now(); redraw("offline"); if (tab !== "offline") toast("Saving for offline use has finished. See Go offline.");
}

// Looks up a park in the saved list. pick, when given, gets the chosen number.
let parkQ = "";
async function parkFinder(pick) {
  dlg.innerHTML = `<h2>Find a POTA park</h2><form id="pf" class="row" style="margin-top:12px"><label style="flex:1">Name, state or number<input name="q" value="${esc(parkQ)}" autocomplete="off" spellcheck="false" placeholder="Panther Creek, US-TN or US-0001"></label><button class="btn main">Find</button></form><div id="pl" role="status" style="margin-top:12px"></div><div class="row end"><button type="button" class="btn" id="pclose">Close</button></div>`;
  const f = $("#pf", dlg), el = $("#pl", dlg);
  const find = async () => {
    parkQ = f.q.value.trim(); let a;
    try { a = await api("parks/find?q=" + encodeURIComponent(parkQ)); } catch (e) {
      el.innerHTML = `<p>${esc(e.message[0].toUpperCase() + e.message.slice(1))}.</p><button type="button" class="btn main" id="pget">Download the list (about 10 MB)</button>`;
      return on("#pget", "click", async x => { x.target.disabled = true; x.target.textContent = "Downloading"; try { await api("offline/parks", {}); off = null; await find(); } catch (e) { await find(); throw e; } }, el);
    }
    el.innerHTML = a.parks.length ? `<p class="small dim">${a.total > a.parks.length ? `The ${here() ? "nearest" : "first"} ${a.parks.length} of ${a.total.toLocaleString()}` : some(a.total, "park")}${parkQ ? "" : ", near your location"}</p><div class="scroll" style="max-height:46vh"><table>${a.parks.map(p => `<tr><td class="n"><b>${esc(p.ref)}</b></td><td>${esc(p.name)}<br><span class="small dim">${esc(p.where.split(",").slice(0, 6).join(", "))}${p.where.split(",").length > 6 ? " and more" : ""}</span></td><td class="n">${p.miles == null ? "" : p.miles < 10 ? p.miles.toFixed(1) + " mi" : Math.round(p.miles) + " mi"}</td>${pick ? `<td><button type="button" class="link" data-ref="${esc(p.ref)}">Use</button></td>` : ""}</tr>`).join("")}</table></div><p class="small dim">From pota.app. The distance is to one point in the park, which can be far from its edge. Check that you are inside the park before you start.</p>`
      : parkQ ? `<p>No active park matches <b>${esc(parkQ)}</b>. Try fewer words.</p>` : `<p>Type part of the park's name.</p>`;
    on("[data-ref]", "click", e => { dlg.close(); pick(e.target.dataset.ref); }, el);
  };
  f.onsubmit = run(async e => { e.preventDefault(); await find(); }); on("#pclose", "click", () => dlg.close(), dlg);
  dlg.showModal(); f.q.focus(); f.q.select(); await find();
}

function contactsPage() {
  const q = S.qso, e = editQSO, last = q.entries.at(-1), today = uday(new Date());
  const v = e || { freq: last?.freq || "", mode: last?.mode || "SSB", call: "", theirRef: "", notes: "", ...prefill }; prefill = null;
  if (!e) { v.sent = report(v.mode); v.rcvd = report(v.mode); }
  const n = q.entries.filter(x => x.myRef === q.myRef && uday(new Date(x.time)) === today);
  const need = { POTA: 10, SOTA: 4 }[q.program], count = q.program === "SOTA" ? new Set(n.map(x => x.call)).size : new Set(n.map(x => [x.call, x.band, x.mode].join())).size;
  const days = [...new Map(q.entries.map(x => [x.myRef + "|" + uday(new Date(x.time)), x])).keys()];
  const modes = MODES.includes(v.mode) ? MODES : [v.mode, ...MODES];
  page.innerHTML = `<h1>Contacts</h1>
  <div class="panel"><form id="head" class="row"><label style="width:130px">Program<select name="program">${[["POTA", "POTA"], ["SOTA", "SOTA"], ["", "Neither"]].map(([a, b]) => `<option value="${a}" ${q.program === a ? "selected" : ""}>${b}</option>`).join("")}</select></label>
  <label style="width:190px">${q.program === "SOTA" ? "Your summit" : q.program === "POTA" ? "Your park" : "Your location"}<input class="up" name="myRef" value="${esc(q.myRef)}" placeholder="${q.program === "SOTA" ? "W4G/NG-001" : q.program === "POTA" ? "US-0005" : ""}"></label>${q.program === "POTA" ? `<button type="button" class="btn" id="findpark">Find a park</button>` : ""}
  <p class="grow" style="margin:0 0 6px"><b>${count} today${q.myRef ? " at " + esc(q.myRef) : ""}.</b> ${!need || !q.myRef ? "" : count >= need ? `Past the ${need} needed for ${q.program}.` : `${need - count} more to reach ${need} for ${q.program}.`}</p></form></div>
  <form id="qso" class="panel"><div class="row">
  <label style="width:150px">Callsign<input class="up" name="call" value="${esc(v.call)}" required autocomplete="off" spellcheck="false"></label>
  <label style="width:110px">MHz<input name="freq" value="${esc(v.freq)}" inputmode="decimal" placeholder="14.285" required></label>
  <label style="width:100px">Mode<select name="mode">${modes.map(m => `<option ${m === v.mode ? "selected" : ""}>${esc(m)}</option>`).join("")}</select></label>
  <label style="width:70px">Sent<input name="sent" value="${esc(v.sent)}"></label><label style="width:70px">Rcvd<input name="rcvd" value="${esc(v.rcvd)}"></label>
  <label style="width:130px">Their park or summit<input class="up" name="theirRef" value="${esc(v.theirRef)}"></label>
  <label style="flex:1;min-width:130px">Notes<input name="notes" value="${esc(v.notes)}"></label>
  ${e ? `<label style="width:190px">UTC<input name="time" type="datetime-local" step="1" value="${new Date(e.time).toISOString().slice(0, 19)}" required></label>` : ""}
  <button class="btn main">${e ? "Save changes" : "Log it"}</button>${e ? `<button type="button" class="btn" id="cancel">Cancel</button><button type="button" class="btn bad" id="del">Delete</button>` : ""}</div>
  <p id="dup" class="small" style="margin:8px 0 0">${e ? "" : "Press Enter to log. The time is stamped in UTC."}</p></form>
  ${q.entries.length ? `<div class="scroll"><table><tr><th>UTC</th><th>Callsign</th><th>MHz</th><th>Mode</th><th>Sent</th><th>Rcvd</th><th>Theirs</th><th>Mine</th><th>Notes</th><th></th></tr>${[...q.entries].reverse().map(x => `<tr><td class="n">${x.time.slice(5, 10)} ${x.time.slice(11, 16)}</td><td><b>${esc(x.call)}</b></td><td class="n">${esc(x.freq || x.band)}</td><td>${esc(x.mode)}</td><td class="n">${esc(x.sent)}</td><td class="n">${esc(x.rcvd)}</td><td>${esc(x.theirRef)}</td><td>${esc(x.myRef)}</td><td>${esc(x.notes)}</td><td><button class="link" data-e="${x.id}">Edit</button></td></tr>`).join("")}</table></div>
  <h2>Save for upload</h2><p>Each file holds one place and one UTC day, ready for POTA, SOTA or World Radio League.</p><div class="row">${days.map(d => { const [r, t] = d.split("|"); return `<a class="btn" download href="/export/contacts.adi?ref=${encodeURIComponent(r)}&day=${t}">${esc(r || "No reference")}, ${t}</a>`; }).join("")}<button class="btn" id="new">Start a new log</button></div>` : ""}`;
  const f = $("#qso"), dup = () => {
    if (e) return; const c = f.call.value.trim().toUpperCase(), d = c && n.find(x => x.call === c && x.mode === f.mode.value && x.band.toLowerCase() === bandOf(+f.freq.value).toLowerCase());
    $("#dup").textContent = d ? `Already logged ${c} at ${d.time.slice(11, 16)} UTC on this band and mode.` : "Press Enter to log. The time is stamped in UTC."; $("#dup").className = "small" + (d ? " dup" : "");
  };
  f.oninput = dup; dup();
  f.mode.onchange = () => { f.sent.value = f.rcvd.value = report(f.mode.value); dup(); };
  f.onsubmit = run(async ev => {
    ev.preventDefault(); const d = Object.fromEntries(new FormData(f));
    if (!bandOf(+d.freq)) throw new Error("That frequency is not in an amateur band. Enter it in MHz, such as 14.285.");
    if (e) d.time += (d.time.length === 16 ? ":00" : "") + "Z"; else delete d.time;
    S.qso = await api("qso", { do: "save", entry: { ...d, id: e?.id || "" } }); editQSO = null; contactsPage(); $("#qso").call.focus();
  });
  const h = $("#head"); h.onsubmit = x => x.preventDefault();
  h.onchange = run(async () => { const keep = Object.fromEntries(new FormData(f)); S.qso = await api("qso", { do: "head", head: Object.fromEntries(new FormData(h)) }); if (!e) prefill = keep; contactsPage(); });
  on("#findpark", "click", () => parkFinder(ref => { h.myRef.value = ref; h.onchange(); }));
  on("[data-e]", "click", x => { editQSO = q.entries.find(y => y.id === x.target.dataset.e); contactsPage(); page.scrollTop = 0; });
  on("#cancel", "click", () => { editQSO = null; contactsPage(); });
  on("#del", "click", () => sure("Delete this contact?", `${esc(e.call)} will be removed from the log.`, "Delete", async () => { S.qso = await api("qso", { do: "delete", entry: { id: e.id } }); editQSO = null; contactsPage(); }));
  on("#new", "click", () => sure("Start a new log?", "The current contacts move to the “old logs” folder. Save them for upload first if you have not yet.", "Start a new log", async () => { S.qso = await api("qso", { do: "new" }); editQSO = null; contactsPage(); }));
  if (!e) f.call.focus({ preventScroll: true });
}

function netPage() {
  const l = S.net, e = editNet, v = e || {}, t = d => l.utc ? uhm(d) : hm(d);
  const local = d => new Date(d - d.getTimezoneOffset() * 6e4).toISOString().slice(0, 16);
  page.innerHTML = `<h1>Net log (ICS-309)</h1><form id="head" class="panel row">
  <label style="flex:1;min-width:160px">Incident<input name="incident" value="${esc(l.incident)}"></label><label style="flex:1;min-width:140px">Net name or tactical call<input name="net" value="${esc(l.net)}"></label>
  <label style="flex:1;min-width:160px">Operational period<input name="period" value="${esc(l.period)}"></label><label style="flex:1;min-width:160px">Operator<input name="operator" value="${esc(l.operator)}" placeholder="${esc([S.settings.operator, S.settings.callsign].filter(Boolean).join(", "))}"></label>
  <label style="width:100px">Times<select name="utc"><option value="">Local</option><option value="1" ${l.utc ? "selected" : ""}>UTC</option></select></label></form>
  <form id="ent" class="panel"><div class="row"><label style="width:120px">From<input class="up" name="from" value="${esc(v.from)}" required autocomplete="off"></label><label style="width:80px">Msg no.<input name="fromMsg" value="${esc(v.fromMsg)}" autocomplete="off"></label>
  <label style="width:120px">To<input class="up" name="to" value="${esc(v.to)}" autocomplete="off"></label><label style="width:80px">Msg no.<input name="toMsg" value="${esc(v.toMsg)}" autocomplete="off"></label>
  <label style="flex:1;min-width:220px">Message<input name="text" value="${esc(v.text)}" autocomplete="off"></label>
  ${e ? `<label style="width:190px">${l.utc ? "UTC" : "Local"}<input name="time" type="datetime-local" value="${l.utc ? e.time.slice(0, 16) : local(new Date(e.time))}" required></label>` : ""}
  <button class="btn main">${e ? "Save changes" : "Log it"}</button>${e ? `<button type="button" class="btn" id="cancel">Cancel</button><button type="button" class="btn bad" id="del">Delete</button>` : ""}</div>
  ${e ? "" : `<p class="small dim" style="margin:8px 0 0">Press Enter to log. The time is stamped for you.</p>`}</form>
  ${l.entries.length ? `<div class="scroll"><table><tr><th>Time (${l.utc ? "UTC" : "local"})</th><th>From</th><th>Msg</th><th>To</th><th>Msg</th><th>Message</th><th></th></tr>${[...l.entries].reverse().map(x => `<tr><td class="n">${t(new Date(x.time))}</td><td><b>${esc(x.from)}</b></td><td>${esc(x.fromMsg)}</td><td><b>${esc(x.to)}</b></td><td>${esc(x.toMsg)}</td><td>${esc(x.text)}</td><td><button class="link" data-e="${x.id}">Edit</button></td></tr>`).join("")}</table></div>
  <div class="row"><a class="btn" target="_blank" href="/export/ics309.html">Print or save as PDF</a><a class="btn" download href="/export/ics309.csv">Save for Excel</a><button class="btn" id="new">Start a new log</button></div>` : ""}`;
  const f = $("#ent"), h = $("#head");
  h.onsubmit = x => x.preventDefault();
  h.onchange = run(async x => { const d = Object.fromEntries(new FormData(h)); d.utc = !!d.utc; S.net = await api("net", { do: "head", head: d }); if (x.target.name === "utc") netPage(); });
  f.onsubmit = run(async x => {
    x.preventDefault(); const d = Object.fromEntries(new FormData(f));
    if (e) d.time = (l.utc ? new Date(d.time + "Z") : new Date(d.time)).toISOString();
    S.net = await api("net", { do: "save", entry: { ...d, id: e?.id || "" } }); editNet = null; netPage(); $("#ent").from.focus();
  });
  on("[data-e]", "click", x => { editNet = l.entries.find(y => y.id === x.target.dataset.e); netPage(); page.scrollTop = 0; });
  on("#cancel", "click", () => { editNet = null; netPage(); });
  on("#del", "click", () => sure("Delete this entry?", "It will be removed from the net log.", "Delete", async () => { S.net = await api("net", { do: "delete", entry: { id: e.id } }); editNet = null; netPage(); }));
  on("#new", "click", () => sure("Start a new net log?", "The current log moves to the “old logs” folder. Print or save it first if your agency needs a copy.", "Start a new log", async () => { S.net = await api("net", { do: "new" }); editNet = null; netPage(); }));
}

function listsPage() {
  const L = S.checklists, save = async () => { S.checklists = await api("checklists", S.checklists); };
  page.innerHTML = `<h1>Checklists</h1><div class="days" style="grid-template-columns:repeat(auto-fill,minmax(280px,1fr))">${L.map((l, i) => `<div class="panel"><h2>${esc(l.name)}</h2>${fromClub(l)}<p class="small dim">${l.done.filter(Boolean).length} of ${l.items.length} done</p>${l.items.map((t, j) => `<label class="check" style="padding:5px 0"><input type="checkbox" data-i="${i}" data-j="${j}" ${l.done[j] ? "checked" : ""}>${esc(t)}</label>`).join("")}
  <div class="row" style="margin-top:10px"><button class="btn" data-clear="${i}">Clear checks</button><button class="btn" data-ed="${i}">Edit list</button></div></div>`).join("")}</div>`;
  on("[data-j]", "change", async e => { L[e.target.dataset.i].done[e.target.dataset.j] = e.target.checked; await save(); const { i, j } = e.target.dataset; listsPage(); $(`[data-i="${i}"][data-j="${j}"]`).focus(); });
  on("[data-clear]", "click", async e => { L[e.target.dataset.clear].done.fill(false); await save(); listsPage(); });
  on("[data-ed]", "click", e => { const l = L[e.target.dataset.ed]; ask(`<h2>${esc(l.name)} checklist</h2>${l.club ? `<p class="small dim">This came from ${esc(clubName(l))}. If you change it, it becomes your own.</p>` : ""}<label>One item per line<textarea name="t" rows="14">${esc(l.items.join("\n"))}</textarea></label><div class="row end"><button type="button" class="btn" data-close>Cancel</button><button class="btn main">Save</button></div>`, async d => {
    const was = new Set(l.items.filter((_, i) => l.done[i])); l.items = d.get("t").split("\n").map(x => x.trim()).filter(Boolean); l.done = l.items.map(x => was.has(x)); delete l.club; await save(); listsPage(); }); });
}

// ---- getting started ----
let installingNow = "";
function installButtons() {
  on("[data-install]", "click", async e => {
    if (installingNow) throw new Error("One program at a time. Wait for the first one to finish.");
    const id = e.target.dataset.install, p = programs.find(x => x.id === id); installingNow = id; redraw(tab);
    try { programs = await api("programs/install", { id }); toast(programs.find(x => x.id === id)?.found ? p.name + " is installed." : p.name + " was installed, but was not found yet. Press Search this PC again on the Launch page."); }
    finally { installingNow = ""; if (["start", "launch", "rig"].includes(tab)) redraw(tab); }
  });
  page.querySelectorAll("[data-install]").forEach(b => { b.disabled = !!installingNow; if (b.dataset.install === installingNow) b.textContent = "Installing"; });
}
function startPage() {
  const g = { license: "", uses: [], radio: "", done: {}, ...S.settings.guide }; g.uses ||= []; g.done ||= {};
  const save = async v => { S.settings = await api("guide", { ...g, ...v }); const y = page.scrollTop; startPage(); page.scrollTop = y; };
  const pick = (name, list, type, val) => list.map(([k, n, d]) => `<label class="pick"><input type="${type}" name="${name}" value="${k}" ${[].concat(val).includes(k) ? "checked" : ""}><span><b>${esc(n)}</b>${d ? `<br><span class="small dim">${esc(d)}</span>` : ""}</span></label>`).join("");
  const ready = g.license && g.uses.length && g.radio, now = { settings: S.settings, channels: S.channels.length, contacts: S.qso.entries.length, programs };
  const steps = ready ? plan(g).map(s => ({ ...s, self: autoDone(s, now), done: !!g.done[s.id] || autoDone(s, now) })) : [], left = steps.filter(s => !s.done && !s.optional), next = left[0];
  const act = s => {
    const p = s.program && programs.find(x => x.id === s.program); let h = "";
    if (p && !p.found) h += p.install ? `<button class="btn ${s === next ? "main" : ""}" data-install="${esc(p.id)}">Install ${esc(p.name)}</button><button class="link" data-url="${esc(p.url)}">Its download page</button>` : `<button class="btn ${s === next ? "main" : ""}" data-url="${esc(p.url)}">Open the download page</button><button class="link" data-rescan="1">I installed it</button>`;
    if (p?.found) h += `<button class="btn" data-run="${esc(p.id)}">Start ${esc(p.name)}</button>`;
    if (s.page) h += `<button class="btn ${s === next ? "main" : ""}" data-go="${s.page}">${esc(s.press)}</button>`;
    return h + (s.links || []).map(l => `<button class="link" data-url="${esc(l.url)}">${esc(l.name)}</button>`).join("");
  };
  page.innerHTML = `<div class="row mid"><h1 class="grow">Getting started</h1><button class="link" id="hideguide">Hide this page</button></div>
  <details id="qs" ${ready ? "" : "open"}><summary>${ready ? `Your answers: ${esc(licenses.find(x => x[0] === g.license)?.[1])}, ${g.uses.length} interest${g.uses.length > 1 ? "s" : ""}, ${esc(radios.find(x => x[0] === g.radio)?.[1].replace("I don't have one yet", "no radio yet"))}. Change them` : "Answer three questions to get your plan"}</summary>
  <div class="panel"><fieldset><legend>What license do you have?</legend><div class="picks">${pick("license", licenses, "radio", g.license)}</div></fieldset>
  <fieldset><legend>What would you like to do? Choose any number.</legend><div class="picks">${pick("uses", uses, "checkbox", g.uses)}</div></fieldset>
  <fieldset><legend>What radio do you have? Choose the one you will use most.</legend><div class="picks">${pick("radio", radios, "radio", g.radio)}</div></fieldset></div></details>
  ${ready ? `<h2>Your plan</h2><p role="status">${left.length ? `${steps.filter(s => s.done).length} of ${steps.length} steps done. Take them in order, over as many days as you like.` : "All done. Everything you need is on the Launch page."}</p>
  <ol class="steps">${steps.map(s => `<li class="${s.done ? "did" : s === next ? "next" : ""}"><details ${s === next ? "open" : ""}><summary><span>${esc(s.title)}</span>${s.optional ? ` <span class="small dim">Optional</span>` : ""}${s.done ? ` <span class="small Good">Done</span>` : ""}</summary>
    ${s.text.map(t => `<p>${esc(t)}</p>`).join("")}<div class="row mid">${act(s)}${s.self ? "" : `<label class="check"><input type="checkbox" data-done="${s.id}" ${s.done ? "checked" : ""}>Done</label>`}</div></details></li>`).join("")}</ol>` : ""}`;
  on("input[name]", "change", e => { const f = n => [...page.querySelectorAll(`[name=${n}]:checked`)].map(x => x.value); const was = $("#qs").open; return save({ license: f("license")[0] || "", uses: f("uses"), radio: f("radio")[0] || "" }).then(() => { $("#qs").open = was; page.querySelector(`[name=${e.target.name}][value=${e.target.value}]`)?.focus(); }); });
  on("[data-done]", "change", e => save({ done: { ...g.done, [e.target.dataset.done]: e.target.checked } }));
  on("[data-go]", "click", e => go(e.target.dataset.go)); on("[data-url]", "click", e => api("open", { url: e.target.dataset.url }));
  on("[data-run]", "click", e => launch({ id: e.target.dataset.run }, e.target)); on("[data-rescan]", "click", async e => { await rescan(e.target); startPage(); });
  on("#hideguide", "click", async () => { S.settings = await api("guide", { ...g, hidden: true }); navGuide(); go("launch"); toast("Hidden. You can bring it back from Setup."); }); installButtons();
}

// ---- radio setup ----
function rigPage() {
  const g = { license: "", uses: [], radio: "", rig: "", box: "", done: {}, ...S.settings.guide }; g.uses ||= []; g.done ||= {};
  const r = findRig(g.rig), need = needsBox(r), b = need ? findBox(g.box) : null, s = setup(g.rig, g.box);
  const save = async v => { S.settings = await api("guide", { ...g, ...v }); const y = page.scrollTop; rigPage(); page.scrollTop = y; };
  // Another radio or interface means other steps, so their ticks go.
  const fresh = () => Object.fromEntries(Object.entries(g.done).filter(([k]) => !k.startsWith("rig-")));
  const start = p => { const x = p && programs.find(v => v.id === p); return x ? x.found ? `<button class="btn" data-run="${esc(x.id)}">Start ${esc(x.name)}</button>` : x.install ? `<button class="btn" data-install="${esc(x.id)}">Install ${esc(x.name)}</button>` : `<button class="btn" data-url="${esc(x.url)}">Get ${esc(x.name)}</button>` : ""; };
  const link = l => `<button class="link" data-url="${esc(l.url)}">${esc(l.name)}</button>`;
  page.innerHTML = `<div class="row mid"><h1 class="grow">Radio setup</h1>${s ? `<button class="btn noprint" id="print">Print this guide</button>` : ""}</div>
  <p class="noprint">Choose your radio, and get the steps to connect it to this PC for fldigi and other digital programs.</p>
  <div class="panel noprint"><label for="rig"><b>Which radio do you have?</b></label>
  <select id="rig"><option value="">Choose your radio</option>${[...new Set(rigs.map(x => x.brand))].map(n => `<optgroup label="${esc(n)}">${rigs.filter(x => x.brand === n).map(x => `<option value="${x.id}" ${x === r ? "selected" : ""}>${esc(x.name)}</option>`).join("")}</optgroup>`).join("")}</select>
  ${r && !need ? `<p>This radio has its own sound card, so it needs only a USB cable.</p>` : ""}
  ${need ? `<fieldset class="boxes"><legend>Which sound card or interface do you have?</legend><div class="picks">${boxes.map(x => `<label class="pick"><input type="radio" name="box" value="${x.id}" ${x === b ? "checked" : ""}><span><b>${esc(x.name)}</b><br><span class="small dim">${esc(x.about)}</span></span></label>`).join("")}</div></fieldset>` : ""}</div>
  ${s ? `<h2>${esc(r.brand === "Not listed" ? r.name : `${r.brand === "Handhelds" ? "" : r.brand + " "}${r.name}`)}${b && b.id !== "none" ? ` with ${esc(b.id === "other" ? "another interface" : b.name)}` : ""}</h2>
  <p class="small dim">${s.tested ? "Tested by a ham: " + esc(s.tested) : "These steps come from manuals and other hams' guides. Nobody has tried them with this launcher yet, so check each one as you go."}</p>
  ${S.clubs.flatMap(c => c.setups.filter(x => x.radio === g.rig && (!x.box || !b || x.box === g.box)).map(x => `<div class="panel tips"><h2>Tips from ${esc(c.name)}</h2>${setupText(x)}<p class="small dim">These come from the club's file. Where they differ from the steps below, ask the club.</p></div>`)).join("")}
  <ol class="steps guide">${s.steps.map(t => `<li class="${g.done["rig-" + t.id] ? "did" : ""}"><div class="step"><h3>${esc(t.title)}</h3>
    ${t.warn ? `<p class="warn"><b>${esc(t.warn)}</b></p>` : ""}${t.text.map(x => `<p>${esc(x)}</p>`).join("")}
    ${t.set?.length ? `<table><tr><th>Radio menu</th><th>Set it to</th></tr>${t.set.map(([m, v]) => `<tr><td>${esc(m)}</td><td><b>${esc(v)}</b></td></tr>`).join("")}</table>` : ""}
    ${t.look?.length ? `${t.set?.length ? `<p>Also look for these in the manual. Their menu numbers have not been checked.</p>` : ""}<ul>${t.look.map(x => `<li>${esc(x)}</li>`).join("")}</ul>` : ""}
    <div class="row mid noprint">${start(t.program)}${(t.links || []).map(link).join("")}<label class="check"><input type="checkbox" data-done="rig-${t.id}" ${g.done["rig-" + t.id] ? "checked" : ""}>Done</label></div></div></li>`).join("")}</ol>
  ${s.fix.length ? `<h2>If something goes wrong</h2><dl class="fix">${s.fix.map(([q, a]) => `<dt>${esc(q)}</dt><dd>${esc(a)}</dd>`).join("")}</dl>` : ""}
  <div class="noprint">${s.links.length ? `<h2>Where these steps come from</h2><div class="row mid">${s.links.map(link).join("")}</div>` : ""}
  <h2>Videos</h2><div class="row mid">${link({ name: "K4REF's fldigi series on YouTube", url: "https://www.youtube.com/playlist?list=PL0-gH_7Nm60Z6p2neDg9pZxIbGPPkDNmh" })}</div></div>` : ""}`;
  on("#rig", "change", e => save({ rig: e.target.value, done: fresh() }).then(() => $("#rig").focus()));
  on("[name=box]", "change", e => save({ box: e.target.value, done: fresh() }).then(() => page.querySelector("[name=box]:checked")?.focus()));
  on("[data-done]", "change", e => { const k = e.target.dataset.done; return save({ done: { ...g.done, [k]: e.target.checked } }).then(() => page.querySelector(`[data-done=${k}]`)?.focus()); });
  on("[data-url]", "click", e => api("open", { url: e.target.dataset.url })); on("[data-run]", "click", e => launch({ id: e.target.dataset.run }, e.target));
  on("#print", "click", () => window.print()); installButtons();
}

// ---- club files ----
const clubName = x => S.clubs.find(c => c.id === x.club)?.name || "a club file";
const fromClub = x => x.club ? `<div class="small dim">From ${esc(clubName(x))}</div>` : "";
const rigName = id => { const r = findRig(id); return r ? r.brand === "Handhelds" || r.brand === "Not listed" ? r.name : `${r.brand} ${r.name}` : "A radio this version does not know"; };
const setupText = x => `${x.set?.length ? `<table><tr><th>Radio menu</th><th>Set it to</th></tr>${x.set.map(([m, v]) => `<tr><td>${esc(m)}</td><td><b>${esc(v)}</b></td></tr>`).join("")}</table>` : ""}${x.note ? `<p>${esc(x.note)}</p>` : ""}`;
const some = (n, one, many = one + "s") => `${n} ${n === 1 ? one : many}`;
const list = a => a.filter(Boolean).join(", ").replace(/, ([^,]*)$/, " and $1");
const madeOn = d => d ? new Date(d + "T12:00").toLocaleDateString(undefined, { year: "numeric", month: "long", day: "numeric" }) : "";
const clubWho = c => [c.by && `Made by ${esc(c.by)}`, madeOn(c.made)].filter(Boolean).join(", ");
const clubLink = c => c.link ? `<button type="button" class="link" data-url="${esc(c.link)}">${esc(new URL(c.link).host)}</button>` : "";
let mine = null; // the file being made, kept while the user looks at other pages

function clubPage() {
  const own = x => !x.club; mine ||= { name: "", by: "", about: "", link: "", ...S.myClub, setups: S.myClub.setups || [], ch: new Set, li: new Set };
  const C = S.channels.filter(own), L = S.checklists.filter(own), m = mine, holds = c => list([[S.channels, "channel"], [S.checklists, "checklist"]].map(([a, n]) => { const k = a.filter(x => x.club === c.id).length; return k && some(k, n); }).concat(c.setups.length && some(c.setups.length, "radio setup")));
  page.innerHTML = `<h1>Club files</h1><p>A club file lets a club share its repeaters, checklists and radio setups with its members. It holds information only, never programs.</p>
  <div class="row mid"><button class="btn main" id="openclub">Open a club file</button><input type="file" id="clubfile" accept=".json" hidden></div>
  ${S.clubs.length ? `<h2>Added on this PC</h2>${S.clubs.map(c => `<div class="panel" style="max-width:760px"><h2>${esc(c.name)}</h2><p class="small dim">${clubWho(c)}</p>${c.about ? `<p>${esc(c.about)}</p>` : ""}<p>${holds(c) ? `Added ${holds(c)}.` : "Nothing from it is left on this PC."}</p><div class="row mid"><button class="btn" data-rm="${esc(c.id)}">Remove</button>${clubLink(c)}</div></div>`).join("")}` : ""}
  <details id="make" ${m.open ? "open" : ""}><summary>Make a file for your club</summary>
  <form id="mf" class="panel" style="display:grid;gap:14px;max-width:760px"><p><b>Everyone who gets the file can read all of it.</b> Leave out phone numbers, home addresses, and anything the club or an agency wants kept private.</p>
  <div class="row"><label style="flex:2">Club name<input name="name" value="${esc(m.name)}" maxlength="80" required></label><label style="flex:1">Made by (optional)<input name="by" value="${esc(m.by)}" maxlength="80"></label></div>
  <label>What is it for? (optional)<input name="about" value="${esc(m.about)}" maxlength="600" placeholder="Repeaters and go-kit list for the county RACES group"></label>
  <label>Club website (optional)<input name="link" type="url" value="${esc(m.link)}" maxlength="300" placeholder="https://"></label>
  <fieldset><legend>Channels to share</legend>${C.length ? `<button type="button" class="link" id="allch">Choose all</button>${C.map((c, i) => `<label class="check"><input type="checkbox" data-ch="${i}" ${m.ch.has(c.name + c.freq) ? "checked" : ""}><span><b>${esc(c.name)}</b> ${esc(c.freq)} ${esc(c.tone)}${c.note ? ` <span class="dim">${esc(c.note)}</span>` : ""}</span></label>`).join("")}` : `<p>You have no channels of your own yet. <button type="button" class="link" data-go="ref">Add them in Frequencies</button> first.</p>`}</fieldset>
  <fieldset><legend>Checklists to share</legend>${L.map((l, i) => `<label class="check"><input type="checkbox" data-li="${i}" ${m.li.has(l.name) ? "checked" : ""}>${esc(l.name)} <span class="dim">(${some(l.items.length, "line")})</span></label>`).join("")}</fieldset>
  <fieldset><legend>Radio setups to share</legend>${m.setups.map((x, i) => `<div class="setup"><b>${esc(rigName(x.radio))}</b>${x.box ? ` with ${esc(findBox(x.box)?.name || "another interface")}` : ""}${setupText(x)}<button type="button" class="link" data-es="${i}">Edit</button> <button type="button" class="link" data-ds="${i}">Remove</button></div>`).join("")}<button type="button" class="btn" id="addsetup">Add a radio setup</button></fieldset>
  <div class="row mid"><button class="btn main">Save the club file</button><span class="small dim">Then email it, put it on the club's website, or <button type="button" class="link" data-url="https://letsplayradio.com/#share">share it on letsplayradio.com</button></span></div></form></details>`;
  const read = async file => {
    if (!file) return; if (file.size > 256 * 1024) throw new Error("That file is too large to be a club file.");
    const text = await file.text(), p = await api("club/look", { text }), c = p.file, sect = (n, t, h) => n ? `<details><summary>${t}</summary>${h}</details>` : "";
    ask(`<h2>${p.have ? "Update" : "Add"} ${esc(c.name)}?</h2><p class="small dim">${clubWho(c)}</p>${c.about ? `<p>${esc(c.about)}</p>` : ""}
    ${p.have ? `<p>This takes the place of <b>${esc(p.have.name)}</b>${p.have.made ? `, made ${madeOn(p.have.made)}` : ""}. Your own entries stay as they are.</p>` : `<p>The name is what the file says, so be sure you know where it came from.</p>`}
    ${sect(c.channels.length, some(c.channels.length, "channel"), `<div class="scroll"><table>${c.channels.map(x => `<tr><td><b>${esc(x.name)}</b></td><td class="n">${esc(x.freq)}</td><td class="n">${esc(x.tone)}</td><td>${esc(x.note)}</td></tr>`).join("")}</table></div>`)}
    ${sect(c.checklists.length, some(c.checklists.length, "checklist"), c.checklists.map(x => `<h3>${esc(x.name)}</h3><ul>${x.items.map(t => `<li>${esc(t)}</li>`).join("")}</ul>`).join(""))}
    ${sect(c.setups.length, some(c.setups.length, "radio setup"), c.setups.map(x => `<h3>${esc(rigName(x.radio))}</h3>${setupText(x)}`).join(""))}
    ${p.same ? `<p class="small dim">You already have ${some(p.same, "of these channels", "of these channels")}, so ${p.same === 1 ? "it is" : "they are"} left out.</p>` : ""}
    <div class="row end"><button type="button" class="btn" data-close>Cancel</button><button class="btn main">${p.have ? "Update" : "Add"}</button></div>`, async () => { Object.assign(S, await api("club/add", { text })); clubPage(); toast(`${c.name} was ${p.have ? "updated" : "added"}.`); });
  };
  on("#openclub", "click", () => $("#clubfile").click()); on("#clubfile", "change", e => { const f = e.target.files[0]; return read(f).finally(() => { e.target.value = ""; }); });
  on("[data-rm]", "click", e => { const c = S.clubs.find(x => x.id === e.target.dataset.rm); sure(`Remove ${esc(c.name)}?`, "Everything it added goes. Your own entries stay, and so do the ones you changed.", "Remove", async () => { Object.assign(S, await api("club/remove", { id: c.id })); clubPage(); toast("Removed."); }); });
  on("[data-url]", "click", e => api("open", { url: e.target.dataset.url })); on("[data-go]", "click", e => go(e.target.dataset.go));
  $("#make").ontoggle = () => { m.open = $("#make").open; };
  const f = $("#mf"), again = () => { const y = page.scrollTop; clubPage(); page.scrollTop = y; };
  f.oninput = e => { const t = e.target, flip = (s, k) => t.checked ? s.add(k) : s.delete(k); if (t.dataset.ch) { const c = C[t.dataset.ch]; flip(m.ch, c.name + c.freq); } else if (t.dataset.li) flip(m.li, L[t.dataset.li].name); else if (t.name) m[t.name] = t.value; };
  on("#allch", "click", () => { C.forEach(c => m.ch.add(c.name + c.freq)); again(); });
  const edit = i => { const x = m.setups[i] || { radio: S.settings.guide?.rig || "", box: "", set: [], note: "" };
    ask(`<h2>Radio setup</h2><label>Radio<select name="radio" required><option value="">Choose the radio</option>${[...new Set(rigs.map(r => r.brand))].filter(n => n !== "Not listed").map(n => `<optgroup label="${esc(n)}">${rigs.filter(r => r.brand === n).map(r => `<option value="${r.id}" ${r.id === x.radio ? "selected" : ""}>${esc(r.name)}</option>`).join("")}</optgroup>`).join("")}</select></label>
    <label>Sound card or interface<select name="box"><option value="">Any, or none</option>${boxes.filter(b => !["none", "other"].includes(b.id)).map(b => `<option value="${b.id}" ${b.id === x.box ? "selected" : ""}>${esc(b.name)}</option>`).join("")}</select></label>
    <label>Radio menus, one per line, such as: 46 DATA SPEED = 1200<textarea name="set" rows="6">${esc(x.set.map(p => p.join(" = ")).join("\n"))}</textarea></label><label>Tips<textarea name="note" rows="4" maxlength="1000">${esc(x.note)}</textarea></label>
    <div class="row end"><button type="button" class="btn" data-close>Cancel</button><button class="btn main">Keep it</button></div>`, d => {
      const set = d.get("set").split("\n").map(t => t.trim()).filter(Boolean).map(t => { const k = t.lastIndexOf("="); if (k < 1 || !t.slice(k + 1).trim()) throw new Error(`Write the menu, an equals sign and the setting: "${t}"`); return [t.slice(0, k).trim(), t.slice(k + 1).trim()]; });
      if (!set.length && !d.get("note").trim()) throw new Error("Add at least one menu setting or a tip.");
      m.setups[i ?? m.setups.length] = { radio: d.get("radio"), box: d.get("box"), set, note: d.get("note").trim() }; m.open = true; again();
    }); };
  on("#addsetup", "click", () => edit()); on("[data-es]", "click", e => edit(+e.target.dataset.es)); on("[data-ds]", "click", e => { m.setups.splice(e.target.dataset.ds, 1); again(); });
  f.onsubmit = run(async e => {
    e.preventDefault();
    const v = await api("club/make", { name: m.name, by: m.by, about: m.about, link: m.link.trim(), channels: C.filter(c => m.ch.has(c.name + c.freq)), checklists: L.filter(l => m.li.has(l.name)).map(l => ({ name: l.name, items: l.items })), setups: m.setups });
    S.myClub = v.myClub; saveText(v.text, v.name, "application/json"); toast(`${v.name} is in your Downloads folder.`);
  });
}

// ---- callsign lookup ----
let calls = null, callQ = "", callA = null, callTimer;
const KINDS = { ham: "Amateur", gmrs: "GMRS" };
async function loadCalls() {
  clearTimeout(callTimer);
  try { calls = await api("calls"); } catch { }
  if (tab === "calls") { callLists(); if (calls?.busy) callTimer = setTimeout(async () => { const was = calls.busy; await loadCalls(); if (was && !calls?.busy && !calls?.problem && callQ && callA && !callA.exact) lookUp(callQ).catch(() => { }); }, 1000); }
}
function callsPage() {
  page.innerHTML = `<h1>Callsign lookup</h1>
  <form id="cf" class="row"><label>Amateur or GMRS callsign<input name="q" class="up callq" maxlength="16" autocomplete="off" spellcheck="false" value="${esc(callQ)}"></label><button class="btn main">Look up</button></form>
  <div id="found" role="status"></div><h2>FCC lists saved on this PC</h2><div id="lists"></div>
  <p class="small dim">US licenses only. The FCC updates its lists every week. Names and places are what each licensee gave the FCC, so they may not match where the station is today.</p>`;
  const f = $("#cf"); f.onsubmit = run(async e => { e.preventDefault(); await lookUp(f.q.value); f.q.select(); });
  f.q.focus(); f.q.select(); callFound(); callLists(); loadCalls();
}
async function lookUp(q) {
  callQ = q.trim().toUpperCase(); callA = null; const mine = callQ, el = $("#found"); if (el) el.innerHTML = `<p class="dim">Looking</p>`;
  try { const a = await api("calls/find?q=" + encodeURIComponent(callQ)); if (mine === callQ) callA = a; } finally { if (tab === "calls") callFound(); }
}
function callFound() {
  const el = $("#found"), a = callA; if (!el) return; if (!a) { el.innerHTML = ""; return; }
  const day = s => s ? new Date(s + "T12:00").toLocaleDateString(undefined, { year: "numeric", month: "long", day: "numeric" }) : "Not listed", place = l => esc([l.city, [l.state, l.zip].filter(Boolean).join(" ")].filter(Boolean).join(", "));
  const l = a.found[0], links = c => `<button class="link" data-url="https://www.qrz.com/db/${esc(c)}">Look on QRZ.com</button>`;
  if (a.exact) el.innerHTML = `<div class="panel lic"><div class="row mid"><b class="bigcall">${esc(l.call)}</b><span>${esc(l.service)}${l.class ? ", " + esc(l.class) + " class" : ""}</span><span class="${l.active ? "Good" : "Poor"}">${l.active ? "Active" : "Expired"}</span></div>
    <p class="who">${esc(l.name) || "No name listed"}<br><span class="dim">${place(l)}</span></p>${l.trustee ? `<p>Trustee: ${esc(l.trustee)}</p>` : ""}
    <div class="stats"><div><b>${day(l.granted)}</b><span>granted</span></div><div><b>${day(l.expires)}</b><span>${l.active ? "expires" : "expired"}</span></div></div>
    <div class="row mid">${l.service === "Amateur" ? `<button class="btn" id="logit">Log a contact</button>` : ""}${l.page ? `<button class="link" data-url="${esc(l.page)}">Open the FCC record</button>` : ""}${l.service === "Amateur" ? links(l.call) : ""}</div>
    <p class="small dim">${a.source === "callook" ? "From callook.info" : `From the FCC list of ${day(String(calls?.lists[l.service === "GMRS" ? "gmrs" : "ham"]?.date || "").slice(0, 10))}, saved on this PC`}</p></div>`;
  else {
    const none = a.need ? `<p><b>${esc(a.q)}</b> looks like ${a.need === "gmrs" ? "a GMRS" : "an amateur"} callsign. ${a.need === "gmrs" ? "Download the GMRS list below to look it up." : `It could not be looked up online: ${esc(a.error)}. The amateur list below works without internet.`}</p>`
      : a.kind === "abroad" ? `<p><b>${esc(a.q)}</b> is not a US callsign, and only US licenses are covered here. ${links(a.q)}</p>`
      : `<p>No current license was found for <b>${esc(a.q)}</b>. Check the spelling. A license granted this week may not be listed yet.</p>`;
    el.innerHTML = a.found.length ? `${a.kind === "part" ? "" : `<p>No current license was found for <b>${esc(a.q)}</b>.</p>`}<p>${a.more ? "The first " + a.found.length : a.found.length} callsign${a.found.length > 1 ? "s" : ""} starting with ${esc(a.q)}:</p><div class="scroll"><table><tr><th>Callsign</th><th>Name</th><th>Place</th><th>Service</th><th></th></tr>${a.found.map(l => `<tr><td class="n"><button class="link" data-call="${esc(l.call)}">${esc(l.call)}</button></td><td>${esc(l.name)}</td><td>${place(l)}</td><td>${esc(l.service)}</td><td class="${l.active ? "" : "Poor"}">${l.active ? "" : "Expired"}</td></tr>`).join("")}</table></div>`
      : a.kind === "part" ? `<p>No saved callsign starts with <b>${esc(a.q)}</b>. ${Object.keys(calls?.lists || {}).length < 2 ? "Part of a callsign can only be found in the lists saved below." : ""}</p>` : none;
  }
  on("[data-url]", "click", e => api("open", { url: e.target.dataset.url }), el); on("[data-call]", "click", async e => { $("#cf").q.value = e.target.dataset.call; await lookUp(e.target.dataset.call); }, el);
  on("#logit", "click", () => { prefill = { call: l.call }; go("contacts"); }, el);
}
function callLists() {
  const el = $("#lists"); if (!el || !calls) return;
  el.innerHTML = `${calls.problem ? `<p class="stale">The list was not downloaded: ${esc(calls.problem)}.</p>` : ""}<div class="scroll"><table>${Object.entries(KINDS).map(([k, n]) => {
    const l = calls.lists[k], busy = calls.busy === k, old = l && Date.now() - new Date(l.date) > 30 * 864e5;
    return `<tr><td><b>${n}</b><br><span class="small dim">${busy ? esc(calls.stage) : l ? `${l.count.toLocaleString()} callsigns, FCC file of ${new Date(l.date).toLocaleDateString(undefined, { month: "long", day: "numeric", year: "numeric" })}` : k === "ham" ? "Not saved. Calls are looked up on callook.info when online." : "Not saved. GMRS calls need this list."}</span>${old && !busy ? `<br><span class="small Fair">More than a month old</span>` : ""}</td><td style="text-align:right">${busy ? `<button class="btn" id="cstop">Stop</button>` : `<button class="btn" data-get="${k}" ${calls.busy ? "disabled" : ""}>${l ? "Update" : "Download"}</button>`}</td></tr>`;
  }).join("")}</table></div>${calls.news || calls.waiting ? `<p>${esc(calls.news ? calls.news + "." : calls.waiting)}</p>` : ""}<label class="check" style="margin:0 0 10px"><input type="checkbox" id="weekly" ${S.settings.keepCalls ? "" : "checked"}>Update saved lists every week</label><p>The amateur file is about 190 MB and the GMRS file about 60 MB, so download them on Wi-Fi before you go out. After that, lookups work without internet. A new list replaces the old one once it is complete. The weekly update runs while the launcher is open and the PC is plugged in, and skips metered connections such as phone hotspots.</p>`;
  on("#weekly", "change", async e => { S.settings = await api("calls/weekly", { on: e.target.checked }); loadCalls(); }, el);
  on("[data-get]", "click", async e => { calls = await api("calls/get", { kind: e.target.dataset.get }); callLists(); loadCalls(); }, el); on("#cstop", "click", async () => { await api("calls/stop", {}); loadCalls(); }, el);
}
// Directories that others keep up to date. These only open their websites.
const finders = `<h2>Find clubs, nets and repeaters</h2><div class="row mid"><button class="btn" data-url="https://taraconnect.app/">Find Tennessee clubs and nets</button><button class="btn" data-url="https://www.arrl.org/find-a-club">Find a US club</button><button class="btn" data-url="https://www.repeaterbook.com/">Find repeaters</button></div><p class="small dim" style="margin-top:8px">These open the websites of TARA (the Tennessee Amateur Radio Association), ARRL and RepeaterBook, and need internet. Check a net's time with the club before you count on it.</p>`;
const openUrls = () => on("[data-url]", "click", e => api("open", { url: e.target.dataset.url }));

function refPage() {
  const C = S.channels, tbl = (h, r) => `<div class="scroll"><table><tr>${h.map(x => `<th>${x}</th>`).join("")}</tr>${r.map(x => `<tr>${x.map((c, i) => `<td class="n">${i ? esc(c) : `<b>${esc(c)}</b>`}</td>`).join("")}</tr>`).join("")}</table></div>`;
  page.innerHTML = `<h1>Frequencies</h1><h2>Your local channels</h2><p>Add your county's RACES repeaters, simplex channels and packet gateways here, or <button class="link" data-go="club">add a club's file</button>.</p>
  ${C.length ? `<div class="scroll"><table><tr><th>Name</th><th>MHz and offset</th><th>Tone</th><th>Note</th><th></th></tr>${C.map((c, i) => `<tr><td><b>${esc(c.name)}</b>${fromClub(c)}</td><td class="n">${esc(c.freq)}</td><td class="n">${esc(c.tone)}</td><td>${esc(c.note)}</td><td><button class="link" data-c="${i}">Edit</button></td></tr>`).join("")}</table></div>` : ""}<button class="btn" id="add">Add a channel</button>
  ${finders}
  <h2>Common activity, MHz</h2>${tbl(["Band", "CW, QRP and SOTA", "FT8", "JS8", "SSB, QRP"], frequencies)}<p class="small dim">Customary spots, not assignments. Listen first.</p>
  <h2>US phone segments, MHz</h2>${tbl(["Band", "General and up", "Notes"], phone)}
  <h2>VHF and UHF simplex</h2><p>146.520 (2 m calling), 446.000 (70 cm calling), 223.500 (1.25 m calling), 52.525 (6 m FM calling), 144.200 and 50.125 (SSB calling), 144.390 (APRS in North America).</p>
  <h2>NOAA Weather Radio</h2><p class="n" style="white-space:normal">${weatherRadio.join(", ")} MHz FM</p><h2>Time signals</h2><p>${timeStations}</p>
  <p class="small dim">Checked December 2026. Your license class and the current FCC rules decide what you may use.</p>`;
  const edit = i => { const c = C[i] || {}; ask(`<h2>${C[i] ? "Edit" : "Add a"} channel</h2>${c.club ? `<p class="small dim">This came from ${esc(clubName(c))}. If you change it, it becomes your own.</p>` : ""}<label>Name<input name="name" value="${esc(c.name)}" required placeholder="County primary repeater"></label><label>MHz and offset<input name="freq" value="${esc(c.freq)}" required placeholder="146.940 -"></label><label>Tone<input name="tone" value="${esc(c.tone)}"></label><label>Note<input name="note" value="${esc(c.note)}"></label><div class="row end">${C[i] ? `<button type="button" class="btn bad" id="del">Remove</button>` : ""}<button type="button" class="btn" data-close>Cancel</button><button class="btn main">Save</button></div>`,
    async d => { const n = [...C]; n[i ?? n.length] = Object.fromEntries(d); S.channels = await api("channels", n); refPage(); }); on("#del", "click", async () => { S.channels = await api("channels", C.filter((_, j) => j !== i)); dlg.close(); refPage(); }, dlg); };
  openUrls(); on("[data-go]", "click", e => go(e.target.dataset.go)); on("[data-c]", "click", e => edit(+e.target.dataset.c)); on("#add", "click", () => edit());
}

function toolsPage() {
  const h = here();
  page.innerHTML = `<h1>Calculators</h1><div class="panel"><h2>Distance and heading</h2><div class="row"><label style="width:160px">From grid<input id="a" class="up" value="${esc(S.settings.grid)}"></label><label style="width:160px">To grid<input id="b" class="up" placeholder="FN31pr"></label></div><p id="o1" style="margin-top:12px"></p></div>
  <div class="panel"><h2>Coordinates to grid</h2><div class="row"><label style="width:160px">Latitude<input id="la" value="${h ? h.lat : ""}" placeholder="39.7392"></label><label style="width:160px">Longitude<input id="lo" value="${h ? h.lon : ""}" placeholder="-104.9903"></label></div><p id="o2" style="margin-top:12px"></p></div><p class="dim">West longitudes and south latitudes are negative.</p>
  <div class="panel"><h2>Wire antenna length</h2><div class="row"><label style="width:160px">Frequency in MHz<input id="mhz" inputmode="decimal" value="7.2"></label></div><div id="o3" style="margin-top:12px"></div></div>
  <div class="panel"><h2>How long will my battery last?</h2><div class="row">
  <label style="width:240px">Battery type<select id="bt">${batteries.map(([k, n]) => `<option value="${k}">${n}</option>`).join("")}</select></label><label style="width:140px">Amp-hours (Ah)<input id="ah" inputmode="decimal" value="20"></label>
  <label style="width:240px">Radio<select id="br"><option value="0.5 3">Low power, about 10 W</option><option value="1.5 20">Full size, about 100 W</option><option value="0.5 10">Car radio for 2 m and 70 cm, about 50 W</option></select></label></div>
  <div class="row" style="margin-top:10px"><label style="width:160px">Amps on receive<input id="rx" inputmode="decimal" value="0.5"></label><label style="width:160px">Amps on transmit<input id="tx" inputmode="decimal" value="3"></label><label style="width:300px">How much you transmit<select id="du"><option value="0.1">Mostly listening (10%)</option><option value="0.3">Calling CQ or running a net (30%)</option><option value="0.5">FT8, or long messages (50%)</option></select></label></div>
  <p id="o4" style="margin-top:12px" role="status"></p><p class="small dim">The amps are typical guesses. Your radio's manual lists the real ones, and lower power usually draws less. Add the PC's own use if it charges from the same battery. Cold weather shortens the time.</p></div>
  <h2>Electronics</h2>
  <div class="panel"><h2>Ohm's law and power</h2><p>Fill in any two, and leave the others empty.</p><div class="row">${[["ev", "Volts", "13.8"], ["ea", "Amps", "20"], ["er", "Ohms", ""], ["ew", "Watts", ""]].map(([i, l, v]) => `<label style="width:120px">${l}<input id="${i}" inputmode="decimal" value="${v}"></label>`).join("")}</div><p id="o5" style="margin-top:12px" role="status"></p></div>
  <div class="panel"><h2>Wavelength</h2><div class="row"><label style="width:160px">Frequency in MHz<input id="wl" inputmode="decimal" value="146.52"></label></div><p id="o6" style="margin-top:12px"></p></div>
  <div class="panel"><h2>Coils and capacitors</h2><div class="row"><label style="width:160px">Frequency in MHz<input id="xf" inputmode="decimal" value="7.15"></label><label style="width:180px">Coil in microhenries (µH)<input id="xl" inputmode="decimal" value="15"></label><label style="width:190px">Capacitor in picofarads (pF)<input id="xc" inputmode="decimal" value="470"></label></div><div id="o7" style="margin-top:12px"></div></div>
  <div class="panel"><h2>Resistors together</h2><label style="max-width:340px">Ohms, with a space between<input id="rs" value="200 470 220"></label><p id="o8" style="margin-top:12px"></p></div>`;
  const n = s => parseFloat($(s).value);
  $("#br").onchange = () => { [$("#rx").value, $("#tx").value] = $("#br").value.split(" "); };
  const f = () => {
    const a = gridToLatLon($("#a").value), b = gridToLatLon($("#b").value); let s = "Enter two grid squares, such as DM79 or FN31pr.";
    if (a && b) { const p = path(a, b), r = path(b, a); s = `<b>${Math.round(p.km * .621371)} miles (${Math.round(p.km)} km), beam heading ${Math.round(p.deg) % 360}°.</b> Return path ${Math.round(r.deg) % 360}°. Headings are from true north.`; }
    $("#o1").innerHTML = s;
    const la = parseFloat($("#la").value), lo = parseFloat($("#lo").value);
    $("#o2").innerHTML = Math.abs(la) <= 90 && Math.abs(lo) <= 180 ? `<b>${latLonToGrid(la, lo)}</b> (8 characters: ${latLonToGrid(la, lo, 8)})` : "Enter decimal degrees.";
    const w = wire(n("#mhz")), both = v => `<b>${feetInches(v)}</b> (${(v * .3048).toFixed(2)} m)`;
    $("#o3").innerHTML = w ? `<table><tr><td>Half-wave dipole, end to end</td><td>${both(w.half)}</td></tr><tr><td>Each side of the dipole</td><td>${both(w.leg)}</td></tr><tr><td>End-fed half wave</td><td>${both(w.half)}</td></tr><tr><td>Quarter-wave vertical, and each radial</td><td>${both(w.quarter)}</td></tr></table><p class="small dim">Cut the wire a little long, then trim it while you watch the SWR. Height, insulation and nearby objects change the length.</p>` : "Enter a frequency in MHz, such as 7.2 or 146.52.";
    const t = batteryHours(n("#ah"), batteries.find(x => x[0] === $("#bt").value)[2], n("#rx"), n("#tx"), n("#du"));
    if (!t) $("#o4").textContent = "Enter the battery's amp-hours and the radio's amps.";
    else { const m = Math.round(t.hours * 6) * 10, end = new Date(Date.now() + m * 6e4); $("#o4").innerHTML = `<b>About ${[m >= 60 && `${Math.floor(m / 60)} h`, (m % 60 || m < 60) && `${m % 60} min`].filter(Boolean).join(" ")}.</b> ${m < 1440 ? `Starting now with a full battery, until about ${hm(end)}.` : ""} The average draw is ${t.amps.toFixed(1)} A, using ${Math.round(batteries.find(x => x[0] === $("#bt").value)[2] * 100)}% of the battery so it is not harmed.`; }
    const o = ohmsLaw({ v: n("#ev"), a: n("#ea"), r: n("#er"), w: n("#ew") });
    $("#o5").innerHTML = o ? `<b>${withUnit(o.v, "V")}, ${withUnit(o.a, "A")}, ${withUnit(o.r, "Ω")}, ${withUnit(o.w, "W")}.</b>` : "Fill in exactly two of the four.";
    const l = wavelength(n("#wl")), band = bandOf(n("#wl"));
    $("#o6").innerHTML = l ? `<b>${Number(l.toPrecision(4))} m (${feetInches(l / .3048)}).</b> ${band ? `This is in the ${band} ham band.` : "This is outside the US ham bands listed here."}` : "Enter a frequency in MHz.";
    const xf = n("#xf"), xl = n("#xl"), xc = n("#xc"), rows = [xf > 0 && xl > 0 && ["The coil's reactance", withUnit(coilOhms(xf, xl), "Ω")], xf > 0 && xc > 0 && ["The capacitor's reactance", withUnit(capOhms(xf, xc), "Ω")], xl > 0 && xc > 0 && ["They resonate at", `${Number(resonance(xl, xc).toPrecision(4))} MHz`]].filter(Boolean);
    $("#o7").innerHTML = rows.length ? `<table>${rows.map(([a, b]) => `<tr><td>${a}</td><td><b>${b}</b></td></tr>`).join("")}</table>` : "Enter at least two of these.";
    const rs = resistors($("#rs").value);
    $("#o8").innerHTML = rs ? `<b>End to end (series): ${withUnit(rs.series, "Ω")}. Side by side (parallel): ${withUnit(rs.parallel, "Ω")}.</b>` : "Enter two or more values, such as 100 220.";
  };
  page.oninput = e => { if (tab === "tools") f(e); }; f();
}

function setupPage() {
  const s = S.settings;
  page.innerHTML = `<h1>Setup</h1><form id="f" class="panel" style="display:grid;gap:14px;max-width:560px">
  <div class="row"><label style="flex:1">Callsign<input class="up" name="callsign" value="${esc(s.callsign)}" autocomplete="off"></label><label style="flex:2">Your name, for forms<input name="operator" value="${esc(s.operator)}"></label></div>
  <div class="row"><label style="flex:1">Grid square<input name="grid" value="${esc(s.grid)}" placeholder="DM79mr"></label><label style="flex:1">Latitude<input name="lat" value="${s.lat ?? ""}"></label><label style="flex:1">Longitude<input name="lon" value="${s.lon ?? ""}"></label></div>
  <div class="row mid"><button type="button" class="btn" id="geo">Use this PC's location</button><span class="small dim">Needs Windows location turned on, and usually internet.</span></div>
  <div id="gps"></div>
  <label style="max-width:260px">Screen<select name="theme">${[["day", "Day, for sunlight"], ["night", "Night, dark"], ["red", "Red, keeps night vision"]].map(([v, n]) => `<option value="${v}" ${s.theme === v ? "selected" : ""}>${n}</option>`).join("")}</select></label>
  <label class="check"><input type="checkbox" name="sound" ${s.sound ? "checked" : ""}>Beep when it is time to ID</label><p class="small dim" style="margin:-8px 0 0">Leave this off if Windows plays sound through your radio interface. The beep could go out over the air.</p>
  <div class="row mid"><button class="btn main">Save</button><button type="button" class="link" id="guide">Open Getting started</button></div></form>
  <h2>Your data</h2><p>Logs and settings stay on this PC, in <b style="overflow-wrap:anywhere">${esc(S.dataDir)}</b>.</p><button class="btn" id="open">Open the folder</button>
  <p style="margin-top:14px">To run from a USB stick, make a folder named HamFieldData beside the launcher and start it again. Everything is then kept there.</p>
  <h2>What goes over the internet</h2><p>Your location goes to the National Weather Service for the forecast. NOAA, hamqsl.com, the Iowa Environmental Mesonet (radar, for the area you view or save), pota.app, sota.org.uk and a time server are asked for public data. The update check asks SourceForge, GitLab, GitHub and Windows' own package service for version numbers. A callsign you look up goes to callook.info only when your saved FCC list does not have it. New launcher versions come from GitHub. Your logs are never sent.</p>
  <h2>About</h2><p><b>Let's Play Radio.</b> Ham radio made easy. Version ${esc(S.version)}. Free and open source under the GNU General Public License, version 3 or later. It comes with no warranty.</p><button class="link" data-url="https://github.com/ThicBluLin3/ham-field-launcher">Source code</button><details id="credits"><summary>License and credits</summary><pre class="small"></pre></details>`;
  on("[data-url]", "click", e => api("open", { url: e.target.dataset.url })); on("#credits", "toggle", async e => { const p = $("pre", e.target); if (!p.textContent) p.textContent = await (await fetch("credits.txt")).text(); });
  const f = $("#f");
  f.grid.oninput = () => { const p = gridToLatLon(f.grid.value); if (p) { f.lat.value = p.lat.toFixed(4); f.lon.value = p.lon.toFixed(4); } };
  f.lat.oninput = f.lon.oninput = () => { const a = parseFloat(f.lat.value), o = parseFloat(f.lon.value); if (Math.abs(a) <= 90 && Math.abs(o) <= 180) f.grid.value = latLonToGrid(a, o); };
  f.theme.onchange = () => document.documentElement.dataset.theme = f.theme.value;
  on("#geo", "click", () => new Promise((ok, no) => navigator.geolocation.getCurrentPosition(p => { f.lat.value = p.coords.latitude.toFixed(4); f.lon.value = p.coords.longitude.toFixed(4); f.lat.oninput(); toast("Location filled in. Press Save."); ok(); }, () => no(new Error("Windows did not give a location. Type your grid square instead.")), { timeout: 15000 })));
  gpsPanel(f); on("#open", "click", () => api("openfolder", {})); on("#guide", "click", async () => { S.settings = await api("guide", { ...S.settings.guide, hidden: false }); navGuide(); go("start"); });
  f.onsubmit = run(async e => {
    e.preventDefault(); const d = Object.fromEntries(new FormData(f)), num = v => v.trim() === "" ? null : Number(v);
    if (d.grid.trim() && !gridToLatLon(d.grid)) throw new Error("That grid square is not valid. Use 4 or 6 characters, such as DM79 or DM79mr.");
    const lat = num(d.lat), lon = num(d.lon); if (Number.isNaN(lat) || Number.isNaN(lon)) throw new Error("Latitude and longitude must be decimal numbers.");
    const g = d.grid.trim(); S.settings = await api("settings", { ...d, grid: g.slice(0, 2).toUpperCase() + g.slice(2).toLowerCase(), lat, lon, sound: "sound" in d });
    me(); toast("Saved."); delete feed.weather; alertBar(); await load("weather"); redraw("launch"); redraw("weather");
  });
}
// Ports are only listed here, never tried: opening a radio interface's port can
// key the radio.
const radioPort = /CP210|CH34|FTDI|USB Serial Port|Silicon Labs|Icom|Yaesu|Kenwood|SCU|RIGblaster|Bluetooth/i;
async function gpsPanel(f) {
  const ports = await api("gps").catch(() => []), el = $("#gps"); if (!el) return;
  const saved = S.settings.gps?.port ? S.settings.gps : null, same = p => saved && p.port === saved.port && p.name === saved.name;
  const guess = ports.find(same) || ports.find(p => /gps|gnss|u-?blox|globalsat/i.test(p.name));
  el.innerHTML = `<details ${saved ? "open" : ""}><summary>Use a USB GPS</summary><p>A USB GPS gives your location and checks the PC's clock without internet.</p>
  ${ports.length ? `<div class="row"><label style="flex:1">Which one is the GPS?<select id="gport"><option value="">Choose the GPS</option>${ports.map((p, i) => `<option value="${i}" ${p === guess ? "selected" : ""}>${esc(p.name)} (${esc(p.port)})</option>`).join("")}</select></label></div><p id="gwarn" class="Poor" hidden>This looks like a cable or a radio interface. Reading it could make a connected radio transmit. If it is not your GPS, choose another. If you are not sure, turn the radio off first.</p>
  <div class="row mid" style="margin-top:10px"><button type="button" class="btn" id="gread">Read the GPS</button>${saved ? `<button type="button" class="link" id="gforget">Stop using it</button>` : ""}<span id="gsay" class="small dim" role="status"></span></div>`
      : `<p>No GPS was found. Plug it in, then <button type="button" class="link" id="gagain">look again</button>. If Windows already uses it as a location sensor, press "Use this PC's location" instead.</p>`}</details>`;
  const pick = () => ports[$("#gport").value], warn = () => { $("#gwarn").hidden = !pick() || !radioPort.test(pick().name) || same(pick()); };
  if (ports.length) { $("#gport").onchange = warn; warn(); }
  on("#gagain", "click", () => gpsPanel(f), el);
  on("#gforget", "click", async () => { S.settings = await api("gps/forget", {}); await gpsPanel(f); toast("The GPS is no longer used."); }, el);
  on("#gread", "click", async () => {
    if (!pick()) throw new Error("Choose which one is the GPS first.");
    $("#gsay").textContent = "Reading. This can take 30 seconds.";
    try {
      const { fix, gps } = await api("gps", pick()); S.settings.gps = gps; const late = Math.abs(fix.slowBySeconds);
      if (!$("#gsay")) return;
      f.lat.value = fix.lat.toFixed(4); f.lon.value = fix.lon.toFixed(4); f.lat.oninput();
      $("#gsay").textContent = `You are in ${f.grid.value}, from ${fix.satellites} satellites. ${late <= 1 ? "The PC clock is right." : `The PC clock is ${late < 100 ? late.toFixed(1) : Math.round(late)} seconds ${fix.slowBySeconds > 0 ? "slow" : "fast"}.`}`;
      toast("Location filled in. Press Save.");
    } catch (e) { if ($("#gsay")) $("#gsay").textContent = ""; throw e; }
  }, el);
}

function saveText(text, name, type) {
  const a = document.createElement("a"); a.href = URL.createObjectURL(new Blob([text], { type })); a.download = name; a.click(); setTimeout(() => URL.revokeObjectURL(a.href), 1e4);
}
async function helpPage() {
  page.innerHTML = `<h1>Get help</h1><h2>Try these first</h2><dl class="fix">
  <dt>A program does not install</dt><dd>Check the internet connection, close the program if it is open, and try again. If Windows asks for permission, press Yes. You can also use the program's own download page.</dd>
  <dt>A program is installed, but not shown</dt><dd>On the Launch page, press Search this PC again.</dd>
  <dt>The radio does not work with a program</dt><dd><button class="link" data-go="rig">Open Radio setup</button> and check each step for your radio.</dd></dl>
  <h2>Make a report</h2><p>If that did not help, send this report to whoever helps you with the launcher. It lists the versions, the programs that were found, and recent problems.</p>
  <p><b>Nothing is sent by itself.</b> Your callsign, name, location, contacts and channels are left out. Read it through before you share it, and delete anything you want to keep private.</p>
  <label>What were you trying to do, and what happened?<textarea id="what" rows="3"></textarea></label>
  <label style="margin-top:12px">The report<textarea id="report" rows="16" spellcheck="false" style="font-family:monospace;font-size:13px">Making the report</textarea></label>
  <div class="row mid" style="margin-top:12px"><button class="btn main" id="copy">Copy it all</button><button class="btn" id="save">Save as a file</button><button class="link" data-url="https://github.com/ThicBluLin3/ham-field-launcher/issues">Post it on GitHub</button></div><p class="small dim">Posts on GitHub are public, and need a free account.</p>`;
  const all = () => `What happened:\n${$("#what").value.trim() || "(not filled in)"}\n\n${$("#report").value}`;
  on("[data-go]", "click", e => go(e.target.dataset.go)); on("[data-url]", "click", e => api("open", { url: e.target.dataset.url }));
  on("#copy", "click", async () => { await navigator.clipboard.writeText(all()); toast("Copied. Paste it into an email or message."); });
  on("#save", "click", () => { saveText(all().replace(/\r?\n/g, "\r\n"), `launcher-report-${new Date().toISOString().slice(0, 10)}.txt`, "text/plain"); toast("Saved in your Downloads folder."); });
  const t = await api("help").catch(e => "The report could not be made: " + e.message), el = $("#report"); if (el) el.value = t;
}

function me() {
  const s = S.settings; document.documentElement.dataset.theme = s.theme || "day";
  $("#call").textContent = s.callsign || ""; $("#where").textContent = s.grid || "No location set";
}

// ---- start --------------------------------------------------------------
const every = (min, f) => setInterval(f, min * 6e4);
const conditions = async () => { await Promise.all([load("weather"), load("bands"), load("space")]); for (const t of ["launch", "weather", "bands", "offline"]) if (!dlg.open) redraw(t); };
try {
  S = await api("state"); me(); tick(); programs = await api("programs"); navGuide(); go(S.settings.callsign ? "launch" : "start");
  loadUpdates(); loadSelf(); setTimeout(loadPrograms, 6000); setTimeout(loadPrograms, 25000); // pick up what the search of the drives finds
  checkClock(); conditions();
  setInterval(() => api("ping", {}).catch(() => { }), 20000);
  every(10, conditions); every(30, checkClock); every(1, () => tab === "spots" && refreshSpots());
  addEventListener("focus", () => { if (!dlg.open) loadPrograms(); }); addEventListener("online", () => { conditions(); checkClock(); });
} catch (e) { page.textContent = e.message; }
