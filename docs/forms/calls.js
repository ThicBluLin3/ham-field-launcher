// The callsign lookup of the phone version. The lists are made each week from
// the FCC's public files (see .github/workflows/callsigns.yml), in parts small
// enough to fetch one at a time, or all at once to keep on the phone.
const LISTS = "https://raw.githubusercontent.com/ThicBluLin3/ham-field-launcher/callsign-lists/";
const kinds = { ham: "Amateur", gmrs: "GMRS" }, classes = { E: "Extra", A: "Advanced", G: "General", T: "Technician", P: "Technician Plus", N: "Novice" };
const most = 25;

// tidy gives the callsign in W1AW/4 or VE3/W1AW, or null when it can't be one.
export function tidy(s) {
  const q = String(s || "").toUpperCase().replace(/\s+/g, "").split("/").reduce((a, b) => b.length > a.length ? b : a, "");
  return /^[A-Z0-9]{3,10}$/.test(q) ? q : null;
}
// looks says what a callsign looks like: ham, gmrs, part of one, or abroad.
export const looks = q => /^(A[A-L]|[KNW][A-Z]?)[0-9][A-Z]{1,3}$/.test(q) ? "ham" : /^[A-Z]{3}[0-9]{4}$|^[A-Z]{4}[0-9]{3}$/.test(q) ? "gmrs" : /^([AKNW]|[A-Z0-9]*[0-9]$)/.test(q) ? "part" : "abroad";

function license(line, kind) {
  const v = line.split("\t"), day = s => s.length === 8 ? `${s.slice(0, 4)}-${s.slice(4, 6)}-${s.slice(6)}` : "";
  if (v.length !== 11) return null;
  const l = { call: v[0], kind, granted: day(v[2]), expires: day(v[3]), class: classes[v[4]] || "", name: v[5], place: [v[6], [v[7], v[8]].filter(Boolean).join(" ")].filter(Boolean).join(", "), trustee: v[9], page: "https://wireless2.fcc.gov/UlsApp/UlsSearch/license.jsp?licKey=" + encodeURIComponent(v[10]) };
  l.active = v[1] === "A" && l.expires >= new Date().toISOString().slice(0, 10);
  return l;
}
const unzip = blob => new Response(blob.stream().pipeThrough(new DecompressionStream("gzip"))).text();

// search finds the callsigns that start with q. part(i) gives the text of one
// part of the list, and l.first is the first callsign in each.
export async function search(l, kind, q, part) {
  let i = 0; while (i + 1 < l.first.length && l.first[i + 1] <= q) i++;
  const out = [];
  for (; i < l.first.length && (l.first[i] <= q || l.first[i].startsWith(q)); i++)
    for (const line of (await part(i)).split("\n")) if (line.startsWith(q)) { const x = license(line, kind); if (x) out.push(x); if (out.length > most) return out; }
  return out;
}

const KC = "ics.calls", STORE = "callsign-lists";
const good = l => l && Array.isArray(l.first) && Array.isArray(l.sizes) && l.first.length === l.sizes.length && /^[\w-]+$/.test(l.dir) && l.date;
// app gives the helpers of app.js. logIt(call) starts a contact.
export function callPages(app) {
  const { $, esc, on, page, toast, top, read, put, here, logIt } = app;
  let saved, newest = null, newestAt = 0, asked = "", answer = null, busy = null, problem = "";
  function load() { const v = read(KC) || {}; saved = {}; for (const k in kinds) if (good(v[k])) saved[k] = v[k]; }
  load();
  const able = "caches" in window && "DecompressionStream" in window;
  const link = (url, text) => `<a href="${esc(url)}" target="_blank" rel="noopener noreferrer">${text}</a>`;
  const long = s => s ? new Date(s + "T12:00").toLocaleDateString("en-US", { year: "numeric", month: "long", day: "numeric" }) : "Not listed";
  const mb = n => `${Math.max(1, Math.round(n / 1e6))} MB`, total = l => l.sizes.reduce((a, b) => a + b, 0);

  async function get(what, signal) {
    const r = await fetch(LISTS + what, { signal: signal || AbortSignal.timeout(20000), credentials: "omit", referrerPolicy: "no-referrer" });
    if (!r.ok) throw new Error(r.status); return r;
  }
  async function online() {
    if (newest && Date.now() - newestAt < 36e5) return newest;
    const v = await (await get("lists.json")).json(), out = {}; for (const k in kinds) if (good(v[k])) out[k] = v[k];
    newestAt = Date.now(); return newest = out;
  }
  // A saved list is one file in the browser's store, with its parts in a row.
  const slot = l => new URL("saved/" + l.dir, globalThis.lprNative ? "https://letsplayradio.com/forms/" : location.href.split("#")[0]).href;
  async function fromPhone(l) {
    const r = await (await caches.open(STORE)).match(slot(l)); if (!r) throw new Error("gone");
    const b = await r.blob(), at = []; l.sizes.reduce((a, n, i) => (at[i] = a, a + n), 0);
    return i => unzip(b.slice(at[i], at[i] + l.sizes[i]));
  }
  const fromWeb = l => async i => unzip(await (await get(`${l.dir}/${i}.gz`)).blob());
  function forget(k) { const v = { ...saved }; delete v[k]; saved = v; put(KC, v); }

  async function find(q) {
    const a = { q, kind: looks(q), found: [], exact: false, more: false, failed: false, from: {} };
    const add = (l, k, list, where) => { a.found = [...a.found.filter(x => x.kind !== k), ...list]; a.from[k] = { date: l.date, where }; };
    for (const k in saved) try { add(saved[k], k, await search(saved[k], k, q, await fromPhone(saved[k])), "saved on this phone"); } catch { forget(k); }
    const exact = () => a.found.find(x => x.call === q);
    if (!exact()) { // not saved, or newer than what is
      try { const n = await online(); for (const k in n) if (!saved[k] || saved[k].date < n[k].date) add(n[k], k, await search(n[k], k, q, fromWeb(n[k])), "online"); }
      catch { newest = null; a.failed = Object.keys(saved).length < 2; }
    }
    const x = exact(); if (x) { a.found = [x]; a.exact = true; }
    if (a.found.length > most) { a.found.length = most; a.more = true; }
    return a;
  }

  function draw(at) {
    if (at !== "calls") return false;
    top("Callsign lookup", "US amateur and GMRS");
    page.innerHTML = `<form class="quick" id="ask"><label>Callsign, or the start of one<input name="q" value="${esc(asked)}" maxlength="16" autocapitalize="characters" autocorrect="off" spellcheck="false" autocomplete="off" enterkeyhint="search"></label><button class="btn main">Look up</button></form>
    <div id="found" role="status"></div><h2>Lists for no signal</h2><div id="lists"></div>
    <p class="small dim">US licenses only. The lists come from the FCC and are updated every week. Names and places are what each person gave the FCC, so they may not match where the station is today. Your saved lists stay on this phone.</p>`;
    on("#ask", "submit", e => { e.preventDefault(); const q = e.target.q; q.blur(); look(q.value); });
    showFound(); showLists();
    if (able && navigator.onLine) online().then(showLists, () => { });
    return true;
  }
  async function look(s) {
    const q = tidy(s); if (!q) return toast("Type a callsign, or at least its first three characters.");
    if (!able) return toast("This browser is too old for the callsign lists.");
    asked = q; answer = null; const n = $("#found"), box = $("#ask input"); if (box) box.value = q; if (n) n.innerHTML = `<p class="dim">Looking.</p>`;
    const a = await find(q); if (asked !== q) return;
    answer = a; if (here() === "calls") { showFound(); showLists(); }
  }
  function showFound() {
    const n = $("#found"), a = answer; if (!n) return; if (!a) { n.innerHTML = ""; return; }
    const l = a.found[0], qrz = c => link("https://www.qrz.com/db/" + encodeURIComponent(c), "Look on QRZ.com"), code = `<b>${esc(a.q)}</b>`;
    const need = `<p class="warnline">${navigator.onLine ? "Couldn't reach the lists." : "Your phone is offline."} ${Object.keys(saved).length ? "Only the list saved on this phone was searched." : "Save the lists below while you're online, and lookups will work with no signal."}</p>`;
    if (a.exact) n.innerHTML = `<section class="panel"><p class="big">${esc(l.call)}</p><p>${kinds[l.kind]}${l.class ? `, ${l.class} class` : ""}. <b class="${l.active ? "Good" : "Poor"}">${l.active ? "Active" : "Expired"}</b></p><p><b>${esc(l.name) || "No name listed"}</b><br>${esc(l.place)}</p>${l.trustee ? `<p>Trustee: ${esc(l.trustee)}</p>` : ""}
      <p>Granted ${long(l.granted)}<br>${l.active ? "Expires" : "Expired"} ${long(l.expires)}</p>${l.kind === "ham" ? `<button class="btn wide" id="logit">Log a contact</button>` : ""}<p class="links">${link(l.page, "FCC record")}${l.kind === "ham" ? qrz(l.call) : ""}</p><p class="small dim">From the FCC list of ${long(a.from[l.kind].date)}, ${a.from[l.kind].where}.</p></section>`;
    else if (a.found.length) n.innerHTML = `${a.kind === "part" ? "" : `<p>No current license was found for ${code}.</p>`}<p>${a.more ? `The first ${most} callsigns` : a.found.length === 1 ? "1 callsign" : `${a.found.length} callsigns`} starting with ${code}:</p><ul class="items">${a.found.map(x => `<li><button class="item" data-call="${esc(x.call)}"><b class="ends"><span>${esc(x.call)}</span><span>${kinds[x.kind]}</span></b><span>${esc([x.name, x.place].filter(Boolean).join(". "))}</span>${x.active ? "" : `<span class="Fair">Expired</span>`}</button></li>`).join("")}</ul>${a.more ? "<p>Type more of the callsign to see fewer.</p>" : ""}${a.failed ? need : ""}`;
    else n.innerHTML = a.failed ? need : a.kind === "abroad" ? `<p>${code} is not a US callsign, and only US licenses are covered here. ${qrz(a.q)}</p>` : a.kind === "part" ? `<p>No callsign starts with ${code}.</p>` : `<p>No current license was found for ${code}. Check the spelling. A license granted in the last week or so may not be listed yet.</p>`;
    on("[data-call]", "click", e => { look(e.currentTarget.dataset.call); scrollTo(0, 0); }, n);
    on("#logit", "click", () => logIt(l.call), n);
  }
  function showLists() {
    const n = $("#lists"); if (!n) return;
    if (!able) { n.innerHTML = "<p>This browser is too old to keep the lists.</p>"; return; }
    n.innerHTML = `${problem ? `<p class="warnline">${esc(problem)}</p>` : ""}${Object.entries(kinds).map(([k, name]) => {
      const l = saved[k], w = newest?.[k], now = busy?.k === k, fresh = l && w && l.date >= w.date, old = l && Date.now() - Date.parse(l.date) > 30 * 864e5;
      return `<section class="panel"><p><b>${name}</b><br><span class="small dim" ${now ? `id="stage"` : ""}>${now ? busy.stage : l ? `Saved: ${l.count.toLocaleString("en-US")} callsigns, FCC list of ${long(l.date)}.${fresh ? " This is the newest." : ""}` : `Not saved on this phone.${w ? ` The download is ${mb(total(w))}.` : ""}`}</span>${old && !now ? `<br><span class="small">More than a month old</span>` : ""}</p>
      <div class="row">${now ? `<button class="btn" id="stop">Stop</button>` : `${l ? `<button class="btn bad" data-rm="${k}" ${busy ? "disabled" : ""}>Remove</button>` : ""}${fresh ? "" : `<button class="btn ${l ? "" : "main"}" data-get="${k}" ${busy ? "disabled" : ""}>${l ? "Update" : "Download"}</button>`}`}</div></section>`;
    }).join("")}${busy ? "<p>Keep this page open until the download is done.</p>" : ""}`;
    on("[data-get]", "click", e => download(e.currentTarget.dataset.get), n); on("#stop", "click", () => busy?.stop.abort(), n);
    on("[data-rm]", "click", async e => { const k = e.currentTarget.dataset.rm, l = saved[k]; forget(k); showLists(); try { await (await caches.open(STORE)).delete(slot(l)); } catch { } }, n);
  }
  async function download(k) {
    const stop = new AbortController(), mine = busy = { k, stage: "Starting", stop }; problem = ""; showLists();
    let quiet; const alive = () => { clearTimeout(quiet); quiet = setTimeout(() => { mine.silent = true; stop.abort(); }, 45000); };
    try {
      newest = null; const l = (await online())[k]; if (!l) throw new Error("no list"); const size = total(l), parts = []; let got = 0; alive();
      const r = (await get(l.dir + "/all.bin", stop.signal)).body.getReader();
      for (let shown = 0; ;) {
        const { done, value } = await r.read(); if (done) break; alive(); parts.push(value); got += value.length;
        if (Date.now() - shown > 250) { shown = Date.now(); mine.stage = `Downloaded ${Math.floor(got / 1e6)} of ${mb(size)}`; const s = $("#stage"); if (s) s.textContent = mine.stage; }
      }
      const b = new Blob(parts); if (b.size !== size) throw new Error("short");
      if (!(await unzip(b.slice(size - l.sizes.at(-1)))).startsWith(l.first.at(-1) + "\t")) throw new Error("damaged");
      const store = await caches.open(STORE), was = saved[k];
      try { await store.put(slot(l), new Response(b)); } catch { throw new Error("full"); }
      if (!put(KC, { ...saved, [k]: l })) { if (was?.dir !== l.dir) await store.delete(slot(l)); throw new Error("full"); }
      saved = { ...saved, [k]: l }; if (was && was.dir !== l.dir) await store.delete(slot(was));
      toast(`The ${kinds[k]} list is saved. It works with no signal.`);
    } catch (x) {
      if (!stop.signal.aborted || mine.silent) problem = x.message === "full" ? "The list wasn't saved. The phone may be full." : "The list wasn't downloaded. Check your internet, and try again.";
    }
    clearTimeout(quiet); busy = null; showLists();
  }
  return { load, draw, tiles: () => `<button class="item" data-go="calls"><b>Callsign lookup</b><span>${Object.keys(saved).length ? "Works with no signal" : "Names and licenses"}</span></button>` };
}
