// The phone version: the ICS forms, with channels and checklists in radio.js,
// POTA spots and contacts in field.js, calculators in tools.js, and callsigns in calls.js. What is on each form, its PDF and its
// text come from forms.js, which is the same file the PC program uses.
// Everything typed stays in this browser until the user sends it.
// The iPhone and iPad app shows these same pages. There, window.lprNative does
// what a web page can't (see iphone-ipad-app/App/native.js). Elsewhere it is not set.
import { kinds, formNo, blank, rows, stamp, when, textOf, pdfOf, fileName, subject, fromChannel } from "./forms.js";
import { radioPages } from "./radio.js";
import { fieldPages } from "./field.js";
import { toolPages } from "./tools.js";
import { callPages } from "./calls.js";

const native = window.lprNative;
const $ = (s, e = document) => e.querySelector(s), page = $("#page"), dlg = $("#dlg");
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => `&#${c.charCodeAt(0)};`);
const on = (s, type, fn, e = page) => e.querySelectorAll(s).forEach(n => n.addEventListener(type, fn));
const order = ["213", "214", "205", "205A", "211", "309"];
const some = (n, one) => `${n} ${one}${n === 1 ? "" : "s"}`;
const aOne = s => (/^[aeiou]/.test(s) ? "an " : "a ") + s;
let toasting;
function toast(s) { const t = $("#toast"); t.textContent = s; t.hidePopover?.(); t.showPopover?.(); t.classList.add("on"); clearTimeout(toasting); toasting = setTimeout(() => t.classList.remove("on"), 4500); }

// ---- what is kept on the phone -------------------------------------------
// Each form has its own entry, so two open windows do not undo each other.
const K = "ics.form.", KD = "ics.details";
const read = k => { try { return JSON.parse(localStorage.getItem(k)); } catch { return null; } };
function load() {
  const out = [];
  try { for (let i = 0; i < localStorage.length; i++) { const k = localStorage.key(i), f = k.startsWith(K) && read(k); if (f && f.id && kinds[f.kind] && f.data) out.push(f); } } catch { }
  return out;
}
let forms = load(), details = read(KD) || {}, asked = false;
function put(k, v) {
  try { localStorage.setItem(k, JSON.stringify(v)); } catch { toast("Not saved. This browser is not letting the page keep anything, or the phone is full."); return false; }
  if (!asked) { asked = true; navigator.storage?.persist?.().catch(() => { }); } // ask the browser not to clear it
  return true;
}
function save(f) { f.changed = new Date().toISOString(); return put(K + f.id, f); }
const find = id => forms.find(f => f.id === id), waiting = () => forms.filter(f => f.state === "unsent");

// ---- moving about ----------------------------------------------------------
// The address after # says what is open, so the phone's own Back works.
const here = () => location.hash.slice(1);
let deep = false; // whether Back stays inside the forms
function go(to, instead) { if (instead) { history.replaceState(null, "", "#" + to); draw(); } else { deep = true; location.hash = to; } }
const back = () => { if (deep) history.back(); else go("", true); };
addEventListener("hashchange", () => { if (dlg.open) dlg.close(); draw(); });
function draw() {
  const at = here(), f = at.startsWith("form/") && find(at.slice(5));
  if (f) editor(f); else if (at === "details") aboutYou(); else if (!radio.draw(at) && !ground.draw(at) && !tools.draw(at) && !calls.draw(at) && !more?.draw(at)) home();
  native?.at(at);
  scrollTo(0, 0); page.focus({ preventScroll: true });
}
function top(title, sub, isHome) {
  $("#top").innerHTML = `${isHome ? `<img src="../icon.svg" alt="" width="36" height="36">` : `<button class="back" aria-label="Back"><svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.500" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M15 4 7 12l8 8"/></svg></button>`}<h1>${esc(title)}${isHome ? "<small>Less setup. More CQ.™</small>" : ""}<small id="sub">${esc(sub)}</small></h1><span id="utc"></span>`;
  on(".back", "click", back, $("#top")); tick();
}
const tick = () => { const u = $("#utc"); if (u) u.textContent = new Date().toISOString().slice(11, 16) + " UTC"; };
setInterval(tick, 1000);

// ---- fields ----------------------------------------------------------------
function control(attrs, v, o = {}) {
  const hint = o.hint ? `placeholder="${esc(o.hint)}"` : "";
  if (o.t === "long") return `<textarea ${attrs} class="${o.rows > 5 ? "tall" : ""}" ${hint}>${esc(v)}</textarea>`;
  if (o.t === "pick") return `<select ${attrs}>${o.from.map(([k, n]) => `<option value="${esc(k)}" ${k === (v || "") ? "selected" : ""}>${esc(n || "Choose")}</option>`).join("")}</select>`;
  return `<input ${attrs} value="${esc(v)}" ${o.t === "when" ? `type="datetime-local"` : `maxlength="${o.max || 300}"`} ${o.more || ""} ${hint} autocomplete="${o.auto || "off"}">`;
}
const field = (d, [key, label, o = {}]) => `<label class="${o.t === "long" || o.w === "full" ? "full" : ""}">${esc(label)}${control(`name="${key}"`, d[key], o)}</label>`;
const fields = (d, list) => `<div class="two">${list.map(x => field(d, x)).join("")}</div>`;

// ---- the first screen ------------------------------------------------------
const stateOf = f => f.state === "sent" ? `<span class="Good">Sent ${esc(when(stamp(new Date(f.sent), f.data.utc)))}</span>` : f.state === "unsent" ? `<span class="Fair">Waiting to be sent</span>` : `<span>Not sent. Changed ${esc(when(stamp(new Date(f.changed), f.data.utc)))}</span>`;
const use = k => k === "309" ? "Log the messages on a net, with their times." : kinds[k].use; // the phone has no separate net log
const heading = f => `${formNo(f.kind)} ${kinds[f.kind].name.toLowerCase()}`;
function home() {
  top("Let's Play Radio™", "Ham radio made easy", true);
  const un = waiting(), known = details.name || details.call || details.inc, list = [...forms].sort((a, b) => b.changed.localeCompare(a.changed));
  page.innerHTML = `${un.length ? `<section class="alert"><b>${some(un.length, "form")} waiting to be sent.</b> ${navigator.onLine ? "Your phone looks to be online." : "Your phone is offline. Winlink and fldigi still work by radio."}<div class="row">${un.map(f => `<button class="btn" data-send="${esc(f.id)}">Send ${formNo(f.kind)}</button>`).join("")}</div></section>` : ""}
  <div id="install"></div>
  <ul class="items"><li><button class="item" id="details"><b>${known ? esc([details.inc, details.call || details.name].filter(Boolean).join(", ")) : "Your details and this activation"}</b><span>${known ? "Every new form starts with these details. Change them here." : "Fill this in once, and every new form starts with it."}</span></button></li></ul>
  <div class="tiles">${ground.tiles()}${radio.tiles()}${calls.tiles()}${tools.tiles()}${more ? more.tiles() : ""}</div>
  ${list.length ? `<h2>Your forms</h2><ul class="items">${list.map(f => `<li><button class="item" data-f="${esc(f.id)}"><b>${esc(heading(f))}</b><span>${esc([f.data.inc, kinds[f.kind].about(f.data)].filter(Boolean).join(", "))}</span>${stateOf(f)}</button></li>`).join("")}</ul>` : ""}
  <h2>Start a form</h2><ul class="items">${order.map(k => `<li><button class="item" data-new="${k}"><b>${formNo(k)} ${esc(kinds[k].name.toLowerCase())}</b><span>${esc(use(k))}</span></button></li>`).join("")}</ul>
  <p class="small dim" id="ready"></p>
  <p class="small dim">${native ? "Your forms, contacts and lists are kept in this app on this phone. Deleting the app removes them, so send or save what matters." : "Your forms, contacts and lists are kept in this browser on this phone, and nowhere else. Clearing the browser's data removes them, so send or save what matters."}</p>
  <p class="small dim">The layouts follow FEMA's forms, and the usual ARES and RACES layout for the ICS-309. Check whether your agency requires its own.</p>${native ? native.about : ""}`;
  on("#details", "click", () => go("details")); on("[data-go]", "click", e => go(e.currentTarget.dataset.go));
  on("[data-f]", "click", e => go("form/" + e.currentTarget.dataset.f));
  on("[data-new]", "click", e => start(e.currentTarget.dataset.new));
  on("[data-send]", "click", e => send(find(e.currentTarget.dataset.send)));
  install(); ready();
}
function start(kind) {
  const d = details, now = new Date();
  add({ kind, data: blank(kind, { ...d, utc: d.utc === "1" }, now), to: d.email || "" }, now);
}
function add(f, now = new Date()) {
  Object.assign(f, { id: crypto.randomUUID(), state: "draft", made: now.toISOString(), sent: "" });
  if (save(f)) { forms.push(f); go("form/" + f.id, here() !== ""); }
}

// ---- adding it to the Home Screen --------------------------------------------
const installed = () => matchMedia("(display-mode: standalone)").matches || navigator.standalone === true;
const apple = /iPhone|iPad|iPod/.test(navigator.userAgent) || (navigator.platform === "MacIntel" && navigator.maxTouchPoints > 1);
let offer = null;
addEventListener("beforeinstallprompt", e => { e.preventDefault(); offer = e; install(); });
addEventListener("appinstalled", () => { offer = null; install(); });
function install() {
  const n = $("#install"); if (!n) return;
  n.innerHTML = native || installed() || !(apple || offer) ? "" : `<section class="panel"><p><b>Add this to your Home Screen ${forms.length ? "" : "first"}</b></p>${apple
    ? `<p>In Safari, tap Share, then Add to Home Screen. On newer iPhones, Share is behind the three dots, and "Open as Web App" should be on.</p><p>Then use it from the Home Screen. An iPhone may erase what you type in Safari after a week without a visit, and what you start in Safari does not move across.</p>`
    : `<p>It opens like any other app, and works with no signal.</p><button class="btn main" id="add">Add it</button>`}</section>`;
  on("#add", "click", async () => { const o = offer; offer = null; await o.prompt(); install(); }, n);
}
let kept = false;
function ready() { const n = $("#ready"); if (n) n.textContent = native ? "Forms, contacts, channels, checklists and calculators work with no signal." : kept ? "Ready to use with no signal." : "serviceWorker" in navigator ? "Not ready to use with no signal yet. Keep this open for a moment while you are online." : "This browser can't open the forms with no signal."; }
if (!native && "serviceWorker" in navigator) {
  navigator.serviceWorker.register("sw.js").catch(() => { });
  // A newer version has arrived. Show it now if nothing is open, or next time.
  if (navigator.serviceWorker.controller) navigator.serviceWorker.addEventListener("controllerchange", () => { if (!here() && !dlg.open) location.reload(); }, { once: true });
  navigator.serviceWorker.ready.then(({ active }) => {
    const yes = () => { if (active.state === "activated") { kept = true; ready(); } };
    active.addEventListener("statechange", yes); yes();
  });
}

// ---- your details ------------------------------------------------------------
function aboutYou() {
  top("Your details", "New forms start with these");
  page.innerHTML = `<form><fieldset class="panel"><legend>This activation</legend>${fields(details, [["inc", "Incident name"], ["incNo", "Incident number, if any"], ["from", "Operational period from", { t: "when" }], ["to", "Operational period to", { t: "when" }], ["net", "Net name or tactical call"], ["email", "Email forms to", { more: `type="email" multiple`, hint: "eoc@example.org" }], ["utc", "Times on forms", { t: "pick", from: [["", "Local time"], ["1", "UTC"]] }]])}</fieldset>
  <fieldset class="panel"><legend>You</legend>${fields(details, [["name", "Name", { auto: "name" }], ["call", "Callsign", { more: `autocapitalize="characters" autocorrect="off" spellcheck="false"` }], ["pos", "ICS position", { hint: "Radio Operator" }], ["agency", "Agency or unit", { hint: "County RACES" }]])}</fieldset>
  <button class="btn main wide">Done</button></form><p class="small dim" id="note">Saved as you type. Forms you already started keep what they have.</p>`;
  const form = $("form", page);
  form.oninput = () => { details = { ...details, ...Object.fromEntries(new FormData(form)) }; details.call = details.call.trim().toUpperCase(); put(KD, details); };
  form.noValidate = true; form.onsubmit = e => { e.preventDefault(); back(); };
}

// ---- the editor --------------------------------------------------------------
const said = f => f.state === "sent" ? "Sent" : f.state === "unsent" ? "Saved, waiting to be sent" : "Saved on this phone";
// touched saves a change. A form that was sent has to be sent again.
function touched(f) { if (f.state === "sent") f.state = "draft"; const ok = save(f), n = $("#sub"); if (n && here() === "form/" + f.id) n.textContent = ok ? said(f) : "Not saved"; }

function editor(f) {
  const k = kinds[f.kind], d = f.data;
  top(`${formNo(f.kind)} ${k.name.toLowerCase()}`, said(f));
  const group = g => g.fold ? `<details class="panel" ${g.fields.some(x => d[x[0]]) ? "open" : ""}><summary>${esc(g.title)}</summary>${fields(d, g.fields)}</details>`
    : `<fieldset class="panel">${g.title && g.title !== g.fields[0][1] ? `<legend>${esc(g.title)}</legend>` : ""}${fields(d, g.fields)}</fieldset>`;
  page.innerHTML = `${k.groups.map(group).join("")}${k.tables.map((t, i) => `<section data-table="${i}"></section>`).join("")}${[...(k.after || []), ...(k.last ? [k.last] : [])].map(group).join("")}
  <div class="bar"><button class="btn main" id="send">Send</button><button class="btn" id="pdf">See PDF</button><button class="btn" id="more">More</button></div>`;
  on("[name]", "input", e => { if (e.target.closest("section")) return; d[e.target.name] = e.target.value; touched(f); });
  k.tables.forEach((t, i) => table(f, t, $(`[data-table="${i}"]`)));
  on("#send", "click", () => send(f));
  on("#pdf", "click", () => keep(f));
  on("#more", "click", () => {
    sheet(`<h2>${esc(heading(f))}</h2><div class="way"><button class="btn wide" id="copy">Make a copy</button><p class="small dim">Good for the next operational period. The copy's signatures are empty.</p></div><div class="way"><button class="btn bad wide" id="del">Delete this form</button></div><button class="btn wide" data-close>Close</button>`);
    on("#copy", "click", () => { dlg.close(); const data = structuredClone(d); for (const x of ["okSig", "bySig", "reSig"]) if (data[x]) data[x] = ""; add({ kind: f.kind, data, to: f.to }); toast("This is the copy."); }, dlg);
    on("#del", "click", () => {
      sheet(`<h2>Delete this form?</h2><p>It will be removed from this phone. Emails and PDFs you already sent or saved are not touched.</p><div class="row"><button class="btn" data-close>Keep it</button><button class="btn bad" id="yes">Delete</button></div>`);
      on("#yes", "click", () => { localStorage.removeItem(K + f.id); forms = forms.filter(x => x !== f); dlg.close(); back(); }, dlg);
    }, dlg);
  });
}

// table lists the lines of a form as cards, because a wide table does not fit.
const log = t => t.key === "log", whens = t => t.cols.filter(c => c[2]?.t === "when").map(c => c[0]);
const lead = { log: ["what", "msg"], people: ["name", "how"], ch: ["name", "fn"] };
function table(f, t, box) {
  const list = f.data[t.key] ||= [], quick = f.kind === "214" && log(t);
  const card = (r, i) => {
    const main = lead[t.key].find(c => r[c]) || "", w = whens(t).map(c => when(r[c])).filter(Boolean).join(", ");
    const rest = t.cols.filter(([key, , o]) => key !== main && o?.t !== "when" && r[key]);
    const more = f.kind === "309" ? [r.from && `From ${r.from}${r.fromNo ? " #" + r.fromNo : ""}`, r.to && `to ${r.to}${r.toNo ? " #" + r.toNo : ""}`].filter(Boolean).join(" ") + (main ? "" : " (no message yet)") : rest.map(([key, label]) => ["ch", "people"].includes(t.key) && t.ask ? `${label}: ${r[key]}` : r[key]).join("\n");
    return `<li><button class="item" data-i="${i}"><b>${esc(main ? r[main] : w || "Empty line")}</b><span>${esc([main && w, more].filter(Boolean).join("\n"))}</span></button></li>`;
  };
  const cards = list.map(card); if (log(t)) cards.reverse();
  box.innerHTML = `<h2>${esc(t.title)}</h2>${quick ? `<form class="quick"><label>What just happened?<input name="note" autocomplete="off" maxlength="1000" enterkeyhint="done"></label><button class="btn main">Add</button></form>` : ""}
  ${log(t) && (quick || list.length > 1) ? `<p class="small dim">${[quick && "The time is added for you.", list.length > 1 && "Newest first here, oldest first on the form."].filter(Boolean).join(" ")}</p>` : ""}
  ${cards.length ? `<ul class="items">${cards.join("")}</ul>` : ""}${quick ? "" : `<p><button class="btn wide" data-add>Add ${esc(aOne(t.one))}</button></p>`}${t.key === "ch" ? `<p><button class="btn wide" data-mine>${radio.any() ? "Add from your channels" : "Save your channels first"}</button></p>` : ""}`;
  on("[data-mine]", "click", () => radio.any() ? radio.pick(c => list.some(r => r.name === c.name), l => { list.push(...l.map(c => ({ mode: "", ...fromChannel(c) }))); touched(f); table(f, t, box); toast(`Added ${some(l.length, "channel")}.`); }) : go("channels"), box);
  on("[data-i]", "click", e => line(f, t, list[e.currentTarget.dataset.i], box), box);
  on("[data-add]", "click", () => fresh(f, t, box), box);
  on("form", "submit", e => { e.preventDefault(); const what = e.target.note.value.trim(); if (!what) return; list.push({ when: stamp(new Date(), f.data.utc), what }); touched(f); table(f, t, box); $("[name=note]", box).focus(); }, box);
}
function fresh(f, t, box) {
  const r = Object.fromEntries(whens(t).map(c => [c, stamp(new Date(), f.data.utc)]));
  f.data[t.key].push(r); line(f, t, r, box, true);
}
// line edits one line. It is saved as it is typed, because a phone can close
// the page at any moment while another app is open.
function line(f, t, r, box, isNew) {
  const L = f.data[t.key], before = JSON.stringify(r);
  const first = t.ask ? t.show : t.cols.map(c => c[0]), main = first.map(s => t.cols.find(c => c[0] === s)), others = t.cols.filter(c => !first.includes(c[0]));
  const long = c => ["what", "msg", "how"].includes(c[0]) ? [c[0], c[1], { ...c[2], t: "long", rows: 3 }] : [c[0], c[1], { max: 1000, ...c[2] }];
  sheet(`<h2 ${isNew ? "" : `tabindex="-1" autofocus`}>${isNew ? "Add " + aOne(t.one) : "Change this " + t.one}</h2><form>${fields(r, main.map(long))}${others.length ? `<details class="panel" ${others.some(c => r[c[0]]) ? "open" : ""}><summary>More boxes on the form</summary>${fields(r, others.map(long))}</details>` : ""}
  <div class="row"><button type="button" class="btn bad" id="rm">Remove</button>${isNew ? `<button class="btn" value="next">Save, add another</button>` : ""}<button class="btn main" value="done">Done</button></div></form>`, () => {
    // A line with nothing but its time was not wanted.
    if (!t.cols.some(([key, , o]) => o?.t !== "when" && String(r[key] ?? "").trim()) && L.includes(r)) L.splice(L.indexOf(r), 1);
    if (JSON.stringify(r) !== before || isNew || !L.includes(r)) touched(f); table(f, t, box);
  });
  const form = $("form", dlg);
  form.oninput = e => { if (e.target.name) { r[e.target.name] = e.target.value; touched(f); } };
  form.onsubmit = e => { e.preventDefault(); const next = e.submitter?.value === "next"; dlg.close(); if (next) fresh(f, t, box); };
  on("#rm", "click", () => { if (L.includes(r)) L.splice(L.indexOf(r), 1); dlg.close(); }, dlg);
}

// ---- the panel that slides over the page ----------------------------------------
let after = null;
function shut() { const fn = after; after = null; fn?.(); }
function sheet(html, onClose) {
  shut(); $("#toast").classList.remove("on"); dlg.innerHTML = html; after = onClose || null;
  if (!dlg.open) dlg.showModal(); dlg.scrollTop = 0;
  on("[data-close]", "click", () => dlg.close(), dlg);
}
// close() reports a moment later, so what follows it must not wait for that.
const close = dlg.close.bind(dlg);
dlg.close = () => { close(); shut(); };
dlg.addEventListener("close", () => { if (!dlg.open) shut(); });

// ---- PDF and email ----------------------------------------------------------------
const fileOf = f => new File([pdfOf(f)], fileName(f) + ".pdf", { type: "application/pdf" });
const keep = f => native ? native.show(fileOf(f)) : download(fileOf(f));
function download(file) {
  const a = document.createElement("a"), url = URL.createObjectURL(file);
  a.href = url; a.download = file.name; document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(url), 60000);
}
const people = s => s.split(/[,;\s]+/).filter(Boolean);
const mailto = (to, title, text) => `mailto:${people(to).map(a => encodeURIComponent(a).replace(/%40/g, "@")).join(",")}?subject=${encodeURIComponent(title)}&body=${encodeURIComponent(text.replace(/\n/g, "\r\n"))}`;

function send(f) {
  let file; try { file = fileOf(f); } catch (e) { return toast(e.message); }
  const share = !!native || !!navigator.canShare?.({ files: [file] }), up = navigator.onLine, fits = mailto("", subject(f), textOf(f)).length < 12000;
  sheet(`<h2 tabindex="-1" autofocus>Send ${formNo(f.kind)}</h2><form>
  <label>To<input name="to" type="email" multiple value="${esc(f.to || details.email)}" placeholder="eoc@example.org" autocomplete="email"></label>
  <label>Subject<input name="title" value="${esc(subject(f))}" maxlength="150"></label>
  <p class="warnline"><b>Ordinary email is not private.</b> Leave out patient names, medical details and anything else that must stay private.</p>
  ${up ? "" : `<p class="warnline"><b>Your phone is offline.</b> Keep the form to send later, or send it by radio.</p>`}
  <div class="way"><button class="btn wide ${up ? "main" : ""}" value="${share ? "share" : "save"}">${share ? "Send the PDF" : "Save the PDF, then open email"}</button><p class="small dim">${native?.mails ? "Opens an email with the address filled in and the PDF attached." : share ? "Choose your mail app from the list. The address is copied, so you can paste it into To." : "This browser can't attach the PDF for you. Add it to the email from your downloads."}</p></div>
  ${fits ? `<div class="way"><button class="btn wide" value="text">Send as text, no PDF</button><p class="small dim">Opens your mail app with everything filled in, and the form typed out in the email.</p></div>` : `<p class="small dim">This form is too long to send as text, so send the PDF.</p>`}
  <div class="way"><button class="btn wide ${up ? "" : "main"}" value="later">Send later</button><p class="small dim">It waits at the top of the first screen. It does not go by itself.</p></div>
  <button type="button" class="btn wide" data-close>Cancel</button></form>`);
  const form = $("form", dlg); form.noValidate = true;
  const mark = state => { f.to = form.to.value.trim(); f.state = state; if (state === "sent") f.sent = new Date().toISOString(); save(f); if (here() === "form/" + f.id) $("#sub").textContent = said(f); else draw(); };
  // Until the user says it went, it stays on the list: a web page can't tell.
  const went = note => {
    mark("unsent");
    sheet(`<h2>Did ${formNo(f.kind)} go?</h2>${note ? `<p>${note}</p>` : ""}<p>Once you have pressed Send in your mail app, mark it as sent.</p><div class="row"><button class="btn" data-close>Not yet</button><button class="btn main" id="yes">Yes, it is sent</button></div>`);
    on("#yes", "click", () => { mark("sent"); dlg.close(); toast("Marked as sent."); }, dlg);
  };
  form.onsubmit = async e => {
    e.preventDefault(); const way = e.submitter?.value, to = form.to.value.trim(), title = form.title.value.trim();
    if (way === "later") { mark("unsent"); dlg.close(); return toast("Waiting to be sent."); }
    if (native?.mails) { // Apple's Mail says whether it went, so there is no need to ask
      const did = await native.mail({ to: people(to), subject: title, text: way === "text" ? textOf(f) : `${title}\n\nThe form is attached as a PDF.\n`, file: way === "share" ? file : null });
      if (did === "sent") { mark("sent"); dlg.close(); return toast("Handed to Mail. With no signal, it waits in Mail's Outbox."); }
      if (did === "saved") { mark("unsent"); dlg.close(); return toast("Saved as a draft in Mail. It is not sent yet."); }
      return did === "failed" ? toast("Mail could not take the message. Try again.") : undefined;
    }
    if (way === "share") { // straight away, because the phone allows it only right after a touch
      if (to) navigator.clipboard?.writeText(people(to).join(", ")).catch(() => { });
      try { await (native ? native.share(file) : navigator.share({ files: [file], title })); } catch (x) { if (x.name !== "AbortError") toast("The phone could not share the PDF. Try sending it as text, or use See PDF."); return; }
      return went("");
    }
    if (way === "save") keep(f);
    location.href = mailto(to, title, way === "text" ? textOf(f) : `${title}\n\nThe form is attached as a PDF.\n`);
    went(way === "save" ? "Attach the PDF from your downloads before you send the email." : "");
  };
}

// ---- keeping up ---------------------------------------------------------------------
addEventListener("online", () => { const n = waiting().length; if (n) toast(`You look to be back online, with ${some(n, "form")} waiting to be sent.`); if (!here() && !dlg.open) home(); });
addEventListener("offline", () => { if (!here() && !dlg.open) home(); });
const radio = radioPages({ $, esc, on, page, dlg, sheet, toast, go, back, top, read, put, some });
const ground = fieldPages({
  $, esc, on, page, dlg, sheet, toast, go, back, top, read, put, some, here,
  details: change => { if (!change) return details; const next = { ...details, ...change }; if (!put(KD, next)) return false; return details = next; },
  share: native ? { can: () => true, send: native.share, save: native.save } : { can: file => !!navigator.canShare?.({ files: [file] }), send: file => navigator.share({ files: [file], title: file.name }), save: download },
});
const tools = toolPages({ $, esc, on, page, go, top, read, put, here, place: ground.place, locate: ground.locate });
const calls = callPages({ $, esc, on, page, toast, top, read, put, here, logIt: ground.start });
const more = native?.pages({ $, esc, on, page, dlg, sheet, toast, go, top, here, some, place: ground.place, locate: ground.locate, away: ground.away, activate: ground.activate });
if (native) {
  native.failed = () => toast("Not saved. The phone may be full.");
  native.open = to => { if (dlg.open) dlg.close(); deep = false; go(to, true); }; // a tab at the bottom was tapped
}
addEventListener("storage", e => { // changed in another window
  if (e.key && !e.key.startsWith("ics.")) return;
  forms = load(); details = read(KD) || {}; radio.load(); ground.load(); tools.load(); calls.load(); if (!dlg.open) draw();
});
draw();
