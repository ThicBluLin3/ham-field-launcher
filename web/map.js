// A pan and zoom map drawn from data inside the program, so it needs no
// internet. Outlines: Natural Earth and the US Census Bureau (public domain).
import { sunPoint } from "./calc.js";
const mx = lon => (lon + 180) / 360;
const my = lat => { const s = Math.sin(Math.max(-85, Math.min(85, lat)) * Math.PI / 180); return .5 - Math.log((1 + s) / (1 - s)) / (4 * Math.PI); };
const lonOf = x => x * 360 - 180, latOf = y => Math.atan(Math.sinh(Math.PI * (1 - 2 * y))) * 180 / Math.PI;
const MIN = 256, MAX = 256 * 2 ** 11;
let shapes, counties, asked = false;

const trace = (path, f, close, unit = 100) => { let x = 0, y = 0; for (let i = 0; i < f.length; i += 2) { x += f[i]; y += f[i + 1]; path[i ? "lineTo" : "moveTo"](mx(x / unit), my(y / unit)); } if (close) path.closePath(); };
// County lines are only fetched once someone zooms in far enough to see them.
async function loadCounties() {
  const d = await (await fetch("counties.json")).json(), lines = new Path2D(); d.lines.forEach(f => trace(lines, f, false, 500));
  counties = { lines, names: d.names.map(r => ({ t: r[0], x: mx(r[1]), y: my(r[2]) })) };
}

async function loadShapes() {
  if (shapes) return shapes;
  const d = await (await fetch("mapdata.json")).json();
  const land = new Path2D(), lines = new Path2D();
  d.land.forEach(f => trace(land, f, true)); d.lines.forEach(f => trace(lines, f));
  const at = r => ({ t: r[0], x: mx(r[1]), y: my(r[2]), size: r[3] });
  return shapes = { land, lines, names: d.names.map(at), states: d.states.map(at) };
}

export class SpotMap {
  // view: {x, y, k} is the center and the width of the world in pixels. It
  // belongs to the caller, so the map comes back where it was left.
  constructor(canvas, view, opts) {
    Object.assign(this, { c: canvas, g: canvas.getContext("2d"), v: view, o: opts, spots: [], home: null, picked: null, groups: [] });
    this.watch = new ResizeObserver(() => { if (!canvas.isConnected) return this.watch.disconnect(); this.size(); });
    this.watch.observe(canvas); this.input(); this.size(); loadShapes().then(() => this.draw());
  }
  size() {
    const r = this.c.getBoundingClientRect(), d = devicePixelRatio || 1; if (!r.width) return;
    this.w = r.width; this.h = r.height; this.c.width = Math.round(r.width * d); this.c.height = Math.round(r.height * d); this.d = d;
    if (!this.v.k) this.fit(); else this.draw();
  }
  set(spots, home) { this.spots = spots.map(s => ({ s, x: mx(s.lon), y: my(s.lat) })); this.home = home && { x: mx(home.lon), y: my(home.lat) }; this.draw(); }
  keep() { const v = this.v; v.k = Math.min(MAX, Math.max(Math.max(MIN, this.w), v.k)); v.x -= Math.floor(v.x); const m = Math.min(.5, this.h / 2 / v.k); v.y = Math.min(1 - m, Math.max(m, v.y)); }
  px(p) { let dx = p.x - this.v.x; dx -= Math.round(dx); return [this.w / 2 + dx * this.v.k, this.h / 2 + (p.y - this.v.y) * this.v.k]; }
  zoom(f, sx = this.w / 2, sy = this.h / 2) {
    const v = this.v, k = v.k, dx = sx - this.w / 2, dy = sy - this.h / 2; v.k = Math.min(MAX, Math.max(Math.max(MIN, this.w), k * f));
    v.x += dx / k - dx / v.k; v.y += dy / k - dy / v.k; this.draw();
  }
  // Show a set of points. With none, show the contiguous US.
  fit(points) {
    const p = points?.length ? points : [{ x: mx(-125), y: my(50) }, { x: mx(-66), y: my(24) }];
    const xs = p.map(a => a.x), ys = p.map(a => a.y), x0 = Math.min(...xs), x1 = Math.max(...xs), y0 = Math.min(...ys), y1 = Math.max(...ys);
    Object.assign(this.v, { x: (x0 + x1) / 2, y: (y0 + y1) / 2, k: Math.min(256 * 2 ** 6, .82 * Math.min(this.w / Math.max(x1 - x0, 1e-5), this.h / Math.max(y1 - y0, 1e-5))) }); this.draw();
  }
  fitAll() { this.fit(this.spots); }
  go(s, level = 5) { Object.assign(this.v, { x: mx(s.lon), y: my(s.lat), k: Math.max(this.v.k || 0, 256 * 2 ** level) }); this.draw(); }

  draw() { if (!this.wait) this.wait = requestAnimationFrame(() => { this.wait = 0; if (this.c.isConnected && this.w) this.paint(); }); }
  paint() {
    this.keep();
    const { g, v, w, h, d } = this, css = getComputedStyle(this.c), col = n => css.getPropertyValue(n).trim(), z = Math.log2(v.k / 256);
    g.setTransform(d, 0, 0, d, 0, 0); g.fillStyle = col("--sea"); g.fillRect(0, 0, w, h);
    const world = f => { for (const o of [-1, 0, 1]) { const x = w / 2 + (o - v.x) * v.k; if (x > w || x + v.k < 0) continue; g.save(); g.translate(x, h / 2 - v.y * v.k); g.scale(v.k, v.k); f(); g.restore(); } };
    if (shapes) world(() => { g.fillStyle = col("--land"); g.fill(shapes.land, "evenodd"); });
    this.over?.(g);
    const near = z > 5.8; if (near && !asked) { asked = true; loadCounties().then(() => this.draw(), () => { asked = false; }); }
    if (shapes) world(() => {
      g.strokeStyle = col("--border"); if (near && counties) { g.globalAlpha = .55; g.lineWidth = .7 / v.k; g.stroke(counties.lines); g.globalAlpha = 1; }
      g.lineWidth = 1 / v.k; g.stroke(shapes.land); if (z > 2) { g.lineWidth = (near ? 1.8 : .8) / v.k; g.stroke(shapes.lines); }
    });
    if (this.o.night?.()) this.night(world, col("--shade"));
    if (this.o.grid?.()) this.grid(z, col("--dim"));
    g.textAlign = "center"; g.textBaseline = "middle"; g.font = "600 12px 'Segoe UI',sans-serif"; g.fillStyle = col("--dim");
    if (shapes) {
      const put = l => l.forEach(n => { const [x, y] = this.px(n); if (x > -40 && y > -10 && x < w + 40 && y < h + 10) g.fillText(n.t, x, y); });
      put(shapes.names.filter(n => Math.sqrt(n.size) * v.k / 360 > n.t.length * 6.5 && !(z > 3.4 && n.t.startsWith("United States of")))); if (z > 3.4 && z < 7.2) put(shapes.states);
    }
    if (z >= 7.2 && counties) { g.font = "11px 'Segoe UI',sans-serif"; counties.names.forEach(n => { const [x, y] = this.px(n); if (x > -40 && y > -10 && x < w + 40 && y < h + 10) g.fillText(n.t, x, y); }); }
    this.pins(col, z);
  }
  night(world, color) {
    const s = sunPoint(new Date()), rad = Math.PI / 180, p = new Path2D(), dec = Math.abs(s.lat) < .1 ? .1 : s.lat;
    for (let lon = -180; lon <= 180; lon += 2) p.lineTo(mx(lon), my(Math.atan(-Math.cos((lon - s.lon) * rad) / Math.tan(dec * rad)) / rad));
    const edge = dec > 0 ? 1 : 0; p.lineTo(1, edge); p.lineTo(0, edge); p.closePath();
    world(() => { this.g.fillStyle = color; this.g.fill(p); });
  }
  grid(z, color) {
    const { g, w, h, v } = this, small = z > 4.6, a = small ? 2 : 20, b = small ? 1 : 10, l0 = lonOf(v.x - w / 2 / v.k), l1 = lonOf(v.x + w / 2 / v.k), t0 = latOf(Math.min(1, v.y + h / 2 / v.k)), t1 = latOf(Math.max(0, v.y - h / 2 / v.k));
    g.strokeStyle = g.fillStyle = color; g.lineWidth = .5; g.globalAlpha = .6; g.beginPath(); const X = lon => w / 2 + (mx(lon) - v.x) * v.k, Y = lat => h / 2 + (my(lat) - v.y) * v.k;
    for (let o = Math.floor(l0 / a) * a; o <= l1; o += a) { g.moveTo(X(o), 0); g.lineTo(X(o), h); } for (let t = Math.floor(t0 / b) * b; t <= t1; t += b) { g.moveTo(0, Y(t)); g.lineTo(w, Y(t)); } g.stroke();
    g.font = "11px 'Segoe UI',sans-serif"; g.textAlign = "left"; g.textBaseline = "top";
    for (let o = Math.floor(l0 / a) * a; o <= l1; o += a) for (let t = Math.floor(t0 / b) * b; t <= t1; t += b) { const L = ((o + 180) % 360 + 360) % 360, T = t + 90; if (T < 0 || T >= 180) continue; g.fillText(String.fromCharCode(65 + Math.floor(L / 20), 65 + Math.floor(T / 10)) + (small ? Math.floor(L % 20 / 2) + "" + Math.floor(T % 10) : ""), X(o) + 3, Y(t + b) + 2); }
    g.globalAlpha = 1;
  }
  pins(col, z) {
    const { g, w, h } = this, groups = []; g.font = "600 12px 'Segoe UI',sans-serif"; g.textBaseline = "middle";
    if (this.home) { const [x, y] = this.px(this.home); if (this.picked) this.line(this.home, this.picked, col("--ink")); g.strokeStyle = col("--ink"); g.lineWidth = 2; g.beginPath(); g.moveTo(x - 8, y); g.lineTo(x + 8, y); g.moveTo(x, y - 8); g.lineTo(x, y + 8); g.stroke(); g.fillStyle = col("--ink"); g.textAlign = "left"; g.fillText("You", x + 9, y - 9); }
    for (const p of this.spots) { const [x, y] = this.px(p); if (x < -20 || y < -20 || x > w + 20 || y > h + 20) continue; const q = groups.find(a => Math.hypot(a.x - x, a.y - y) < 15); if (q) q.of.push(p); else groups.push({ x, y, of: [p] }); }
    for (const q of groups) {
      const s = q.of[0].s, many = q.of.length > 1, sel = q.of.some(p => this.picked && p.s.call === this.picked.call && p.s.ref === this.picked.ref);
      g.beginPath(); if (many) g.arc(q.x, q.y, 11, 0, 7); else if (s.kind === "SOTA") { g.moveTo(q.x, q.y - 9); g.lineTo(q.x + 8, q.y + 6); g.lineTo(q.x - 8, q.y + 6); g.closePath(); } else g.arc(q.x, q.y, 7, 0, 7);
      g.fillStyle = many ? col("--ink") : col(s.kind === "SOTA" ? "--sota" : "--pota"); g.fill(); g.strokeStyle = col("--panel"); g.lineWidth = 2; g.stroke();
      if (sel || !many && s.self) { g.beginPath(); g.arc(q.x, q.y, sel ? 15 : 11, 0, 7); g.strokeStyle = col(sel ? "--ink" : s.kind === "SOTA" ? "--sota" : "--pota"); g.lineWidth = sel ? 3 : 2; g.stroke(); }
      g.textAlign = "center"; if (many) { g.fillStyle = col("--panel"); g.fillText(q.of.length, q.x, q.y); }
      else if (z > 4.2 || this.spots.length < 12) { g.textAlign = "left"; g.lineWidth = 3; g.strokeStyle = col("--panel"); g.lineJoin = "round"; g.strokeText(s.call, q.x + 14, q.y); g.fillStyle = col("--ink"); g.fillText(s.call, q.x + 14, q.y); }
    }
    this.groups = groups;
  }
  // The great-circle path a signal takes.
  line(a, b, color) {
    const r = Math.PI / 180, vec = (lat, lon) => [Math.cos(lat * r) * Math.cos(lon * r), Math.cos(lat * r) * Math.sin(lon * r), Math.sin(lat * r)], A = vec(latOf(a.y), lonOf(a.x)), B = vec(b.lat, b.lon);
    const t = Math.acos(Math.max(-1, Math.min(1, A[0] * B[0] + A[1] * B[1] + A[2] * B[2]))); if (t < 1e-6 || t > 3.14) return;
    const { g } = this; g.beginPath(); let last;
    for (let i = 0; i <= 64; i++) { const p = Math.sin((1 - i / 64) * t) / Math.sin(t), q = Math.sin(i / 64 * t) / Math.sin(t), c = A.map((n, j) => n * p + B[j] * q), [x, y] = this.px({ x: mx(Math.atan2(c[1], c[0]) / r), y: my(Math.asin(Math.max(-1, Math.min(1, c[2]))) / r) }); g[i && Math.abs(x - last) < this.v.k / 2 ? "lineTo" : "moveTo"](x, y); last = x; }
    g.strokeStyle = color; g.lineWidth = 1.5; g.setLineDash([6, 4]); g.stroke(); g.setLineDash([]);
  }
  input() {
    const c = this.c, down = new Map(); let moved = 0, gap = 0;
    const at = e => { const r = c.getBoundingClientRect(); return [e.clientX - r.left, e.clientY - r.top]; }, hit = ([x, y]) => this.groups.findLast(q => Math.hypot(q.x - x, q.y - y) < 14);
    c.addEventListener("wheel", e => { e.preventDefault(); this.zoom(2 ** (-Math.max(-150, Math.min(150, e.deltaY * (e.deltaMode ? 30 : 1))) / 240), ...at(e)); }, { passive: false });
    c.addEventListener("dblclick", e => { if (!hit(at(e))) this.zoom(2, ...at(e)); });
    c.addEventListener("pointerdown", e => { c.setPointerCapture(e.pointerId); down.set(e.pointerId, at(e)); if (down.size === 1) moved = 0; gap = 0; });
    c.addEventListener("pointermove", e => {
      const p = at(e), o = down.get(e.pointerId); if (!o) { c.style.cursor = hit(p) ? "pointer" : "grab"; return; }
      down.set(e.pointerId, p); moved += Math.hypot(p[0] - o[0], p[1] - o[1]);
      if (down.size === 2) { const [a, b] = [...down.values()], n = Math.hypot(a[0] - b[0], a[1] - b[1]); if (gap) this.zoom(n / gap, (a[0] + b[0]) / 2, (a[1] + b[1]) / 2); gap = n; }
      else if (moved > 4) { this.v.x -= (p[0] - o[0]) / this.v.k; this.v.y -= (p[1] - o[1]) / this.v.k; this.draw(); }
    });
    const up = e => { const was = down.delete(e.pointerId); if (e.type === "pointerup" && was && moved <= 4 && !down.size) this.click(hit(at(e))); };
    c.addEventListener("pointerup", up); c.addEventListener("pointercancel", up);
    c.addEventListener("keydown", e => { const s = 60 / this.v.k, k = { ArrowLeft: [-s, 0], ArrowRight: [s, 0], ArrowUp: [0, -s], ArrowDown: [0, s] }[e.key]; if (k) { this.v.x += k[0]; this.v.y += k[1]; this.draw(); } else if (e.key === "+" || e.key === "=") this.zoom(1.5); else if (e.key === "-") this.zoom(1 / 1.5); else return; e.preventDefault(); });
  }
  click(q) {
    if (!this.o.pick) return; if (!q) return this.o.pick([]);
    const wide = Math.max(...q.of.map(p => Math.hypot(p.x - q.of[0].x, p.y - q.of[0].y)));
    if (wide * MAX > 20 && q.of.length > 1 && this.v.k < MAX / 2) this.fit(q.of); else this.o.pick(q.of.map(p => p.s));
  }
}
