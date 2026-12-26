// The channels, checklists and club files pages of the phone version.
import { readClub, withClub, withoutClub, already, clubSize, starters } from "./club.js";

const key = "ics.radio";
// app gives the helpers of app.js.
export function radioPages(app) {
  const { $, esc, on, page, dlg, sheet, toast, go, back, top, read, put, some, here } = app;
  const newId = () => crypto.randomUUID();
  let R;
  function load() {
    const v = read(key), a = x => Array.isArray(x) ? x : [];
    R = v ? { clubs: a(v.clubs), channels: a(v.channels), lists: a(v.lists) } : { clubs: [], channels: [], lists: starters.map(([name, ...items]) => ({ id: newId(), name, items, done: items.map(() => false) })) };
  }
  load();
  // keep saves the next state, and goes on with the old one if that fails.
  const keep = next => { if (!put(key, next)) return false; R = next; return true; };
  const clubName = x => R.clubs.find(c => c.id === x.club)?.name || "a club file", from = x => x.club ? `<span>From ${esc(clubName(x))}</span>` : "";
  const fromNote = x => x.club ? `<p class="small dim">This came from ${esc(clubName(x))}. If you change it, it becomes your own.</p>` : "";
  const doneOf = l => l.done.filter(Boolean).length;
  const cancel = `<button type="button" class="btn" data-close>Cancel</button>`;
  const field = (name, label, v, more = "") => `<label>${label}<input name="${name}" value="${esc(v)}" maxlength="80" autocomplete="off" ${more}></label>`;

  // ---- channels ----
  const freqLine = c => c.freq + (c.tone ? `, tone ${c.tone}` : "");
  function channels() {
    top("Channels", "Repeaters and simplex");
    page.innerHTML = `${R.channels.length ? `<ul class="items">${R.channels.map((c, i) => `<li><button class="item" data-c="${i}"><b>${esc(c.name)}</b><span class="freq">${esc(freqLine(c))}</span>${c.note ? `<span>${esc(c.note)}</span>` : ""}${from(c)}</button></li>`).join("")}</ul>`
      : `<p>Keep the repeaters and simplex channels you use here. They're there with no signal, and you can put them on an ICS-205 in a few taps.</p>`}
    <div class="row"><button class="btn ${R.channels.length ? "" : "main"}" id="clubs">Add from a club file</button><button class="btn" id="add">Add a channel</button></div>
    ${R.channels.length ? `<p class="small dim gap">+ and - show which way the repeater's offset goes.</p>` : ""}`;
    on("#clubs", "click", () => go("clubs")); on("#add", "click", () => channel());
    on("[data-c]", "click", e => channel(R.channels[e.currentTarget.dataset.c]));
  }
  function channel(c) {
    const v = c || {};
    sheet(`<h2 ${c ? `tabindex="-1" autofocus` : ""}>${c ? "Change this" : "Add a"} channel</h2>${fromNote(v)}<form>${field("name", "Name", v.name, `placeholder="County primary repeater" required`)}${field("freq", "MHz and offset", v.freq, `placeholder="146.940 -" required`)}${field("tone", "Tone", v.tone)}<label>Note<input name="note" value="${esc(v.note)}" maxlength="200" autocomplete="off"></label>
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
    page.innerHTML = `${R.lists.length ? `<ul class="items">${R.lists.map(l => `<li><button class="item" data-l="${esc(l.id)}"><b>${esc(l.name)}</b><span>${doneOf(l)} of ${l.items.length} done</span>${from(l)}</button></li>`).join("")}</ul>` : `<p>You have no checklists.</p>`}
    <div class="row"><button class="btn" id="clubs">Add from a club file</button><button class="btn" id="new">New checklist</button></div>`;
    on("#clubs", "click", () => go("clubs")); on("[data-l]", "click", e => go("list/" + e.currentTarget.dataset.l)); on("#new", "click", () => change());
  }
  const find = id => R.lists.find(l => l.id === id);
  function list(id) {
    const l = find(id), count = () => `${doneOf(find(id))} of ${l.items.length} done`;
    top(l.name, count());
    page.innerHTML = `${l.club ? `<p class="small dim">From ${esc(clubName(l))}</p>` : ""}<ul class="items">${l.items.map((t, i) => `<li><label class="check"><input type="checkbox" data-n="${i}" ${l.done[i] ? "checked" : ""}><span>${esc(t)}</span></label></li>`).join("")}</ul>
    <div class="row"><button class="btn" id="clear">Clear checks</button><button class="btn" id="edit">Edit list</button></div>`;
    const set = done => keep({ ...R, lists: R.lists.map(x => x.id === id ? { ...x, done } : x) });
    on("[data-n]", "change", e => { const n = +e.target.dataset.n, yes = e.target.checked; if (set(find(id).done.map((d, i) => i === n ? yes : d))) $("#sub").textContent = count(); else e.target.checked = !yes; });
    on("#clear", "click", () => { if (set(l.items.map(() => false))) list(id); });
    on("#edit", "click", () => change(find(id)));
  }
  function change(l) {
    sheet(`<h2 ${l ? `tabindex="-1" autofocus` : ""}>${l ? "Edit this" : "New"} checklist</h2>${l ? fromNote(l) : ""}<form>${field("name", "Name", l?.name, "required")}<label>One item per line<textarea name="t" class="tall">${esc(l?.items.join("\n"))}</textarea></label>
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

  // ---- club files ----
  const holds = (ch, li) => [ch && some(ch, "channel"), li && some(li, "checklist")].filter(Boolean).join(" and ");
  const madeOn = s => s ? `Made ${s.slice(5, 7)}/${s.slice(8)}/${s.slice(0, 4)}` : "";
  const who = c => esc([c.by && `By ${c.by}`, madeOn(c.made)].filter(Boolean).join(". "));
  const site = c => c.link ? `<a href="${esc(c.link)}" target="_blank" rel="noopener noreferrer">${esc(new URL(c.link).host)}</a>` : "";
  function clubs() {
    top("Club files", "Channels and checklists");
    page.innerHTML = `${R.clubs.length ? `<h2 class="first">On this phone</h2>${R.clubs.map(c => { const h = holds(R.channels.filter(x => x.club === c.id).length, R.lists.filter(x => x.club === c.id).length); return `<section class="panel"><p><b>${esc(c.name)}</b></p>${c.about ? `<p>${esc(c.about)}</p>` : ""}<p class="small dim">${h ? `Added ${h}.` : "Nothing from it is left on this phone."} ${who(c)}</p>${c.link ? `<p>${site(c)}</p>` : ""}<button class="btn" data-rm="${esc(c.id)}">Remove</button></section>`; }).join("")}` : `<p>A club file adds a club's repeaters and checklists to this phone. It holds information only, never programs.</p>`}
    <h2>Add one</h2><p>Your club can send you its file, made with the PC program. Save it on this phone, then open it here.</p><button class="btn main" id="open">Open a club file</button><input type="file" id="file" accept=".json,application/json" hidden>
    <h2>Find a club</h2><p>In Tennessee, <a href="https://taraconnect.app/" target="_blank" rel="noopener noreferrer">TARA Connect</a> lists clubs, repeaters and nets. You can add the repeaters you use by hand, under Channels.</p>`;
    on("#open", "click", () => $("#file").click());
    on("#file", "change", async e => { const f = e.target.files[0]; if (!f) return; try { if (f.size > clubSize) throw new Error("That file is too large to be a club file."); look(await f.text()); } catch (x) { toast(x.message); } e.target.value = ""; });
    on("[data-rm]", "click", e => {
      const c = R.clubs.find(x => x.id === e.currentTarget.dataset.rm);
      sheet(`<h2>Remove ${esc(c.name)}?</h2><p>Everything it added goes. Your own entries stay, and so do the ones you changed.</p><div class="row"><button class="btn" data-close>Keep it</button><button class="btn bad" id="yes">Remove</button></div>`);
      on("#yes", "click", () => { if (keep(withoutClub(R, c.id))) { dlg.close(); clubs(); toast("Removed."); } }, dlg);
    });
  }
  // look shows everything in a file before anything is added.
  function look(source) {
    let f; try { f = readClub(source); } catch (x) { return toast(x.message); }
    const have = R.clubs.some(c => c.id === f.id), same = already(R, f), part = (n, one, h) => n ? `<details class="panel"><summary>${some(n, one)}</summary>${h}</details>` : "";
    sheet(`<h2 tabindex="-1" autofocus>${have ? "Update" : "Add"} ${esc(f.name)}?</h2>${f.about ? `<p>${esc(f.about)}</p>` : ""}<p class="small dim">${who(f)} ${site(f)}</p>
    ${part(f.channels.length, "channel", f.channels.map(c => `<p><b>${esc(c.name)}</b><br>${esc(freqLine(c))}${c.note ? `<br><span class="small dim">${esc(c.note)}</span>` : ""}</p>`).join(""))}
    ${part(f.checklists.length, "checklist", f.checklists.map(l => `<p><b>${esc(l.name)}</b></p><ul>${l.items.map(t => `<li>${esc(t)}</li>`).join("")}</ul>`).join(""))}
    ${same ? `<p class="small dim">You already have ${some(same, "channel")} of these, so yours will be kept.</p>` : ""}${f.setups ? `<p class="small dim">It also has ${some(f.setups, "radio setup")}, which only the PC program uses.</p>` : ""}
    <p class="small dim">${have ? "It replaces what this club's older file added." : "Your own entries stay as they are."} The information comes from the club, so check with them if something looks wrong.</p>
    <div class="row">${cancel}<button class="btn main" id="yes">${have ? "Update" : "Add"}</button></div>`);
    on("#yes", "click", () => { try { if (!keep(withClub(R, f, newId))) return; } catch (x) { return toast(x.message); } dlg.close(); clubs(); toast(`${f.name} was ${have ? "updated" : "added"}.`); }, dlg);
  }

  return {
    load, pick, any: () => R.channels.length > 0,
    draw(at) { if (at === "channels") channels(); else if (at === "clubs") clubs(); else if (at.startsWith("list/") && find(at.slice(5))) list(at.slice(5)); else if (at === "lists" || at.startsWith("list/")) lists(); else return false; return true; },
    tiles: () => `<div class="tiles"><button class="item" data-go="channels"><b>Channels</b><span>${R.channels.length ? `${R.channels.length} saved` : "Your repeaters"}</span></button><button class="item" data-go="lists"><b>Checklists</b><span>${some(R.lists.length, "list")}</span></button></div>`,
  };
}
