// The calculators of the phone version: the ones on the PC program's
// Calculators page, one to a screen. The arithmetic is in calc.js, which both use.
import { gridToLatLon, latLonToGrid, path, bandOf, wire, feetInches, batteries, batteryHours, ohmsLaw, wavelength, coilOhms, capOhms, resonance, resistors, withUnit } from "./calc.js";

// num reads a typed number. The phone's number keys have a comma for the
// decimal point in some languages, and 1,000 is still a thousand.
export function num(s) {
  s = String(s ?? "").trim(); if (!s) return NaN;
  return Number(/^\d{1,3}(,\d{3})+(\.\d+)?$/.test(s) ? s.replace(/,/g, "") : s.replace(",", "."));
}

const KC = "ics.calc";
// app gives the helpers of app.js. place() is where the phone was last found.
export function toolPages(app) {
  const { $, esc, on, page, go, top, read, put, place, locate, here } = app;
  let V;
  const load = () => { const v = read(KC); V = v && typeof v === "object" ? v : {}; };
  load();

  const box = (name, label, v, more = `inputmode="decimal"`) => `<label>${label}<input name="${name}" value="${esc(v)}" maxlength="80" autocomplete="off" autocorrect="off" spellcheck="false" ${more}></label>`;
  const pick = (name, label, v, from) => `<label>${label}<select name="${name}">${from.map(([k, n]) => `<option value="${k}" ${k === v ? "selected" : ""}>${n}</option>`).join("")}</select></label>`;
  const pair = html => `<div class="pair">${html}</div>`;
  const table = rows => `<dl class="answers">${rows.map(([a, b]) => `<div><dt>${a}</dt><dd>${b}</dd></div>`).join("")}</dl>`;
  const mine = `<button type="button" class="btn wide" id="mine">Use where I am</button>`;
  const big = (s, rest = "") => `<p class="big">${s}</p>${rest ? `<p>${rest}</p>` : ""}`;
  const grid = `autocapitalize="characters"`;

  // Each has its values to start with, its boxes, and its answer.
  const all = {
    distance: {
      name: "Distance and heading", use: "Between two grid squares, for aiming a beam",
      start: () => ({ from: place()?.grid || "", to: "" }),
      boxes: v => pair(box("from", "From grid", v.from, `${grid} placeholder="EM86"`) + box("to", "To grid", v.to, `${grid} placeholder="FN31pr"`)) + mine,
      here: p => ({ from: p.grid }),
      answer(v) {
        const a = gridToLatLon(v.from), b = gridToLatLon(v.to); if (!a || !b) return "Enter two grid squares, such as EM86 or FN31pr.";
        const p = path(a, b), deg = x => Math.round(x) % 360;
        return big(`${Math.round(p.km * .621371).toLocaleString("en-US")} miles, heading ${deg(p.deg)}°`, `${Math.round(p.km).toLocaleString("en-US")} km. The return path is ${deg(path(b, a).deg)}°. Headings are from true north.`);
      },
    },
    grid: {
      name: "Coordinates to grid", use: "Your grid square, from latitude and longitude",
      // The phone's number keys have no minus sign, so the direction is chosen.
      start: () => { const p = place(); return p ? split(p) : { lat: "", ns: "N", lon: "", ew: "W" }; },
      boxes: v => pair(box("lat", "Latitude", v.lat, `inputmode="decimal" placeholder="36.2140"`) + pick("ns", "North or south", v.ns, [["N", "North"], ["S", "South"]]) + box("lon", "Longitude", v.lon, `inputmode="decimal" placeholder="83.2950"`) + pick("ew", "East or west", v.ew, [["W", "West"], ["E", "East"]])) + mine,
      here: p => split(p),
      tidy(v) { // a pasted minus sign means south or west
        for (const [n, d, minus] of [["lat", "ns", "S"], ["lon", "ew", "W"]]) if (/^[-−]/.test(v[n].trim())) { v[n] = v[n].trim().slice(1); v[d] = minus; }
      },
      answer(v) {
        v = { ...v }; this.tidy(v);
        const la = num(v.lat) * (v.ns === "S" ? -1 : 1), lo = num(v.lon) * (v.ew === "W" ? -1 : 1);
        return Math.abs(la) <= 90 && Math.abs(lo) <= 180 ? big(latLonToGrid(la, lo), `With 8 characters: ${latLonToGrid(la, lo, 8)}`) : "Enter both in decimal degrees, such as 36.2140 and 83.2950.";
      },
    },
    wire: {
      name: "Wire antenna length", use: "Dipoles, end-fed wires and verticals",
      start: () => ({ mhz: "7.2" }), boxes: v => box("mhz", "Frequency in MHz", v.mhz),
      note: "Cut the wire a little long, then trim it while you watch the SWR. Height, insulation and nearby objects change the length.",
      answer(v) {
        const w = wire(num(v.mhz)), both = x => `<b>${feetInches(x)}</b> (${(x * .3048).toFixed(2)} m)`;
        return w ? table([["Half-wave dipole, end to end", both(w.half)], ["Each side of the dipole", both(w.leg)], ["End-fed half wave", both(w.half)], ["Quarter-wave vertical, and each radial", both(w.quarter)]]) : "Enter a frequency in MHz, such as 7.2 or 146.52.";
      },
    },
    battery: {
      name: "Battery life", use: "How long your radio will run",
      start: () => ({ type: "lfp", ah: "20", radio: "0.5 3", rx: "0.5", tx: "3", duty: "0.1" }),
      boxes: v => pick("type", "Battery type", v.type, batteries) + box("ah", "Amp-hours (Ah)", v.ah)
        + pick("radio", "Radio", v.radio, [["0.5 3", "Low power, about 10 W"], ["1.5 20", "Full size, about 100 W"], ["0.5 10", "Car radio for 2 m and 70 cm, about 50 W"]])
        + pair(box("rx", "Amps on receive", v.rx) + box("tx", "Amps on transmit", v.tx))
        + pick("duty", "How much you transmit", v.duty, [["0.1", "Mostly listening (10%)"], ["0.3", "Calling CQ or running a net (30%)"], ["0.5", "FT8, or long messages (50%)"]]),
      changed(name, v) { if (name === "radio") [v.rx, v.tx] = v.radio.split(" "); },
      note: "The amps are typical guesses. Your radio's manual lists the real ones, and lower power usually draws less. Add anything else that runs or charges from the same battery. Cold weather shortens the time.",
      answer(v) {
        const part = (batteries.find(b => b[0] === v.type) || batteries[0])[2], t = batteryHours(num(v.ah), part, num(v.rx), num(v.tx), num(v.duty));
        if (!t) return "Enter the battery's amp-hours and the radio's amps.";
        const m = Math.round(t.hours * 6) * 10, end = new Date(Date.now() + m * 6e4).toLocaleTimeString([], { hour: "numeric", minute: "2-digit" });
        return big(`About ${[m >= 60 && `${Math.floor(m / 60)} h`, (m % 60 || m < 60) && `${m % 60} min`].filter(Boolean).join(" ")}`, `${m < 1440 ? `Starting now with a full battery, until about ${end}. ` : ""}The average draw is ${t.amps.toFixed(1)} A, using ${Math.round(part * 100)}% of the battery so it is not harmed.`);
      },
    },
    ohms: {
      name: "Ohm's law and power", use: "Volts, amps, ohms and watts from any two", electronics: true,
      start: () => ({ v: "13.8", a: "20", r: "", w: "" }),
      boxes: v => pair(box("v", "Volts", v.v) + box("a", "Amps", v.a) + box("r", "Ohms", v.r) + box("w", "Watts", v.w)) + `<button type="button" class="btn wide" id="clear">Clear all four</button>`,
      note: "Fill in any two, and leave the others empty.",
      answer(v) {
        const o = ohmsLaw({ v: num(v.v), a: num(v.a), r: num(v.r), w: num(v.w) });
        return o ? big([withUnit(o.v, "V"), withUnit(o.a, "A"), withUnit(o.r, "Ω"), withUnit(o.w, "W")].join(", ")) : "Fill in exactly two of the four.";
      },
    },
    wavelength: {
      name: "Wavelength", use: "From a frequency, with its ham band", electronics: true,
      start: () => ({ mhz: "146.52" }), boxes: v => box("mhz", "Frequency in MHz", v.mhz),
      answer(v) {
        const l = wavelength(num(v.mhz)), band = bandOf(num(v.mhz));
        return l ? big(`${Number(l.toPrecision(4))} m (${feetInches(l / .3048)})`, band ? `This is in the ${band} ham band.` : "This is outside the US ham bands listed here.") : "Enter a frequency in MHz.";
      },
    },
    coils: {
      name: "Coils and capacitors", use: "Reactance and resonance", electronics: true,
      start: () => ({ mhz: "7.15", uh: "15", pf: "470" }),
      boxes: v => box("mhz", "Frequency in MHz", v.mhz) + box("uh", "Coil in microhenries (µH)", v.uh) + box("pf", "Capacitor in picofarads (pF)", v.pf),
      answer(v) {
        const f = num(v.mhz), l = num(v.uh), c = num(v.pf);
        const rows = [f > 0 && l > 0 && ["The coil's reactance", withUnit(coilOhms(f, l), "Ω")], f > 0 && c > 0 && ["The capacitor's reactance", withUnit(capOhms(f, c), "Ω")], l > 0 && c > 0 && ["They resonate at", `${Number(resonance(l, c).toPrecision(4))} MHz`]].filter(Boolean);
        return rows.length ? table(rows.map(([a, b]) => [a, `<b>${b}</b>`])) : "Enter at least two of these.";
      },
    },
    resistors: {
      name: "Resistors together", use: "In series and in parallel", electronics: true,
      start: () => ({ list: "200 470 220" }), boxes: v => box("list", "Ohms, with a space between", v.list, ""),
      answer(v) {
        const r = resistors(v.list);
        return r ? table([["End to end (series)", `<b>${withUnit(r.series, "Ω")}</b>`], ["Side by side (parallel)", `<b>${withUnit(r.parallel, "Ω")}</b>`]]) : "Enter two or more values, such as 100 220.";
      },
    },
  };
  function split(p) { return { lat: Math.abs(p.lat).toFixed(4), ns: p.lat < 0 ? "S" : "N", lon: Math.abs(p.lon).toFixed(4), ew: p.lon < 0 ? "W" : "E" }; }

  function list() {
    top("Calculators", "They work with no signal");
    const items = yes => `<ul class="items">${Object.entries(all).filter(([, c]) => !!c.electronics === yes).map(([k, c]) => `<li><button class="item" data-go="calc/${k}"><b>${c.name}</b><span>${c.use}</span></button></li>`).join("")}</ul>`;
    page.innerHTML = `${items(false)}<h2>Electronics</h2>${items(true)}`;
    on("[data-go]", "click", e => go(e.currentTarget.dataset.go));
  }
  // The answer is above the boxes, where the phone's keyboard does not cover it.
  function one(k) {
    const c = all[k], v = { ...c.start(), ...V[k] };
    top(c.name, "Calculator");
    page.innerHTML = `<section class="panel" id="answer" role="status"></section><form>${c.boxes(v)}<button hidden></button></form>${c.note ? `<p class="small dim gap">${c.note}</p>` : ""}`;
    const form = $("form", page), show = () => { $("#answer").innerHTML = c.answer(v); };
    const fill = () => { for (const n in v) if (form.elements[n] && form.elements[n].value !== v[n]) form.elements[n].value = v[n]; };
    const keep = () => { V = { ...V, [k]: v }; put(KC, V); show(); };
    form.addEventListener("input", e => { v[e.target.name] = e.target.value; c.changed?.(e.target.name, v); fill(); keep(); });
    form.addEventListener("change", () => { if (c.tidy) { c.tidy(v); fill(); keep(); } });
    form.addEventListener("submit", e => { e.preventDefault(); document.activeElement?.blur(); });
    on("#clear", "click", () => { for (const n in v) v[n] = ""; fill(); keep(); form.elements[0].focus(); });
    on("#mine", "click", async e => { const b = e.currentTarget; b.disabled = true; const ok = await locate(); b.disabled = false; if (ok && here() === "calc/" + k) { Object.assign(v, c.here(place())); fill(); keep(); } });
    show();
  }
  return {
    load,
    draw(at) { const k = at.startsWith("calc/") && at.slice(5); if (k && Object.hasOwn(all, k)) one(k); else if (at === "calc" || k) list(); else return false; return true; },
    tiles: () => `<button class="item" data-go="calc"><b>Calculators</b><span>Antennas, batteries, grid squares and electronics</span></button>`,
  };
}
