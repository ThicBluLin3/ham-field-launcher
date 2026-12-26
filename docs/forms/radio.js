// The channels and checklists pages of the phone version.

// The lists everyone starts with, as in the PC program.
const starters = [
  ["RACES", "Activation confirmed by the served agency or EC", "ID badge and vest", "Radio, mic, spare handheld", "Antennas, coax, adapters", "Batteries charged, power supply, fuses", "Laptop charged, USB cables, sound interface", "PC clock checked", "ICS-213, ICS-214 and ICS-309 forms, pens", "Local frequency list loaded", "Winlink and flmsg message tested before leaving", "Water, food, medication, weather gear", "Check in with net control"],
  ["POTA", "Park reference checked on pota.app", "Park open, permit and hours checked", "Radio, mic or key", "Antenna, mast, coax, ground stakes", "Battery charged", "Laptop charged, clock checked", "Activation scheduled or spotted", "Paper log as backup", "Water, sun and bug protection", "Site left clean"],
];

const key = "ics.radio";
// app gives the helpers of app.js.
export function radioPages(app) {
  const { $, esc, on, page, dlg, sheet, toast, go, back, top, read, put, some } = app;
  const newId = () => crypto.randomUUID();
  let R;
  function load() {
    const v = read(key), a = x => Array.isArray(x) ? x : [];
    R = v ? { channels: a(v.channels), lists: a(v.lists) } : { channels: [], lists: starters.map(([name, ...items]) => ({ id: newId(), name, items, done: items.map(() => false) })) };
  }
  load();
  // keep saves the next state, and goes on with the old one if that fails.
  const keep = next => { if (!put(key, next)) return false; R = next; return true; };
  const doneOf = l => l.done.filter(Boolean).length;
  const cancel = `<button type="button" class="btn" data-close>Cancel</button>`;
  const field = (name, label, v, more = "") => `<label>${label}<input name="${name}" value="${esc(v)}" maxlength="80" autocomplete="off" ${more}></label>`;

  // ---- channels ----
  const freqLine = c => c.freq + (c.tone ? `, tone ${c.tone}` : "");
  function channels() {
    top("Channels", "Repeaters and simplex");
    page.innerHTML = `${R.channels.length ? `<ul class="items">${R.channels.map((c, i) => `<li><button class="item" data-c="${i}"><b>${esc(c.name)}</b><span class="freq">${esc(freqLine(c))}</span>${c.note ? `<span>${esc(c.note)}</span>` : ""}</button></li>`).join("")}</ul>`
      : `<p>Keep the repeaters and simplex channels you use here. They're there with no signal, and you can put them on an ICS-205 in a few taps.</p>`}
    <button class="btn wide ${R.channels.length ? "" : "main"}" id="add">Add a channel</button>
    <p class="small dim gap">${R.channels.length ? "+ and - show which way the repeater's offset goes. " : ""}In Tennessee, <a href="https://taraconnect.app/" target="_blank" rel="noopener noreferrer">TARA Connect</a> lists clubs, repeaters and nets.</p>`;
    on("#add", "click", () => channel());
    on("[data-c]", "click", e => channel(R.channels[e.currentTarget.dataset.c]));
  }
  function channel(c) {
    const v = c || {};
    sheet(`<h2 ${c ? `tabindex="-1" autofocus` : ""}>${c ? "Change this" : "Add a"} channel</h2><form>${field("name", "Name", v.name, `placeholder="County primary repeater" required`)}${field("freq", "MHz and offset", v.freq, `placeholder="146.940 -" required`)}${field("tone", "Tone", v.tone)}<label>Note<input name="note" value="${esc(v.note)}" maxlength="200" autocomplete="off"></label>
    <div class="row">${c ? `<button type="button" class="btn bad" id="rm">Remove</button>` : ""}${cancel}<button class="btn main">Save</button></div></form>`);
    const swap = n => { if (keep({ ...R, channels: c ? R.channels.flatMap(x => x !== c ? [x] : n ? [n] : []) : [...R.channels, n] })) { dlg.close(); channels(); } };
    on("form", "submit", e => { e.preventDefault(); const n = Object.fromEntries([...new FormData(e.target)].map(([k, t]) => [k, t.trim()])); if (!n.name || !n.freq) return toast("Give it a name and a frequency."); if (c && ["name", "freq", "tone", "note"].every(k => n[k] === (c[k] || ""))) return dlg.close(); swap(n); }, dlg);
    on("#rm", "click", () => swap(null), dlg);
  }
  // pick lets a form take some of the channels.
  function pick(has, fn) {
    sheet(`<h2 tabindex="-1" autofocus>Add from your channels</h2><form><ul class="items">${R.channels.map((c, i) => `<li><label class="check"><input type="checkbox" name="c" value="${i}"><span><b>${esc(c.name)}</b>${esc(freqLine(c))}${has(c) ? ", already on the form" : ""}</span></label></li>`).join("")}</ul>
    <p class="small dim">The transmit frequency comes from the usual offset for the band, or stays empty when there is none. Check it, the tones, and N or W (narrow or wide) before you hand the plan out.</p><div class="row">${cancel}<button class="btn main">Add them</button></div></form>`);
    on("form", "submit", e => { e.preventDefault(); const l = new FormData(e.target).getAll("c").map(i => R.channels[i]); if (!l.length) return toast("Tick at least one channel."); dlg.close(); fn(l); }, dlg);
  }

  // ---- checklists ----
  function lists() {
    top("Checklists", "Checks are kept on this phone");
    page.innerHTML = `${R.lists.length ? `<ul class="items">${R.lists.map(l => `<li><button class="item" data-l="${esc(l.id)}"><b>${esc(l.name)}</b><span>${doneOf(l)} of ${l.items.length} done</span></button></li>`).join("")}</ul>` : `<p>You have no checklists.</p>`}
    <button class="btn wide" id="new">New checklist</button>`;
    on("[data-l]", "click", e => go("list/" + e.currentTarget.dataset.l)); on("#new", "click", () => change());
  }
  const find = id => R.lists.find(l => l.id === id);
  function list(id) {
    const l = find(id), count = () => `${doneOf(find(id))} of ${l.items.length} done`;
    top(l.name, count());
    page.innerHTML = `<ul class="items">${l.items.map((t, i) => `<li><label class="check"><input type="checkbox" data-n="${i}" ${l.done[i] ? "checked" : ""}><span>${esc(t)}</span></label></li>`).join("")}</ul>
    <div class="row"><button class="btn" id="clear">Clear checks</button><button class="btn" id="edit">Edit list</button></div>`;
    const set = done => keep({ ...R, lists: R.lists.map(x => x.id === id ? { ...x, done } : x) });
    on("[data-n]", "change", e => { const n = +e.target.dataset.n, yes = e.target.checked; if (set(find(id).done.map((d, i) => i === n ? yes : d))) $("#sub").textContent = count(); else e.target.checked = !yes; });
    on("#clear", "click", () => { if (set(l.items.map(() => false))) list(id); });
    on("#edit", "click", () => change(find(id)));
  }
  function change(l) {
    sheet(`<h2 ${l ? `tabindex="-1" autofocus` : ""}>${l ? "Edit this" : "New"} checklist</h2><form>${field("name", "Name", l?.name, "required")}<label>One item per line<textarea name="t" class="tall">${esc(l?.items.join("\n"))}</textarea></label>
    <div class="row">${l ? `<button type="button" class="btn bad" id="rm">Delete</button>` : ""}${cancel}<button class="btn main">Save</button></div></form>`);
    on("form", "submit", e => {
      e.preventDefault(); const d = new FormData(e.target), name = d.get("name").trim(), items = d.get("t").split("\n").map(x => x.trim()).filter(Boolean);
      if (!name || !items.length) return toast("Give it a name and at least one item.");
      if (l && name === l.name && items.join("\n") === l.items.join("\n")) return dlg.close();
      const was = new Set(l?.items.filter((_, i) => l.done[i])), n = { id: l?.id || newId(), name, items, done: items.map(x => was.has(x)) };
      if (keep({ ...R, lists: l ? R.lists.map(x => x.id === l.id ? n : x) : [...R.lists, n] })) { dlg.close(); if (l) list(n.id); else go("list/" + n.id); }
    }, dlg);
    on("#rm", "click", () => {
      sheet(`<h2>Delete ${esc(l.name)}?</h2><p>The checklist will be removed from this phone.</p><div class="row"><button class="btn" data-close>Keep it</button><button class="btn bad" id="yes">Delete</button></div>`);
      on("#yes", "click", () => { if (keep({ ...R, lists: R.lists.filter(x => x.id !== l.id) })) { dlg.close(); back(); } }, dlg);
    }, dlg);
  }

  return {
    load, pick, any: () => R.channels.length > 0,
    draw(at) { if (at === "channels") channels(); else if (at.startsWith("list/") && find(at.slice(5))) list(at.slice(5)); else if (at === "lists" || at.startsWith("list/")) lists(); else return false; return true; },
    tiles: () => `<div class="tiles"><button class="item" data-go="channels"><b>Channels</b><span>${R.channels.length ? `${R.channels.length} saved` : "Your repeaters"}</span></button><button class="item" data-go="lists"><b>Checklists</b><span>${some(R.lists.length, "list")}</span></button></div>`,
  };
}
