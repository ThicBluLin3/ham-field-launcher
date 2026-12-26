// The ICS forms page: the activation's details, the list of forms, and the
// editor. What is on each form is in forms.js.
import { kinds, formNo, blank, rows, fromChannel, addNet, stamp, when, textOf, pdfOf, fileName, subject, flmsgOf, flmsgKinds } from "./forms.js";

// app gives the helpers and state of app.js.
export function formsPage(app) {
  const { $, esc, api, on, ask, sure, toast, page, dlg, run } = app;
  let open = null; // the form being edited
  let queue = Promise.resolve();
  const F = () => app.S.forms, act = () => F().activation, utc = () => !!app.S.net.utc;
  const waiting = () => F().forms.filter(f => f.state === "unsent");
  const aOne = s => (/^[aeiou]/.test(s) ? "an " : "a ") + s;
  const some = (n, one) => `${n} ${one}${n === 1 ? "" : "s"}`;

  function badge() {
    const b = $("nav [data-t=forms]"), n = waiting().length;
    b.innerHTML = "ICS forms" + (n ? ` <span class="badge" title="Waiting to be sent">${n}</span>` : "");
  }
  // save keeps changes in order, so an older one never lands on a newer one.
  function save(f) {
    const job = queue.then(async () => {
      if (f.gone) return f;
      const { id, made, changed, state, sent } = await api("forms", { do: "save", form: { id: f.id, kind: f.kind, data: f.data, to: f.to, state: f.state } });
      if (!f.id) F().forms.push(f);
      Object.assign(f, { id, made, changed, sent }); badge(); return f;
    });
    queue = job.catch(() => { }); return job;
  }
  const known = () => { const a = act(), s = app.S.settings, n = app.S.net; return { inc: a.incident || n.incident, incNo: a.number, from: a.from, to: a.to, pos: a.position, agency: a.agency, name: s.operator, call: s.callsign, utc: utc(), net: n.net, op: n.operator }; };

  async function start(kind) {
    const f = { id: "", kind, data: blank(kind, known()), to: act().email, state: "draft" };
    if (kind === "309") addNet(kind, f.data, app.S.net);
    await save(f); edit(f);
  }
  function edit(f) { open = f; draw(); page.scrollTop = 0; }
  const draw = () => open ? editor() : list();

  // ---- the list ----
  function list() {
    const a = act(), forms = [...F().forms].sort((x, y) => y.changed.localeCompare(x.changed)), un = waiting();
    const input = (k, label, o = {}) => `<label style="flex:1;min-width:${o.min || 180}px">${label}<input name="${k}" value="${esc(a[k])}" ${o.when ? `type="datetime-local"` : ""} ${o.hint ? `placeholder="${esc(o.hint)}"` : ""} maxlength="200"></label>`;
    const line = f => `<tr><td><button class="link" data-f="${f.id}">${formNo(f.kind)} ${esc(kinds[f.kind].name.toLowerCase())}</button></td><td>${esc([f.data.inc, kinds[f.kind].about(f.data)].filter(Boolean).join(", "))}</td><td class="n">${esc(when(stamp(new Date(f.changed), utc())))}</td><td>${f.state === "sent" ? `<span class="Good">Sent</span>` : f.state === "unsent" ? `<span class="Fair">Waiting to be sent</span>` : "Not sent"}</td></tr>`;
    page.innerHTML = `<h1>ICS forms</h1>
    ${un.length ? `<div class="stale row mid"><span class="grow"><b>${some(un.length, "form")} waiting to be sent.</b> ${navigator.onLine ? "This PC looks to be online." : "This PC is offline. Winlink and fldigi still work by radio."}</span>${un.slice(0, 4).map(f => `<button class="btn" data-mail="${f.id}">Send ${formNo(f.kind)}</button>`).join("")}</div>` : ""}
    <h2>This activation</h2><form id="act" class="panel"><p>Fill this in once. Every new form starts with it${app.S.settings.operator || app.S.settings.callsign ? "" : `, and with your name and callsign from <button type="button" class="link" data-go="setup">Setup</button>`}.</p>
    <div class="row">${input("incident", "Incident name")}${input("number", "Incident number, if any")}${input("from", "Operational period from", { when: 1, min: 200 })}${input("to", "To", { when: 1, min: 200 })}</div>
    <div class="row" style="margin-top:10px">${input("position", "Your ICS position", { hint: "Radio Operator" })}${input("agency", "Your agency or unit", { hint: "County RACES" })}${input("email", "Email forms to")}<label style="width:100px">Times<select name="utc"><option value="">Local</option><option value="1" ${utc() ? "selected" : ""}>UTC</option></select></label></div></form>
    <h2>Start a form</h2><div class="progs">${["213", "214", "205", "205A", "211", "309"].map(k => `<div class="prog"><button data-new="${k}"><b>${formNo(k)} ${esc(kinds[k].name)}</b><span>${esc(kinds[k].use)}</span></button></div>`).join("")}</div>
    <h2>Your forms</h2>${forms.length ? `<div class="scroll"><table><tr><th>Form</th><th>About</th><th>Changed</th><th>Email</th></tr>${forms.map(line).join("")}</table></div>` : `<p>None yet. Forms you start are saved on this PC as you type.</p>`}
    <p class="small dim">The layouts follow FEMA's forms, and the usual ARES and RACES layout for the ICS-309. Check whether your agency requires its own.</p>`;
    const h = $("#act"); h.onsubmit = e => e.preventDefault();
    h.onchange = run(async () => {
      const { utc: z, ...v } = Object.fromEntries(new FormData(h)), old = act(), n = app.S.net;
      app.S.forms.activation = (await api("forms", { do: "activation", activation: v })).activation;
      // The net log keeps its own heading, so only what still matches moves along.
      const span = x => [when(x.from), when(x.to)].filter(Boolean).join(" to "), same = (has, was) => !has || has === was;
      app.S.net = await api("net", { do: "head", head: { incident: same(n.incident, old.incident) ? v.incident : n.incident, period: same(n.period, span(old)) ? span(v) : n.period, net: n.net, operator: n.operator, utc: !!z } });
    });
    on("[data-new]", "click", e => start(e.target.closest("button").dataset.new));
    on("[data-f]", "click", e => edit(F().forms.find(f => f.id === e.target.dataset.f)));
    on("[data-mail]", "click", e => email(F().forms.find(f => f.id === e.target.dataset.mail)));
    on("[data-go]", "click", e => app.go(e.target.dataset.go));
  }

  // ---- the editor ----
  function control(name, v, o = {}, more = "") {
    const hint = o.hint ? `placeholder="${esc(o.hint)}"` : "";
    if (o.t === "long") return `<textarea ${name} rows="${o.rows}" ${more}>${esc(v)}</textarea>`;
    if (o.t === "pick") return `<select ${name} ${more}>${o.from.map(([k, n]) => `<option value="${esc(k)}" ${k === (v || "") ? "selected" : ""}>${esc(n)}</option>`).join("")}</select>`;
    return `<input ${name} value="${esc(v)}" ${o.t === "when" ? `type="datetime-local"` : `maxlength="${o.max || 300}"`} ${hint} autocomplete="off" ${more}>`;
  }
  function editor() {
    const f = open, k = kinds[f.kind], d = f.data, C = app.S.channels, L = app.S.net.entries;
    const group = g => {
      const h = `<div class="row">${g.fields.map(([key, label, o = {}]) => `<label style="flex:1 1 ${o.t === "long" || o.w === "full" ? "100%" : o.t === "when" ? "200px" : "220px"}">${esc(label)}${control(`data-k="${key}"`, d[key], o)}</label>`).join("")}</div>`;
      return g.fold ? `<details class="panel" ${g.fields.some(x => d[x[0]]) ? "open" : ""}><summary>${esc(g.title)}</summary>${h}</details>` : `<fieldset class="panel">${g.title && g.title !== g.fields[0][1] ? `<legend class="in">${esc(g.title)}</legend>` : ""}${h}</fieldset>`;
    };
    const table = t => {
      const list = d[t.key] ||= [], cols = t.ask ? t.show.map(s => t.cols.find(c => c[0] === s)) : t.cols, fill = t.key === "people" && f.kind === "214" ? "" :
        f.kind === "205" ? C.length ? `<button class="btn" id="chans">Add from my channels</button>` : `<button class="link" data-go="ref">Save your channels once in Frequencies</button>` :
          ["214", "211", "309"].includes(f.kind) && L.length ? `<button class="btn" id="fromnet">${f.kind === "211" ? "Add stations from the net log" : "Add new entries from the net log"}</button>` : "";
      return `<h2>${esc(t.title)}</h2>${t.note && f.kind === "214" ? `<form id="note" class="row" style="margin-bottom:10px"><label style="flex:1;min-width:220px">What just happened?<input name="t" autocomplete="off" maxlength="1000"></label><button class="btn main">Add note</button></form><p class="small dim">Press Enter to add it. The time is stamped for you.</p>` : ""}
      ${list.length ? `<div class="scroll"><table class="${t.ask ? "" : "fill"}"><tr>${cols.map(c => `<th ${c[2]?.w && !t.ask ? `style="width:${c[2].w}px"` : ""}>${esc(c[1])}</th>`).join("")}<th></th></tr>${list.map((r, i) => `<tr>${t.ask
        ? cols.map(c => `<td>${esc(c[2]?.t === "when" ? when(r[c[0]]) : r[c[0]])}</td>`).join("") + `<td><button class="link" data-ed="${i}" data-t="${t.key}">Edit</button></td>`
        : cols.map(c => `<td>${control(`data-t="${t.key}" data-i="${i}" data-c="${c[0]}"`, r[c[0]], { max: 1000, ...c[2] }, `aria-label="${esc(c[1])}, line ${i + 1}"`)}</td>`).join("") + `<td><button class="link" data-rm="${i}" data-t="${t.key}" aria-label="Remove line ${i + 1}">Remove</button></td>`}</tr>`).join("")}</table></div>` : ""}
      <div class="row"><button class="btn" data-add="${t.key}">Add ${aOne(t.one)}</button>${fill}</div>`;
    };
    page.innerHTML = `<div class="row mid"><h1 class="grow">${formNo(f.kind)} ${esc(k.name)}</h1><button class="link" id="back">All forms</button></div>
    <div class="row mid bar"><button class="btn main" id="email">Email it</button><button class="btn" id="pdf">Save and open PDF</button>${flmsgKinds[f.kind] ? `<button class="btn" id="flmsg">Open in flmsg</button>` : ""}<span class="small dim grow" id="kept" role="status">${status(f)}</span><button class="link" id="copy">Make a copy</button><button class="link" id="del">Delete</button></div>
    ${k.groups.map(group).join("")}${k.tables.map(table).join("")}${[...(k.after || []), ...(k.last ? [k.last] : [])].map(g => `<div style="margin-top:18px">${group(g)}</div>`).join("")}`;

    let timer;
    const changed = () => { if (f.state === "sent") f.state = "draft"; clearTimeout(timer); timer = setTimeout(store, 500); };
    const store = async () => { try { await save(f); if (open === f && $("#kept")) $("#kept").textContent = status(f); } catch (e) { toast(e.message[0].toUpperCase() + e.message.slice(1)); if (open === f && $("#kept")) $("#kept").textContent = "Not saved"; } };
    const redo = () => { const y = page.scrollTop; clearTimeout(timer); if (f.state === "sent") f.state = "draft"; editor(); page.scrollTop = y; return store(); };
    page.querySelectorAll("[data-k],[data-c]").forEach(n => n.addEventListener("input", () => {
      if (n.dataset.k) d[n.dataset.k] = n.value; else d[n.dataset.t][n.dataset.i][n.dataset.c] = n.value; changed();
    }));
    on("#back", "click", () => { open = null; list(); });
    on("[data-go]", "click", e => app.go(e.target.dataset.go));
    on("[data-add]", "click", async e => {
      const t = k.tables.find(t => t.key === e.target.dataset.add), r = Object.fromEntries(t.cols.filter(c => c[2]?.t === "when").map(c => [c[0], stamp(new Date(), d.utc)]));
      if (t.ask) return line(t, r, -1, redo);
      d[t.key].push(r); const saved = redo(); [...page.querySelectorAll(`[data-t=${t.key}][data-i="${d[t.key].length - 1}"]`)].find(n => n.type !== "datetime-local")?.focus(); await saved;
    });
    on("[data-ed]", "click", e => { const t = k.tables.find(t => t.key === e.target.dataset.t); line(t, d[t.key][e.target.dataset.ed], +e.target.dataset.ed, redo); });
    on("[data-rm]", "click", async e => { d[e.target.dataset.t].splice(+e.target.dataset.rm, 1); await redo(); });
    on("#note", "submit", async e => { e.preventDefault(); const t = e.target.t.value.trim(); if (!t) return; d.log.push({ when: stamp(new Date(), d.utc), what: t }); const saved = redo(); $("#note").t.focus(); await saved; });
    on("#fromnet", "click", async () => { const n = addNet(f.kind, d, app.S.net); if (n) await redo(); toast(n ? `Added ${n}.` : "Everything in the net log is on this form already."); });
    on("#chans", "click", () => ask(`<h2>Add from my channels</h2><div class="pickchans">${C.map((c, i) => `<label class="check"><input type="checkbox" name="c" value="${i}">${esc(c.name)}, ${esc(c.freq)}</label>`).join("")}</div><p class="small dim">The transmit frequency is worked out from the usual offset for the band, or left empty when there is none. Check it, the tones, and N or W (narrow or wide) before you hand the plan out.</p><div class="row end"><button type="button" class="btn" data-close>Cancel</button><button class="btn main">Add them</button></div>`, async v => {
      d.ch.push(...v.getAll("c").map(i => ({ mode: "", ...fromChannel(C[i]) }))); await redo();
    }));
    on("#pdf", "click", async () => { await save(f); const { path } = await pdf(f, "open"); toast("Saved: " + path); });
    on("#email", "click", async () => { clearTimeout(timer); await save(f); email(f); });
    on("#flmsg", "click", async () => {
      await save(f); const parts = flmsgOf(f), { path } = await api("forms/flmsg", { name: fileName(f), ext: flmsgKinds[f.kind].ext, parts });
      toast(parts.length > 1 ? `flmsg holds ${flmsgKinds[f.kind].most} lines on this form, so it is in ${parts.length} files. The first is opening. They are beside ${path}` : "Opening in flmsg.");
    });
    on("#copy", "click", async () => { const c = { id: "", kind: f.kind, data: structuredClone(d), to: f.to, state: "draft" }; for (const x of ["okSig", "bySig", "reSig"]) if (c.data[x]) c.data[x] = ""; await save(c); edit(c); toast("This is the copy. Its signatures are empty."); });
    on("#del", "click", () => sure("Delete this form?", "It will be removed from this PC. PDFs you saved stay in their folder.", "Delete", async () => { clearTimeout(timer); f.gone = true; await queue; await api("forms", { do: "delete", form: { id: f.id } }); app.S.forms.forms = F().forms.filter(x => x !== f); open = null; badge(); list(); }));
  }
  const status = f => f.state === "sent" ? `Sent ${when(stamp(new Date(f.sent), f.data.utc))}` : f.state === "unsent" ? "Saved. Waiting to be sent" : "Saved";

  // line edits one row of a wide table.
  function line(t, r, i, redo) {
    const L = open.data[t.key];
    ask(`<h2>${i < 0 ? "Add " + aOne(t.one) : "Edit " + t.one}</h2><div class="two">${t.cols.map(([key, label, o = {}]) => `<label>${esc(label)}${control(`name="${key}"`, r[key], o, o.need ? "required" : "")}</label>`).join("")}</div><div class="row end">${i < 0 ? "" : `<button type="button" class="btn bad" id="rm">Remove</button>`}<button type="button" class="btn" data-close>Cancel</button><button class="btn main">Save</button></div>`,
      async v => { const n = { ...r, ...Object.fromEntries(v) }; if (i < 0) L.push(n); else L[i] = n; await redo(); });
    on("#rm", "click", async () => { L.splice(i, 1); dlg.close(); await redo(); }, dlg);
  }

  // ---- PDF and email ----
  async function pdf(f, then) {
    const r = await fetch(`/api/forms/pdf?then=${then}&name=${encodeURIComponent(fileName(f))}`, { method: "POST", headers: { "X-HFL": "1", "Content-Type": "application/pdf" }, body: pdfOf(f) }), v = await r.json();
    if (!r.ok) throw new Error(v.error); return v;
  }
  function email(f) {
    const file = new File([pdfOf(f)], fileName(f) + ".pdf", { type: "application/pdf" }), share = !!navigator.canShare?.({ files: [file] });
    const refresh = () => { badge(); if (app.tab === "forms") draw(); };
    const form = ask(`<h2>Email ${formNo(f.kind)}</h2>
    <label>To<input name="to" value="${esc(f.to || act().email)}" placeholder="name@example.org" autocomplete="off"></label><label>Subject<input name="subject" value="${esc(subject(f))}" maxlength="150"></label>
    <p class="warnline"><b>Ordinary email is not private.</b> Leave out patient names, medical details and anything else that must stay private.</p>
    ${navigator.onLine ? "" : `<p class="warnline"><b>This PC is offline.</b> Keep the form to send later, or send it by radio with Winlink or flmsg.</p>`}
    <div class="ways"><button class="btn ${navigator.onLine ? "main" : ""}" value="mail">Open my mail app</button><span class="small dim">The form's text is filled in. A folder opens with the PDF, so you can drag it into the email.</span>
    ${share ? `<button class="btn" value="share">Share with the PDF attached</button><span class="small dim">Windows asks which app to use. Not every mail app is on its list.</span>` : ""}
    <button class="btn" value="web">Copy for web mail</button><span class="small dim">For Gmail or other email in a browser. Paste the text, then drag in the PDF.</span>
    <button class="btn ${navigator.onLine ? "" : "main"}" value="later">Send later</button><span class="small dim">It waits in the list of forms to be sent.</span></div>
    <div class="row end"><button type="button" class="btn" data-close>Cancel</button></div>`, () => false);
    const keep = async state => { f.to = form.to.value.trim(); f.state = state; await save(f); refresh(); };
    // Until the user says it went, it stays on the list: no program can tell.
    const went = async note => {
      await keep("unsent");
      ask(`<h2>Did ${formNo(f.kind)} go?</h2><p>${note}</p><p>When you have pressed Send in your email, mark the form as sent.</p><div class="row end"><button type="button" class="btn" data-close>Not yet, keep it waiting</button><button class="btn main">Yes, it is sent</button></div>`, async () => { f.state = "sent"; await save(f); refresh(); toast("Marked as sent."); });
    };
    form.onsubmit = run(async e => {
      e.preventDefault(); const way = e.submitter?.value || "mail", title = form.subject.value;
      if (way === "later") { await keep("unsent"); dlg.close(); return toast("Waiting to be sent. You will find it at the top of ICS forms."); }
      if (way === "share") { // straight away, because the browser allows it only right after a click
        try { await navigator.share({ files: [file], title, text: title }); } catch (x) { if (x.name === "AbortError") return; throw new Error("Windows could not share the PDF. Use one of the other ways."); }
        return went("");
      }
      if (way === "web") {
        await navigator.clipboard.writeText(textOf(f)); await pdf(f, "show");
        return went("The text is copied. Paste it into a new email in your browser, and drag in the PDF from the folder that opened.");
      }
      const { path } = await pdf(f, "show"), { whole } = await api("forms/mail", { to: form.to.value, subject: title, text: textOf(f), file: path.split(/[\\/]/).pop() });
      if (!whole) await navigator.clipboard.writeText(textOf(f)).catch(() => { });
      return went(whole ? "Drag the PDF from the folder that opened into the email if your agency wants the form itself." : "<b>This form is too long to fill in for you, so attach the PDF.</b> Drag it in from the folder that opened. The form's text is also copied, so you can paste it.");
    });
  }

  addEventListener("online", () => { const n = waiting().length; if (n) toast(`You are online. ${some(n, "form")} ${n === 1 ? "is" : "are"} waiting to be sent.`); if (app.tab === "forms" && !open && !dlg.open) list(); });
  return { draw, badge, start, home: () => { open = null; } };
}
