// What the app adds to the pages. It runs before them. The app puts saved, what
// it kept from last time, and mails, whether Apple's Mail is set up, before it.
(() => {
  const ask = (what, more) => webkit.messageHandlers.lpr.postMessage({ what, ...more });

  // The app's own files hold what is saved. The pages work from localStorage,
  // so that is filled from the files first, and each change is passed on.
  const mine = k => String(k).startsWith("ics.");
  for (const k of Object.keys(localStorage)) if (mine(k) && !(k in saved)) localStorage.removeItem(k);
  for (const k in saved) localStorage.setItem(k, saved[k]);
  const { setItem, removeItem } = Storage.prototype;
  const pass = (key, value) => ask("save", { key, value }).catch(() => native.failed?.());
  Storage.prototype.setItem = function (k, v) { setItem.call(this, k, v); if (this === localStorage && mine(k)) pass(String(k), String(v)); };
  Storage.prototype.removeItem = function (k) { removeItem.call(this, k); if (this === localStorage && mine(k)) pass(String(k), null); };

  // The phone asks once whether the app may know where it is, not twice.
  Object.defineProperty(navigator, "geolocation", { value: {
    getCurrentPosition: (yes, no) => ask("locate").then(p => p.lat == null ? no?.({ code: p.code }) : yes({ coords: { latitude: p.lat, longitude: p.lon } }), () => no?.({ code: 2 })),
  } });

  const pack = async file => ({ name: file.name, type: file.type, data: await new Promise((yes, no) => { const r = new FileReader(); r.onload = () => yes(r.result.slice(r.result.indexOf(",") + 1)); r.onerror = no; r.readAsDataURL(file); }) });

  const native = window.lprNative = {
    mails,
    at: at => { ask("at", { at }); },
    show: async file => { await ask("show", { file: await pack(file) }); },
    save: async file => ask("export", { file: await pack(file) }),
    share: async file => { if (!await ask("share", { file: await pack(file) })) throw new DOMException("Not shared", "AbortError"); },
    mail: async m => ask("mail", { ...m, file: m.file && await pack(m.file) }),
    pages: parks,
    about: `<p class="small dim">Let's Play Radio is free and open source. <a href="https://github.com/ThicBluLin3/ham-field-launcher" target="_blank" rel="noopener noreferrer">Source code and license</a>. <a href="https://letsplayradio.com/privacy.html" target="_blank" rel="noopener noreferrer">Privacy policy</a>. It is an independent project, which POTA and the FCC don't run or endorse.</p>`,
  };

  // ---- parks: the whole list, kept in the app -----------------------------------
  function parks({ $, esc, on, page, dlg, sheet, toast, go, top, here, some, place, locate, away, activate }) {
    let info, busy = false, q = "", near = false, turn = 0;
    const day = t => new Date(t).toLocaleDateString("en-US", { month: "long", day: "numeric", year: "numeric" });
    function draw(at) {
      if (at !== "parks") return false;
      top("Parks", "Find a park to activate");
      page.innerHTML = `<form class="quick" id="ask"><label>Name, number or state<input name="q" value="${esc(q)}" placeholder="Smoky Mountains, or US-TN" maxlength="60" autocorrect="off" spellcheck="false" autocomplete="off" enterkeyhint="search"></label><button class="btn main">Search</button></form>
      <p><button class="btn wide" id="near">Parks near me</button></p><div id="found" role="status"></div><h2>List for no signal</h2><section class="panel" id="list"></section>
      <p class="small dim">The parks come from <a href="https://pota.app/" target="_blank" rel="noopener noreferrer">pota.app</a>. Distances are to the point POTA lists for the park, not to its nearest edge. Check that the park is open, and what it allows, before you go.</p>`;
      on("#ask", "submit", e => { e.preventDefault(); q = e.target.q.value.trim(); e.target.q.blur(); near = false; find(); });
      on("#near", "click", async e => { const b = e.currentTarget; b.disabled = true; const ok = await locate(); b.disabled = false; if (ok && here() === "parks") { near = true; q = ""; $("#ask").q.value = ""; find(); } });
      list(); ask("parks").then(i => { info = i; list(); if (q || near) find(); });
      return true;
    }
    function list() {
      const n = $("#list"); if (!n) return;
      n.innerHTML = `<p>${busy ? "Getting the list from pota.app." : info === undefined ? "" : info ? `${some(info.count, "park").replace(/\d+/, d => (+d).toLocaleString("en-US"))}, saved ${day(info.date)}.` : "Not saved on this phone yet. Download it once, and searches work with no signal."}</p>${busy ? "" : `<button class="btn wide ${info ? "" : "main"}" id="get">${info ? "Update the list" : `Download the list (about ${size})`}</button>`}`;
      on("#get", "click", async () => {
        busy = true; list();
        try { info = await ask("parks.load"); toast("The list of parks is saved."); } catch { toast("The list wasn't downloaded. Check your internet, and try again."); }
        busy = false; list(); if (here() === "parks" && (q || near)) find();
      }, n);
    }
    async function find() {
      const n = $("#found"), mine = ++turn; if (!n) return;
      if (!info) { n.innerHTML = `<p class="warnline">Download the list below first.</p>`; return; }
      if (!q && !near) { n.innerHTML = ""; return; }
      const at = place(), a = await ask("parks.find", { q, lat: at?.lat ?? null, lon: at?.lon ?? null });
      if (mine !== turn || !n.isConnected) return;
      const l = a.parks;
      n.innerHTML = l.length ? `<p class="small dim">${near ? "The nearest parks." : a.total > l.length ? `The ${at ? "nearest" : "first"} ${l.length} of ${a.total.toLocaleString("en-US")}. Type more to see fewer.` : some(a.total, "park") + "."}</p><ul class="items">${l.map((p, i) => `<li><button class="item" data-p="${i}"><b>${esc(p.name)}</b><span>${esc([p.ref, p.where, away(p)].filter(Boolean).join(". "))}</span></button></li>`).join("")}</ul>` : "<p>No park matches. Try fewer words.</p>";
      on("[data-p]", "click", e => park(l[e.currentTarget.dataset.p]), n);
    }
    function park(p) {
      const link = (url, text) => `<a href="${url}" target="_blank" rel="noopener noreferrer">${text}</a>`;
      sheet(`<h2 tabindex="-1" autofocus>${esc(p.name)}</h2><p><b>${esc(p.ref)}</b> ${esc(p.where)}</p>${away(p) ? `<p>${away(p)} of you</p>` : ""}<p class="links">${p.lat == null ? "" : link(`https://maps.apple.com/?ll=${p.lat},${p.lon}&amp;q=${encodeURIComponent(p.name)}`, "Open in Maps")}${link("https://pota.app/#/park/" + encodeURIComponent(p.ref), "Page on pota.app")}</p>
      <div class="row"><button class="btn" data-close>Close</button><button class="btn main" id="use">Log from this park</button></div>`);
      on("#use", "click", () => { dlg.close(); activate(p.ref, p.name); toast(`Your contacts now go under ${p.ref}.`); }, dlg);
    }
    return { draw, tiles: () => `<button class="item" data-go="parks"><b>Parks</b><span>Near you, or by name</span></button>` };
  }
  const size = "11 MB";
})();
